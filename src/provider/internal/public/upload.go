package public

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-work-provider/internal/form"
)

const (
	maxAttachmentBytes   = 16 << 20
	maxMultipartOverhead = 1 << 20
)

type uploadResponse struct {
	AttachmentID string `json:"attachmentId"`
	FieldID      string `json:"fieldId"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	ContentType  string `json:"contentType"`
}

func (h *Handler) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	sf, ok := h.lookupForm(w, r.PathValue("token"))
	if !ok {
		return
	}
	if sf.Status != form.StatusPublished {
		writeError(w, http.StatusConflict, "conflict", "表单已关闭，不能上传附件")
		return
	}

	limit := int64(maxAttachmentBytes + maxMultipartOverhead)
	if r.ContentLength > limit {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "附件超过 16 MiB")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	reader, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求须为 multipart/form-data")
		return
	}

	fieldID, fileName, contentType := "", "", ""
	var content []byte
	hasFile := false
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeMultipartReadError(w, err)
			return
		}
		switch part.FormName() {
		case "fieldId":
			raw, err := io.ReadAll(io.LimitReader(part, 256))
			if err != nil {
				writeMultipartReadError(w, err)
				return
			}
			fieldID = strings.TrimSpace(string(raw))
		case "file":
			fileName = part.FileName()
			contentType = part.Header.Get("Content-Type")
			raw, err := io.ReadAll(io.LimitReader(part, maxAttachmentBytes+1))
			if err != nil {
				writeMultipartReadError(w, err)
				return
			}
			if len(raw) > maxAttachmentBytes {
				writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "附件超过 16 MiB")
				return
			}
			content = raw
			hasFile = true
		default:
			if _, err := io.Copy(io.Discard, part); err != nil {
				writeMultipartReadError(w, err)
				return
			}
		}
		_ = part.Close()
	}

	if !hasFile || len(content) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "缺少附件或附件为空")
		return
	}
	if fieldID == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "缺少 fieldId")
		return
	}
	validField := false
	for _, field := range sf.Fields {
		if field.ID == fieldID && field.Type == form.TypeFile {
			validField = true
			break
		}
	}
	if !validField {
		writeError(w, http.StatusBadRequest, "invalid_request", "fieldId 须为当前表单的 file 类型字段")
		return
	}

	meta, err := h.table.SaveAttachment(sf.ID, fieldID, fileName, contentType, content)
	if err != nil {
		log.Printf("public: 保存附件失败: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "保存附件失败")
		return
	}
	writeJSON(w, http.StatusCreated, uploadResponse{
		AttachmentID: meta.AttachmentID,
		FieldID:      meta.FieldID,
		Name:         meta.Name,
		Size:         meta.Size,
		ContentType:  meta.ContentType,
	})
}

func writeMultipartReadError(w http.ResponseWriter, err error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "附件超过 16 MiB")
		return
	}
	writeError(w, http.StatusBadRequest, "invalid_request", "multipart 请求不合法")
}
