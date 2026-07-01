// Package promptinput 提示输入工具：向呼叫方播报语音并等待 DTMF 按键输入。
package promptinput

import (
	"context"
	"fmt"
	"unicode/utf8"

	"tel42ai/internal/telecom"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// Req 是 prompt_input 工具的入参。
type Req struct {
	SpeechText string `json:"speech_text" jsonschema:"description=Text to be spoken"`
	InputType  string `json:"input_type" jsonschema:"enum=single_digit,enum=digits_with_hash,description=Expected input format"`
	MaxDigits  int    `json:"max_digits" jsonschema:"description=Max digits to collect"`
}

// Resp 是 prompt_input 工具的返回值。
type Resp struct {
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

// New 构造一个 prompt_input 工具：先播放 TTS，再采集用户 DTMF 输入。
func New(client telecom.Client, maxSpeechLen int) (tool.InvokableTool, error) {
	return utils.InferTool("prompt_input", "Speak to the caller and wait for their DTMF keypad input",
		func(ctx context.Context, req *Req) (*Resp, error) {
			if utf8.RuneCountInString(req.SpeechText) > maxSpeechLen {
				return &Resp{Error: "System Error: Your speech_text was too long. Please retry with a much shorter text."}, nil
			}

			ivrMode := "hash"
			if req.InputType == "single_digit" {
				ivrMode = "single"
			}

			userInput, err := client.SayTTSWithInput(req.SpeechText, ivrMode)
			if err != nil {
				return &Resp{Error: "System Error: TTS playback failed or error retrieving input."}, nil
			}

			if userInput == "" {
				return &Resp{Result: "System: User did not input anything or timeout occurred. Politely remind them and call prompt_input again."}, nil
			}
			return &Resp{Result: fmt.Sprintf("User entered: %s", userInput)}, nil
		})
}
