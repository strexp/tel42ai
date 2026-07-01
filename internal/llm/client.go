package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"tel42ai/internal/config"

	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

// Client wraps the OpenAI API for IVR interactions.
type Client struct {
	api     *openai.Client
	model   string
	history []openai.ChatCompletionMessage
	tools   []openai.Tool
}

// NextAction represents a tool call from the LLM.
type NextAction struct {
	ToolCallID string
	ActionName string
	Args       map[string]any
}

// NewClient creates a new LLM client with the given configuration.
func NewClient(cfg *config.Config, systemPrompt string) *Client {
	ocfg := openai.DefaultConfig(cfg.OpenAI.APIKey)
	ocfg.BaseURL = cfg.OpenAI.BaseURL
	api := openai.NewClientWithConfig(ocfg)

	c := &Client{
		api:   api,
		model: cfg.OpenAI.Model,
	}

	c.history = append(c.history, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: systemPrompt,
	})

	c.initTools(cfg)
	return c
}

// initTools sets up the available tools for function calling.
func (c *Client) initTools(cfg *config.Config) {
	c.tools = append(c.tools, openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "prompt_input",
			Description: "Speak to the caller and wait for their DTMF keypad input",
			Parameters: jsonschema.Definition{
				Type: jsonschema.Object,
				Properties: map[string]jsonschema.Definition{
					"speech_text": {Type: jsonschema.String, Description: "Text to be spoken"},
					"input_type":  {Type: jsonschema.String, Enum: []string{"single_digit", "digits_with_hash"}, Description: "Expected input format"},
					"max_digits":  {Type: jsonschema.Integer, Description: "Max digits to collect (for digits_with_hash)"},
				},
				Required: []string{"speech_text", "input_type", "max_digits"},
			},
		},
	})

	c.tools = append(c.tools, openai.Tool{
		Type: openai.ToolTypeFunction,
		Function: &openai.FunctionDefinition{
			Name:        "hangup_call",
			Description: "Speak a final message and hang up the call",
			Parameters: jsonschema.Definition{
				Type: jsonschema.Object,
				Properties: map[string]jsonschema.Definition{
					"speech_text": {Type: jsonschema.String, Description: "Final goodbye message"},
				},
				Required: []string{"speech_text"},
			},
		},
	})

	for _, action := range cfg.Actions {
		c.tools = append(c.tools, openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        action.Name,
				Description: action.Description,
				Parameters: jsonschema.Definition{
					Type: jsonschema.Object,
					Properties: map[string]jsonschema.Definition{
						"speech_text": {Type: jsonschema.String, Description: "Message to say before executing action"},
					},
					Required: []string{"speech_text"},
				},
			},
		})
	}

	// Add execute_command tool if enabled
	if cfg.Command.Enabled {
		whitelistStr := strings.Join(cfg.Command.Whitelist, ", ")
		c.tools = append(c.tools, openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "execute_command",
				Description: fmt.Sprintf("Execute a whitelisted system command with arguments. Allowed commands: %s", whitelistStr),
				Parameters: jsonschema.Definition{
					Type: jsonschema.Object,
					Properties: map[string]jsonschema.Definition{
						"speech_text": {Type: jsonschema.String, Description: "Message to say before executing the command"},
						"command":     {Type: jsonschema.String, Description: fmt.Sprintf("The command to execute. Must be one of: %s", whitelistStr)},
						"args":        {Type: jsonschema.String, Description: "Arguments for the command as a single string"},
					},
					Required: []string{"speech_text", "command"},
				},
			},
		})
	}
}

// SanitizeText removes characters that could break TTS.
func SanitizeText(text string) string {
	re := regexp.MustCompile(`[#\*_\[\]<>\` + "`" + `]`)
	return re.ReplaceAllString(text, "")
}

// AddUserMessage adds a user message to the conversation history.
func (c *Client) AddUserMessage(msg string) {
	c.history = append(c.history, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: msg,
	})
}

// SendToolResult sends the result of a tool execution to the LLM.
func (c *Client) SendToolResult(toolCallID, name, result string) {
	c.history = append(c.history, openai.ChatCompletionMessage{
		Role:       openai.ChatMessageRoleTool,
		Content:    result,
		Name:       name,
		ToolCallID: toolCallID,
	})
}

// GetNextAction sends the conversation to the LLM and returns the next action.
func (c *Client) GetNextAction(parentCtx context.Context) (*NextAction, error) {
	ctx, cancel := context.WithTimeout(parentCtx, 30*time.Second)
	defer cancel()

	req := openai.ChatCompletionRequest{
		Model:       c.model,
		Messages:    c.history,
		Tools:       c.tools,
		ToolChoice:  "required",
		Temperature: 0.3,
	}

	resp, err := c.api.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai API error: %w", err)
	}

	msg := resp.Choices[0].Message
	c.history = append(c.history, msg)

	if len(msg.ToolCalls) == 0 {
		return nil, fmt.Errorf("no tool called by LLM")
	}

	toolCall := msg.ToolCalls[0]
	var args map[string]any
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
		return nil, fmt.Errorf("invalid JSON in tool arguments: %w", err)
	}

	return &NextAction{
		ToolCallID: toolCall.ID,
		ActionName: toolCall.Function.Name,
		Args:       args,
	}, nil
}
