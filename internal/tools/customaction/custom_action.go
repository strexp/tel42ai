// Package customaction 动态行为工具：根据配置（如 Transfer 转接）为每个 action 注入一个工具。
package customaction

import (
	"context"

	"tel42ai/internal/config"
	"tel42ai/internal/telecom"
	"tel42ai/internal/tools"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// Req 是动态行为工具的入参。
type Req struct {
	SpeechText string `json:"speech_text" jsonschema:"description=Message to say before executing action"`
}

// Resp 是动态行为工具的返回值。
type Resp struct {
	Status string `json:"status"`
}

// Build 根据配置中的 actions 列表，为每个 action 构造一个 InvokableTool。
// 对于 transfer 类型动作，执行后通过 ErrCallEnded 中断 Agent 循环。
func Build(client telecom.Client, actions []config.Action) ([]tool.InvokableTool, error) {
	var einoTools []tool.InvokableTool
	for _, act := range actions {
		actCopy := act // 避免闭包捕获问题
		t, err := utils.InferTool(actCopy.Name, actCopy.Description,
			func(ctx context.Context, req *Req) (*Resp, error) {
				if req.SpeechText != "" {
					client.SayTTS(req.SpeechText)
				}
				if actCopy.ActionType == "transfer" {
					client.Transfer(actCopy.Target)
					return &Resp{Status: "Transfer initiated."}, tools.ErrCallEnded
				}
				return &Resp{Status: "Action executed"}, nil
			})
		if err != nil {
			return nil, err
		}
		einoTools = append(einoTools, t)
	}
	return einoTools, nil
}
