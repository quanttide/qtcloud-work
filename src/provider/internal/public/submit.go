package public

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/table"
)

const (
	maxRequestBytes  = 1 << 20
	maxTextRunes     = 500
	maxTextareaRunes = 5000
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type submitRequest struct {
	Data map[string]any `json:"data"`
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	sf, ok := h.lookupForm(w, r.PathValue("token"))
	if !ok {
		return
	}
	if sf.Status != form.StatusPublished {
		writeError(w, http.StatusConflict, "conflict", "表单已关闭，不能提交")
		return
	}

	var req submitRequest
	if status, code, msg := decodeSubmitBody(w, r, &req); status != 0 {
		writeError(w, status, code, msg)
		return
	}
	if req.Data == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体缺少 data")
		return
	}

	known := make(map[string]bool, len(sf.Fields))
	for _, field := range sf.Fields {
		known[field.ID] = true
	}
	for key := range req.Data {
		if !known[key] {
			writeError(w, http.StatusConflict, "conflict", "表单字段已变化，请刷新后重新填写")
			return
		}
	}

	data := make(map[string]any, len(sf.Fields))
	for _, field := range sf.Fields {
		raw, present := req.Data[field.ID]
		if !present || raw == nil {
			if field.Required {
				writeError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("字段 %s 必填", field.ID))
				return
			}
			continue
		}
		value, keep, err := normalizeFieldValue(field, raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf("字段 %s %s", field.ID, err.Error()))
			return
		}
		if keep {
			data[field.ID] = value
		}
	}

	rec, err := h.table.WriteSubmission(sf, data)
	if err != nil {
		var subErr *table.SubmissionError
		if errors.As(err, &subErr) {
			writeError(w, subErr.Status, subErr.Code, subErr.Message)
			return
		}
		log.Printf("public: 写入提交失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "提交失败")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{
		"recordId":    rec.ID,
		"submittedAt": rec.SubmittedAt,
	})
}

// decodeSubmitBody 读取公开提交请求体；超过 1 MiB 回 413，非法 JSON 回 400。
func decodeSubmitBody(w http.ResponseWriter, r *http.Request, dst any) (int, string, string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB"
		}
		return http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON"
	}
	return 0, "", ""
}

// normalizeFieldValue 按字段类型校验并规整提交值；required 空值回「必填」，
// 非必填空值按未填写处理（不写入 data）。
func normalizeFieldValue(field form.Field, raw any) (any, bool, error) {
	switch field.Type {
	case form.TypeText, form.TypeTextarea:
		s, ok := raw.(string)
		if !ok {
			return nil, false, errors.New("须为字符串")
		}
		if strings.TrimSpace(s) == "" {
			if field.Required {
				return nil, false, errors.New("必填")
			}
			return nil, false, nil
		}
		limit := maxTextRunes
		if field.Type == form.TypeTextarea {
			limit = maxTextareaRunes
		}
		if utf8.RuneCountInString(s) > limit {
			return nil, false, fmt.Errorf("最长 %d 字符", limit)
		}
		return s, true, nil
	case form.TypeNumber:
		n, ok := raw.(float64)
		if !ok {
			return nil, false, errors.New("须为数字")
		}
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, false, errors.New("须为有限数字")
		}
		return n, true, nil
	case form.TypeSelect:
		s, ok := raw.(string)
		if !ok {
			return nil, false, errors.New("须为字符串")
		}
		if s == "" {
			if field.Required {
				return nil, false, errors.New("必填")
			}
			return nil, false, nil
		}
		if !containsOption(field.Options, s) {
			return nil, false, errors.New("须为选项之一")
		}
		return s, true, nil
	case form.TypeMultiselect:
		items, ok := raw.([]any)
		if !ok {
			return nil, false, errors.New("须为字符串数组")
		}
		if len(items) == 0 {
			if field.Required {
				return nil, false, errors.New("必填")
			}
			return nil, false, nil
		}
		out := make([]string, 0, len(items))
		seen := make(map[string]bool, len(items))
		for _, item := range items {
			s, ok := item.(string)
			if !ok {
				return nil, false, errors.New("须为字符串数组")
			}
			if !containsOption(field.Options, s) {
				return nil, false, errors.New("选项不合法")
			}
			if seen[s] {
				return nil, false, errors.New("选项重复")
			}
			seen[s] = true
			out = append(out, s)
		}
		return out, true, nil
	case form.TypeDate:
		s, ok := raw.(string)
		if !ok {
			return nil, false, errors.New("须为字符串")
		}
		if s == "" {
			if field.Required {
				return nil, false, errors.New("必填")
			}
			return nil, false, nil
		}
		if !datePattern.MatchString(s) {
			return nil, false, errors.New("日期格式须为 YYYY-MM-DD")
		}
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return nil, false, errors.New("日期不合法")
		}
		return s, true, nil
	case form.TypeFile:
		obj, ok := raw.(map[string]any)
		if !ok {
			return nil, false, errors.New("附件引用不合法")
		}
		id, ok := obj["attachmentId"].(string)
		if !ok || strings.TrimSpace(id) == "" {
			return nil, false, errors.New("附件引用不合法")
		}
		return map[string]any{"attachmentId": id}, true, nil
	default:
		return nil, false, errors.New("类型不支持")
	}
}

func containsOption(options []string, value string) bool {
	for _, option := range options {
		if option == value {
			return true
		}
	}
	return false
}
