package engine

import (
	"context"
	"fmt"
	"unicode/utf8"

	"tel42ai/internal/config"
	"tel42ai/internal/llm"
	"tel42ai/internal/telecom"
)

// Engine orchestrates the IVR call flow.
type Engine struct {
	cfg    *config.Config
	client telecom.Client
	llm    *llm.Client
}

// NewEngine creates a new IVR engine.
func NewEngine(cfg *config.Config, client telecom.Client, llmClient *llm.Client) *Engine {
	return &Engine{
		cfg:    cfg,
		client: client,
		llm:    llmClient,
	}
}

// Run starts the IVR conversation loop.
func (e *Engine) Run(ctx context.Context) {
	e.client.Answer()
	defer e.client.Hangup()

	turns := 0
	e.llm.AddUserMessage("System: The call has just been answered. Please start the conversation.")

	for {
		if turns >= e.cfg.IVR.MaxTurns {
			e.client.SayTTS(e.cfg.IVR.ContextLimitMsg)
			return
		}

		e.client.SetMusicOnHold()
		action, err := e.llm.GetNextAction(ctx)

		if err != nil {
			e.llm.AddUserMessage("System Error: API failure. Please retry calling a tool.")
			continue
		}

		speechRaw, _ := action.Args["speech_text"].(string)

		// Enforce speech length limit
		if utf8.RuneCountInString(speechRaw) > e.cfg.IVR.MaxSpeechLength {
			e.llm.SendToolResult(action.ToolCallID, action.ActionName,
				"System Error: Your speech_text was too long. Please retry with a much shorter text.")
			continue
		}

		turns++
		speechText := llm.SanitizeText(speechRaw)

		// Handle the requested action
		switch action.ActionName {
		case "prompt_input":
			e.handlePromptInput(speechText, action)

		case "hangup_call":
			if speechText != "" {
				e.client.SayTTS(speechText)
			}
			e.llm.SendToolResult(action.ToolCallID, action.ActionName, "Call ended successfully.")
			return

		default:
			if speechText != "" {
				e.client.SayTTS(speechText)
			}
			e.handleCustomAction(action)
		}
	}
}

// handlePromptInput plays TTS and collects input using tel42edgetts -ivr mode.
func (e *Engine) handlePromptInput(speechText string, action *llm.NextAction) {
	inputType, _ := action.Args["input_type"].(string)

	// Determine IVR mode based on input_type
	ivrMode := "hash" // default for multi-digit input
	if inputType == "single_digit" {
		ivrMode = "single"
	}

	// Use SayTTSWithInput to play and collect input simultaneously
	userInput, err := e.client.SayTTSWithInput(speechText, ivrMode)
	if err != nil {
		e.llm.SendToolResult(action.ToolCallID, action.ActionName,
			"System Error: TTS playback failed or error retrieving input.")
		return
	}

	if userInput == "" {
		e.llm.SendToolResult(action.ToolCallID, action.ActionName, "System: User did not input anything or timeout occurred.")
		e.llm.AddUserMessage("System: The user did not provide any input or the input timed out. You should politely remind them to enter their selection and call prompt_input again, or ask if they need help.")
	} else {
		e.llm.SendToolResult(action.ToolCallID, action.ActionName, fmt.Sprintf("User entered: %s", userInput))
	}
}

// handleCustomAction processes user-defined actions.
func (e *Engine) handleCustomAction(action *llm.NextAction) {
	for _, act := range e.cfg.Actions {
		if act.Name == action.ActionName {
			if act.ActionType == "transfer" {
				e.client.Transfer(act.Target)
				e.llm.SendToolResult(action.ToolCallID, action.ActionName, "Transfer initiated. Call ended.")
				return
			}
		}
	}
	e.llm.SendToolResult(action.ToolCallID, action.ActionName, "System Error: Unknown tool executed.")
}
