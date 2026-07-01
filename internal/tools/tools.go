// Package tools 提供 IVR Agent 可调用的各类工具的共享符号。
//
// 这里仅存放跨工具共享的语义（如用于中断 Agent 循环的哨兵错误），
// 具体工具实现被拆分到独立子包中，便于按需维护与单元测试。
package tools

import "fmt"

// ErrCallEnded 是用于中断大模型 Agent 循环的特殊错误。
// 当挂断或转接等动作完成后，工具会返回该错误，由上层引擎识别并平滑退出。
var ErrCallEnded = fmt.Errorf("call ended")
