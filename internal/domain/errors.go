package domain

import (
	"errors"
	"fmt"
)

// 领域层错误哨兵值，供上层做精确匹配与 HTTP 映射。
var (
	ErrNotFound            = errors.New("资源不存在")
	ErrInvalidTransition   = errors.New("非法的状态迁移")
	ErrInvalidState        = errors.New("当前状态不允许该操作")
	ErrValidation          = errors.New("参数校验失败")
	ErrConflict            = errors.New("请求存在冲突")
	ErrDuplicate           = errors.New("重复提交")
	ErrPolicyNotSatisfied  = errors.New("发布不满足策略门禁")
	ErrReleaseWindowClosed = errors.New("当前不在发布窗口内")
)

// NewInvalidTransition 构造带上下文的状态迁移错误。
func NewInvalidTransition(from, to Status) error {
	return fmt.Errorf("%w: 不允许从「%s」迁移到「%s」", ErrInvalidTransition, from.Label(), to.Label())
}
