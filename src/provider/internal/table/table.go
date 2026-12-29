// Package table 提供表格（Table）、记录（Record）与附件（Attachment）的
// 存储与 HTTP 处理器。
//
// 表格与表单一一对应，表格标识等于表单标识；表格随表单存在，不提供独立创建、
// 独立删除或独立设计字段。表格元信息与索引是可重建缓存，records/ 下的记录
// 对象是唯一事实来源。
//
// 管理端点（须带服务 JWT，scope work:provider）：
//
//	GET    /forms/{formId}/table                            读取表格元信息
//	GET    /forms/{formId}/table/records                    分页列出记录
//	GET    /forms/{formId}/table/records/{recordId}         读取一条记录
//	DELETE /forms/{formId}/table/records/{recordId}         删除一条记录（幂等）
//	GET    /forms/{formId}/table/export                     导出 CSV 或 JSONL
//	GET    /forms/{formId}/attachments/{attachmentId}       读取附件正文
//
// 对象键：tables/<表单ID>/{meta.json,index.json,records/<记录ID>.json} 与
// attachments/<表单ID>/<附件ID>/{meta.json,content}。
package table

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/quanttide/qtcloud-work-provider/internal/form"
)

// 分页上限。
const (
	defaultLimit = 50
	maxLimit     = 200
)

// Meta 是表格元信息；字段来自表单当前定义，记录数量来自记录对象。
type Meta struct {
	FormID      string       `json:"formId"`
	Fields      []form.Field `json:"fields"`
	RecordCount int          `json:"recordCount"`
	UpdatedAt   string       `json:"updatedAt"`
}

// Record 是一条提交记录。记录对象是表格的事实来源。
type Record struct {
	ID          string         `json:"id"`
	FormID      string         `json:"formId"`
	SubmittedAt string         `json:"submittedAt"`
	Data        map[string]any `json:"data"`
}

// AttachmentRef 是记录中保存的附件引用。
type AttachmentRef struct {
	AttachmentID string `json:"attachmentId"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"contentType"`
}

// AttachmentMeta 是附件的元信息；RecordID 为空表示尚未绑定记录。
type AttachmentMeta struct {
	AttachmentID string `json:"attachmentId"`
	FieldID      string `json:"fieldId"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"contentType"`
	RecordID     string `json:"recordId,omitempty"`
}

// SubmissionError 表示提交写入时字段或附件约束失败；公开填写处理据此映射错误码。
type SubmissionError struct {
	Status  int
	Code    string
	Message string
}

func (e *SubmissionError) Error() string { return e.Message }

func attachmentIDOf(raw any) (string, bool) {
	switch v := raw.(type) {
	case map[string]any:
		id, ok := v["attachmentId"].(string)
		return id, ok
	case AttachmentRef:
		return v.AttachmentID, true
	case *AttachmentRef:
		if v == nil {
			return "", false
		}
		return v.AttachmentID, true
	default:
		return "", false
	}
}

func attachmentIDsInData(data map[string]any) []string {
	ids := make([]string, 0)
	for _, value := range data {
		if id, ok := attachmentIDOf(value); ok && id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// csvValue 把记录中的字段值转成 CSV 单元格文本。
func csvValue(field form.Field, raw any) string {
	if raw == nil {
		return ""
	}
	switch field.Type {
	case form.TypeMultiselect:
		return strings.Join(stringSlice(raw), ";")
	case form.TypeFile:
		switch v := raw.(type) {
		case map[string]any:
			if name, ok := v["name"].(string); ok {
				return name
			}
		case AttachmentRef:
			return v.Name
		case *AttachmentRef:
			if v != nil {
				return v.Name
			}
		}
		return ""
	case form.TypeNumber:
		switch v := raw.(type) {
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case int:
			return strconv.Itoa(v)
		case int64:
			return strconv.FormatInt(v, 10)
		case string:
			return v
		}
		return fmt.Sprint(raw)
	}
	switch v := raw.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case []any:
		return strings.Join(stringSlice(v), ";")
	case []string:
		return strings.Join(v, ";")
	default:
		return fmt.Sprint(v)
	}
}

func stringSlice(raw any) []string {
	switch v := raw.(type) {
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return v
	default:
		return nil
	}
}

// filterData 按当前字段过滤记录值：删除字段后旧值仍留在记录对象中，但不进导出。
func filterData(fields []form.Field, data map[string]any) map[string]any {
	out := make(map[string]any, len(fields))
	for _, field := range fields {
		if value, ok := data[field.ID]; ok {
			out[field.ID] = value
		}
	}
	return out
}

func parseLimit(raw string) (int, bool) {
	if raw == "" {
		return defaultLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > maxLimit {
		return 0, false
	}
	return n, true
}
