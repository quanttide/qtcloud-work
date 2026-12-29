package table

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-work-provider/internal/form"
	"github.com/quanttide/qtcloud-work-provider/internal/store"
)

type indexFile struct {
	Records []indexEntry `json:"records"`
}

type indexEntry struct {
	ID          string `json:"id"`
	SubmittedAt string `json:"submittedAt"`
}

func metaKey(formID string) string {
	return "tables/" + formID + "/meta.json"
}

func indexKey(formID string) string {
	return "tables/" + formID + "/index.json"
}

func recordsPrefix(formID string) string {
	return "tables/" + formID + "/records/"
}

func recordKey(formID, recordID string) string {
	return recordsPrefix(formID) + recordID + ".json"
}

func attachmentPrefix(formID, attachmentID string) string {
	return "attachments/" + formID + "/" + attachmentID + "/"
}

func attachmentMetaKey(formID, attachmentID string) string {
	return attachmentPrefix(formID, attachmentID) + "meta.json"
}

func attachmentContentKey(formID, attachmentID string) string {
	return attachmentPrefix(formID, attachmentID) + "content"
}

func newID(prefix string) string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
	}
	return prefix + hex.EncodeToString(b[:])
}

func (h *Handler) timestamp() string {
	return h.now().UTC().Format(time.RFC3339)
}

func sortRecordsAsc(records []Record) {
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].SubmittedAt != records[j].SubmittedAt {
			return records[i].SubmittedAt < records[j].SubmittedAt
		}
		return records[i].ID < records[j].ID
	})
}

func sortRecordsDesc(records []Record) {
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].SubmittedAt != records[j].SubmittedAt {
			return records[i].SubmittedAt > records[j].SubmittedAt
		}
		return records[i].ID > records[j].ID
	})
}

func (h *Handler) loadMeta(formID string) (*Meta, error) {
	raw, err := h.st.GetObject(metaKey(formID))
	if err != nil {
		return nil, err
	}
	var meta Meta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, fmt.Errorf("解析表格元信息: %w", err)
	}
	if meta.Fields == nil {
		meta.Fields = []form.Field{}
	}
	return &meta, nil
}

func (h *Handler) saveMeta(meta *Meta) error {
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(metaKey(meta.FormID), raw)
}

// loadRecords 从 records/ 读取全部记录对象；记录对象是事实来源。
func (h *Handler) loadRecords(formID string) ([]Record, error) {
	keys, err := h.st.List(recordsPrefix(formID))
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(keys))
	for _, key := range keys {
		name := strings.TrimPrefix(key, recordsPrefix(formID))
		if name == key || strings.Contains(name, "/") || !strings.HasSuffix(name, ".json") {
			continue
		}
		raw, err := h.st.GetObject(key)
		if err != nil {
			return nil, err
		}
		var rec Record
		if err := json.Unmarshal(raw, &rec); err != nil {
			return nil, fmt.Errorf("解析记录 %s: %w", key, err)
		}
		if rec.Data == nil {
			rec.Data = map[string]any{}
		}
		if rec.ID == "" {
			rec.ID = strings.TrimSuffix(name, ".json")
		}
		if rec.FormID == "" {
			rec.FormID = formID
		}
		records = append(records, rec)
	}
	return records, nil
}

func (h *Handler) loadRecord(formID, recordID string) (*Record, error) {
	raw, err := h.st.GetObject(recordKey(formID, recordID))
	if err != nil {
		return nil, err
	}
	var rec Record
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, fmt.Errorf("解析记录 %s: %w", recordID, err)
	}
	if rec.Data == nil {
		rec.Data = map[string]any{}
	}
	if rec.ID == "" {
		rec.ID = recordID
	}
	if rec.FormID == "" {
		rec.FormID = formID
	}
	return &rec, nil
}

func (h *Handler) saveRecord(rec *Record) error {
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(recordKey(rec.FormID, rec.ID), raw)
}

// reconcile 以记录对象为准重建表格元信息与索引，返回按提交时间正序的记录。
// changeAt 用于把本次变更（提交或删除）的时间并入 updatedAt。
func (h *Handler) reconcile(sf *form.StoredForm, changeAt string) ([]Record, *Meta, error) {
	formID := sf.ID
	records, err := h.loadRecords(formID)
	if err != nil {
		return nil, nil, err
	}
	sortRecordsAsc(records)

	fields := sf.Fields
	if fields == nil {
		fields = []form.Field{}
	}
	meta := &Meta{
		FormID:      formID,
		Fields:      fields,
		RecordCount: len(records),
		UpdatedAt:   sf.UpdatedAt,
	}
	if existing, err := h.loadMeta(formID); err == nil && existing.UpdatedAt > meta.UpdatedAt {
		meta.UpdatedAt = existing.UpdatedAt
	}
	for _, rec := range records {
		if rec.SubmittedAt > meta.UpdatedAt {
			meta.UpdatedAt = rec.SubmittedAt
		}
	}
	if changeAt > meta.UpdatedAt {
		meta.UpdatedAt = changeAt
	}
	if err := h.saveMeta(meta); err != nil {
		return nil, nil, err
	}

	entries := make([]indexEntry, 0, len(records))
	for _, rec := range records {
		entries = append(entries, indexEntry{ID: rec.ID, SubmittedAt: rec.SubmittedAt})
	}
	raw, err := json.MarshalIndent(indexFile{Records: entries}, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	if err := h.st.PutObject(indexKey(formID), raw); err != nil {
		return nil, nil, err
	}
	return records, meta, nil
}

func (h *Handler) loadAttachmentMeta(formID, attachmentID string) (*AttachmentMeta, error) {
	raw, err := h.st.GetObject(attachmentMetaKey(formID, attachmentID))
	if err != nil {
		return nil, err
	}
	var meta AttachmentMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, fmt.Errorf("解析附件元信息: %w", err)
	}
	if meta.AttachmentID == "" {
		meta.AttachmentID = attachmentID
	}
	return &meta, nil
}

