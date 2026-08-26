// Package clock 提供可注入的时钟抽象，用于隔离时间依赖，
// 使领域逻辑与测试不依赖真实墙钟。
package clock

import "time"

// Clock 返回当前时间。
type Clock interface {
	Now() time.Time
}

// Real 使用系统真实时钟。
type Real struct{}

// Now 返回当前系统时间。
func (Real) Now() time.Time {
	return time.Now()
}

// Fixed 返回固定的时间，主要用于确定性测试。
type Fixed struct {
	Value time.Time
}

// Now 返回预设的固定时间。
func (f Fixed) Now() time.Time {
	return f.Value
}
