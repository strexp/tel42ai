package engine

import (
	"context"
	"errors"

	"tel42ai/internal/agent"
	"tel42ai/internal/config"
	"tel42ai/internal/telecom"
	"tel42ai/internal/tools"
)

type Engine struct {
	cfg          *config.Config
	client       telecom.Client
	systemPrompt string
}

func NewEngine(cfg *config.Config, client telecom.Client, systemPrompt string) *Engine {
	return &Engine{
		cfg:          cfg,
		client:       client,
		systemPrompt: systemPrompt,
	}
}

func (e *Engine) Run(ctx context.Context) {
	e.client.Answer()
	defer e.client.Hangup()

	// 初始化 Eino IVR Agent
	ivrAgent, err := agent.NewIVRAgent(ctx, e.cfg, e.client)
	if err != nil {
		e.client.SayTTS("System Error: Initialization failed.")
		return
	}

	// 播放等待音
	e.client.SetMusicOnHold()
	defer e.client.StopMusicOnHold() // 注意清理

	// Agent 会在这里接管整个对话与工具调用的生命周期
	err = ivrAgent.Run(ctx, e.systemPrompt)

	if err != nil {
		// 如果是我们预期的通话结束（挂断或转接），平滑退出
		if errors.Is(err, tools.ErrCallEnded) {
			return
		}
		// 如果是因为 MaxStep 达到限制退出（Eino 会抛出相应 err 或正常退出不带 err）
		// 我们在此统一做兜底
		e.client.SayTTS(e.cfg.IVR.ContextLimitMsg)
	}
}
