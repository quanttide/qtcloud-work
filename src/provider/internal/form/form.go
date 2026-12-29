// Package form 提供表单（Form）的定义、校验与 HTTP 处理器。
//
// 表单负责定义要收集什么：标题、说明、字段、发布状态与填写链接；一份表单
// 对应一张表格。MVP 只保留表单与表格两个核心对象，不引入 Database、Dataset、
// View 等额外概念。
//
// 端点（管理接口，须带服务 JWT，scope work:provider）：
//
//	POST   /forms                    创建表单
//	GET    /forms                    列出表单
//	GET    /forms/{formId}           读取表单
//	PATCH  /forms/{formId}           修改标题、说明或字段
//	POST   /forms/{formId}/publish   发布或重新发布
//	POST   /forms/{formId}/close     关闭
//
// 对象键：forms/<表单ID>.json。
package form

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// 表单状态。
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusClosed    = "closed"
)

// 字段类型。
const (
	TypeText        = "text"
	TypeTextarea    = "textarea"
	TypeNumber      = "number"
	TypeSelect      = "select"
	TypeMultiselect = "multiselect"
	TypeDate        = "date"
	TypeFile        = "file"
)

// 校验与请求上限。
const (
	maxRequestBytes     = 1 << 20
	maxTitleRunes       = 200
	maxDescriptionRunes = 1000
	maxFields           = 100
	maxFieldIDLen       = 64
	maxLabelRunes       = 100
	maxOptions          = 100
)

var (
	fieldIDPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	fieldTypes     = map[string]bool{
		TypeText:        true,
		TypeTextarea:    true,
		TypeNumber:      true,
		TypeSelect:      true,
		TypeMultiselect: true,
		TypeDate:        true,
		TypeFile:        true,
	}
)

// Field 是表单的字段定义。
type Field struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}

// Form 是接口返回的表单对象。
type Form struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Link        *string `json:"link"`
	Fields      []Field `json:"fields"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	PublishedAt *string `json:"publishedAt"`
	ClosedAt    *string `json:"closedAt"`
}

// storedForm 是对象存储里的表单定义，比接口对象多填写令牌、不存派生链接。
type storedForm struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Token       string  `json:"token,omitempty"`
	Fields      []Field `json:"fields"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	PublishedAt *string `json:"publishedAt"`
	ClosedAt    *string `json:"closedAt"`
}

func validateTitle(title string) error {
	if strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > maxTitleRunes {
		return fmt.Errorf("title 须为 1–%d 字符", maxTitleRunes)
	}
	return nil
}

func validateDescription(description string) error {
	if utf8.RuneCountInString(description) > maxDescriptionRunes {
		return fmt.Errorf("description 须为 0–%d 字符", maxDescriptionRunes)
	}
	return nil
}

func validateFields(fields []Field) error {
	if len(fields) > maxFields {
		return fmt.Errorf("fields 最多 %d 项", maxFields)
	}
	seen := make(map[string]bool, len(fields))
	for i, field := range fields {
		if err := validateField(field); err != nil {
			return fmt.Errorf("fields[%d]: %w", i, err)
		}
		if seen[field.ID] {
			return fmt.Errorf("fields[%d]: 字段标识 %q 重复", i, field.ID)
		}
		seen[field.ID] = true
	}
	return nil
}

func validateField(field Field) error {
	if len(field.ID) == 0 || len(field.ID) > maxFieldIDLen || !fieldIDPattern.MatchString(field.ID) {
		return fmt.Errorf("id 须为 1–%d 字符，匹配 %s", maxFieldIDLen, fieldIDPattern.String())
	}
	if strings.TrimSpace(field.Label) == "" || utf8.RuneCountInString(field.Label) > maxLabelRunes {
		return fmt.Errorf("label 须为 1–%d 字符", maxLabelRunes)
	}
	if !fieldTypes[field.Type] {
		return fmt.Errorf("type 不合法：%q", field.Type)
	}
	switch field.Type {
	case TypeSelect, TypeMultiselect:
		if len(field.Options) == 0 || len(field.Options) > maxOptions {
			return fmt.Errorf("选项数量须为 1–%d 项", maxOptions)
		}
		seen := make(map[string]bool, len(field.Options))
		for _, option := range field.Options {
			if strings.TrimSpace(option) == "" {
				return fmt.Errorf("选项不能为空")
			}
			if seen[option] {
				return fmt.Errorf("选项 %q 重复", option)
			}
			seen[option] = true
		}
	default:
		if len(field.Options) > 0 {
			return fmt.Errorf("type 为 %s 时不得提供 options", field.Type)
		}
	}
	return nil
}
