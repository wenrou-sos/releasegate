package domain

import "time"

// Release 表示一次计划中的生产变更。
type Release struct {
	ID          string
	Name        string
	Version     string
	Project     string
	Description string
	Owner       string
	Status      Status
	WindowStart time.Time
	WindowEnd   time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Transition 在状态机约束下推进发布状态，并刷新更新时间。
func (r *Release) Transition(target Status, now time.Time) error {
	if !r.Status.CanTransitionTo(target) {
		return NewInvalidTransition(r.Status, target)
	}
	r.Status = target
	r.UpdatedAt = now
	return nil
}

// InWindow 判断给定时间是否落在发布窗口内。
func (r *Release) InWindow(now time.Time) bool {
	return !now.Before(r.WindowStart) && !now.After(r.WindowEnd)
}

// IsActive 判断发布是否仍处于可继续推进的非终态。
func (r *Release) IsActive() bool {
	return !r.Status.IsTerminal()
}
