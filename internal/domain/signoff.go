package domain

import "time"

// Signoff 表示某个发布对检查清单中某一项的确认完成。
type Signoff struct {
	ReleaseID string
	Item      string
	By        string
	At        time.Time
}
