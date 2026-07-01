// Package hangup 挂断电话工具：播放结束语后结束通话。
package hangup

import (
	"context"
	"unicode/utf8"

	"tel42ai/internal/telecom"
	"tel42ai/internal/tools"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// Req 是 hangup_call 工具的入参。
type Req struct {
	SpeechText string `json:"speech_text" jsonschema:"description=Final goodbye message"`
}

// Resp 是 hangup_call 工具的返回值。
type Resp struct {
	Status string `json:"status"`
}

// New 构造一个 hangup_call 工具：播放结束语后触发 ErrCallEnded 中断 Agent 循环。
func New(client telecom.Client, maxSpeechLen int) (tool.InvokableTool, error) {
	return utils.InferTool("hangup_call", "Speak a final message and hang up the call",
		func(ctx context.Context, req *Req) (*Resp, error) {
			if utf8.RuneCountInString(req.SpeechText) <= maxSpeechLen && req.SpeechText != "" {
				client.SayTTS(req.SpeechText)
			}
			// 触发 ErrCallEnded 中断 Agent 继续执行
			return &Resp{Status: "Call ended successfully."}, tools.ErrCallEnded
		})
}
