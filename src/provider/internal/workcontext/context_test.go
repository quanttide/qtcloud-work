package workcontext

import (
	"strings"
	"testing"
)

func TestSnapshotRenderAndCompose(t *testing.T) {
	snapshot := Snapshot{
		Workspace:   "daily",
		Title:       "日常整理",
		Description: "每天的工作区",
		Resources: []Resource{
			{
				Category:  "journal",
				Name:      "report.md",
				UpdatedAt: "2026-12-17T10:00:00Z",
				Content:   "# 报告\n\n内容",
			},
		},
	}
	rendered := snapshot.Render()
	for _, expected := range []string{"工作区：日常整理（daily）", "说明：每天的工作区", "## 类别：journal", "workspaces/daily/categories/journal/artifacts/report.md"} {
		if !strings.Contains(rendered, expected) {
			t.Fatalf("Render() 缺少 %q:\n%s", expected, rendered)
		}
	}
	if strings.Contains(rendered, "# 报告") {
		t.Fatalf("Render() 不应直接包含产物正文:\n%s", rendered)
	}
	message := Compose(&snapshot, "总结一下")
	if !strings.Contains(message, "总结一下") || !strings.Contains(message, "report.md") {
		t.Fatalf("Compose() = %q", message)
	}
	if snapshot.Digest() == "" {
		t.Fatal("Digest() 为空")
	}
	changed := snapshot
	changed.Resources = append([]Resource(nil), snapshot.Resources...)
	changed.Resources[0].UpdatedAt = "2026-12-18T10:00:00Z"
	if changed.Digest() == snapshot.Digest() {
		t.Fatal("更新时间变化后 Digest() 未变化")
	}
	changedContent := snapshot
	changedContent.Resources = append([]Resource(nil), snapshot.Resources...)
	changedContent.Resources[0].Content = "更新后的内容"
	if changedContent.WorkspaceDigest() == snapshot.WorkspaceDigest() {
		t.Fatal("产物内容变化后 WorkspaceDigest() 未变化")
	}
}

func TestSnapshotRenderEmptyAndOmitted(t *testing.T) {
	empty := Snapshot{Workspace: "empty"}
	if rendered := empty.Render(); !strings.Contains(rendered, "工作区内暂无产物") {
		t.Fatalf("空快照 Render() = %q", rendered)
	}
	omitted := Snapshot{Workspace: "empty", Omitted: []string{"journal/large.md"}}
	if rendered := omitted.Render(); !strings.Contains(rendered, "journal/large.md") {
		t.Fatalf("Omitted Render() = %q", rendered)
	}
}
