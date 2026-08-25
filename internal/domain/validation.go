package domain

import (
	"fmt"
	"strings"
)

// maxFieldLength 是通用文本字段的长度上限。
const maxFieldLength = 500

// CreateReleaseInput 是创建发布所需的输入，独立于持久化实体。
type CreateReleaseInput struct {
	Name        string
	Version     string
	Project     string
	Description string
	Owner       string
	WindowStart string
	WindowEnd   string
}

// ValidateReleaseFields 校验创建发布的核心字段，返回中文错误信息。
func ValidateReleaseFields(input CreateReleaseInput) error {
	var problems []string
	if strings.TrimSpace(input.Name) == "" {
		problems = append(problems, "名称不能为空")
	}
	if strings.TrimSpace(input.Version) == "" {
		problems = append(problems, "版本不能为空")
	}
	if strings.TrimSpace(input.Project) == "" {
		problems = append(problems, "所属项目不能为空")
	}
	if strings.TrimSpace(input.Owner) == "" {
		problems = append(problems, "负责人不能为空")
	}
	if len(input.Name) > maxFieldLength || len(input.Project) > maxFieldLength || len(input.Description) > maxFieldLength {
		problems = append(problems, fmt.Sprintf("文本字段长度不能超过 %d 个字符", maxFieldLength))
	}
	if len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrValidation, strings.Join(problems, "；"))
	}
	return nil
}