func (h *Handler) saveAttachmentMeta(formID string, meta *AttachmentMeta) error {
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(attachmentMetaKey(formID, meta.AttachmentID), raw)
}

// SyncMeta 按表单当前字段重建表格元信息与索引（供表单创建与字段修改后同步）。
func (h *Handler) SyncMeta(formID string, fields []form.Field, now string) error {
	sf := &form.StoredForm{ID: formID, Fields: fields, UpdatedAt: now}
	_, _, err := h.reconcile(sf, now)
	return err
}

// SaveAttachment 保存一份尚未绑定记录的附件，返回附件元信息。
// 内容类型为空时按 application/octet-stream 保存。
func (h *Handler) SaveAttachment(formID, fieldID, name, contentType string, content []byte) (*AttachmentMeta, error) {
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	meta := &AttachmentMeta{
		AttachmentID: newID("att-"),
		FieldID:      fieldID,
		Name:         name,
		Size:         int64(len(content)),
		ContentType:  contentType,
	}
	if err := h.st.PutObject(attachmentContentKey(formID, meta.AttachmentID), content); err != nil {
		return nil, err
	}
	if err := h.saveAttachmentMeta(formID, meta); err != nil {
		return nil, err
	}
	return meta, nil
}

// WriteSubmission 写入一条提交记录：解析附件引用并绑定附件、生成记录标识与提交时间、
// 重建索引与元信息。调用方须已完成字段级校验（必填、类型、选项、日期与未知字段）。
//
// 记录对象先落盘，是事实来源；索引与元信息只是缓存，失败时下一次读取会重建。
func (h *Handler) WriteSubmission(sf *form.StoredForm, data map[string]any) (*Record, error) {
	formID := sf.ID
	recData := make(map[string]any, len(data))
	for key, value := range data {
		recData[key] = value
	}

	pending := make([]*AttachmentMeta, 0)
	for _, field := range sf.Fields {
		if field.Type != form.TypeFile {
			continue
		}
		raw, ok := recData[field.ID]
		if !ok || raw == nil {
			continue
		}
		attachmentID, ok := attachmentIDOf(raw)
		if !ok || attachmentID == "" {
			return nil, &SubmissionError{
				Status:  http.StatusBadRequest,
				Code:    "invalid_request",
				Message: fmt.Sprintf("字段 %s 的附件引用不合法", field.ID),
			}
		}
		meta, err := h.loadAttachmentMeta(formID, attachmentID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, &SubmissionError{
					Status:  http.StatusBadRequest,
					Code:    "invalid_request",
					Message: fmt.Sprintf("字段 %s 的附件不存在或不属于该表单", field.ID),
				}
			}
			return nil, err
		}
		if meta.FieldID != field.ID {
			return nil, &SubmissionError{
				Status:  http.StatusBadRequest,
				Code:    "invalid_request",
				Message: fmt.Sprintf("字段 %s 的附件不属于该字段", field.ID),
			}
		}
		if meta.RecordID != "" {
			return nil, &SubmissionError{
				Status:  http.StatusConflict,
				Code:    "conflict",
				Message: fmt.Sprintf("字段 %s 的附件已绑定其他记录", field.ID),
			}
		}
		pending = append(pending, meta)
		recData[field.ID] = AttachmentRef{
			AttachmentID: meta.AttachmentID,
			Name:         meta.Name,
			Size:         meta.Size,
			ContentType:  meta.ContentType,
		}
	}

	now := h.timestamp()
	rec := &Record{
		ID:          newID("rec-"),
		FormID:      formID,
		SubmittedAt: now,
		Data:        recData,
	}
	if err := h.saveRecord(rec); err != nil {
		return nil, err
	}
	for _, meta := range pending {
		meta.RecordID = rec.ID
		if err := h.saveAttachmentMeta(formID, meta); err != nil {
			log.Printf("table: 绑定附件失败（记录已写入）: %v", err)
		}
	}
	if _, _, err := h.reconcile(sf, now); err != nil {
		log.Printf("table: 重建索引失败（记录已写入）: %v", err)
	}
	return rec, nil
}
