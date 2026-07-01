// Package command 执行系统命令工具：在白名单约束下执行本地命令并把输出回传给大模型。
package command

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"tel42ai/internal/config"
	"tel42ai/internal/telecom"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// Req 是 execute_command 工具的入参。
type Req struct {
	SpeechText string `json:"speech_text" jsonschema:"description=Message to say before executing the command"`
	Command    string `json:"command" jsonschema:"description=The command to execute"`
	Args       string `json:"args" jsonschema:"description=Arguments for the command as a single string"`
}

// Resp 是 execute_command 工具的返回值。
type Resp struct {
	Result string `json:"result"`
}

// New 构造一个 execute_command 工具：先播报提示音，再校验白名单并执行命令。
func New(client telecom.Client, cfg *config.CommandConfig) (tool.InvokableTool, error) {
	return utils.InferTool("execute_command", "Execute a whitelisted system command",
		func(ctx context.Context, req *Req) (*Resp, error) {
			if req.SpeechText != "" {
				client.SayTTS(req.SpeechText)
			}
			if !slices.Contains(cfg.Whitelist, req.Command) {
				return &Resp{Result: fmt.Sprintf("Error: Command '%s' not in whitelist.", req.Command)}, nil
			}

			cmd := exec.Command(req.Command)
			if req.Args != "" {
				cmd = exec.Command(req.Command, strings.Fields(req.Args)...)
			}

			timeout := time.Duration(cfg.Timeout) * time.Second
			if timeout <= 0 {
				timeout = 30 * time.Second
			}

			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			cmd = exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)

			out, err := cmd.CombinedOutput()
			if err != nil {
				if ctx.Err() == context.DeadlineExceeded {
					return &Resp{Result: fmt.Sprintf("Command timed out after %d seconds. Partial output: %s", cfg.Timeout, string(out))}, nil
				}
				return &Resp{Result: fmt.Sprintf("Failed: %v, Output: %s", err, string(out))}, nil
			}
			return &Resp{Result: fmt.Sprintf("Command output: %s", string(out))}, nil
		})
}
