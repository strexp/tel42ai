package agent

import (
	"context"
	"fmt"

	"tel42ai/internal/config"
	"tel42ai/internal/telecom"
	"tel42ai/internal/tools/command"
	"tel42ai/internal/tools/customaction"
	"tel42ai/internal/tools/hangup"
	"tel42ai/internal/tools/promptinput"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type IVRAgent struct {
	agent *react.Agent
	cfg   *config.Config
}

func NewIVRAgent(ctx context.Context, cfg *config.Config, tc telecom.Client) (*IVRAgent, error) {
	// 1. 初始化 ChatModel (自动读取配置)
	temp := float32(0.3)
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL:     cfg.OpenAI.BaseURL,
		APIKey:      cfg.OpenAI.APIKey,
		Model:       cfg.OpenAI.Model,
		Temperature: &temp,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to init openai model: %w", err)
	}

	// 2. 注册所有工具
	var invokableTools []tool.InvokableTool

	pt, _ := promptinput.New(tc, cfg.IVR.MaxSpeechLength)
	ht, _ := hangup.New(tc, cfg.IVR.MaxSpeechLength)
	invokableTools = append(invokableTools, pt, ht)

	if cfg.Command.Enabled {
		ct, _ := command.New(tc, &cfg.Command)
		invokableTools = append(invokableTools, ct)
	}

	customTools, _ := customaction.Build(tc, cfg.Actions)
	invokableTools = append(invokableTools, customTools...)

	// React Agent 的 ToolsConfig.Tools 期望 []tool.BaseTool
	baseTools := make([]tool.BaseTool, 0, len(invokableTools))
	for _, t := range invokableTools {
		baseTools = append(baseTools, t)
	}

	// 3. 构建 Eino React Agent
	// React Agent 会自动管理：发起对话 -> 接收 ToolCall -> 执行 Tool -> 返回结果 -> 再次对话 的循环
	// 工具绑定由 Agent 内部通过 ChatModelWithTools 自动完成，无需手动 BindTools
	agentRunner, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: baseTools,
		},
		MaxStep: cfg.IVR.MaxTurns, // 直接将最大轮数配置给 Agent，不用再手动计数了
	})
	if err != nil {
		return nil, err
	}

	return &IVRAgent{
		agent: agentRunner,
		cfg:   cfg,
	}, nil
}

// 暴露出运行入口
func (a *IVRAgent) Run(ctx context.Context, systemPrompt string) error {
	// 构造初次对话消息（包含系统 prompt 和初始指令）
	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage("System: A caller is on the line. Greet them and offer language options via prompt_input. Do NOT hang up."),
	}

	// 执行 Agent 循环
	// 内部会一直挂起执行，直到触发挂断(ErrCallEnded)、正常退出或者超过 MaxStep
	_, err := a.agent.Generate(ctx, messages)
	return err
}
