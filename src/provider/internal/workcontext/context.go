// Package workcontext 组装交给 Agent 的工作区上下文。
//
// 这里只做领域快照的渲染与摘要，不依赖 HTTP 与 qtcloud-pi；工作区快照由
// assistant 从对象存储读取工作区与产物组装。
package workcontext

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Resource 是一个进入上下文的工作区产物快照。
type Resource struct {
	Category  string
	Name      string
	UpdatedAt string
	Content   string
}

// Snapshot 是某个工作区的产物快照。
type Snapshot struct {
	Workspace   string
	Title       string
	Description string
	Resources   []Resource
	// Omitted 记录因非文本原因未附正文的产物路径。
	Omitted []string
}

// WorkspaceRoot 返回工作区产物在 Agent 沙箱中的目录。
func WorkspaceRoot(workspace string) string {
	return fmt.Sprintf("workspaces/%s", workspace)
}

// ArtifactPath 返回单个工作区产物在 Agent 沙箱中的相对路径。
func ArtifactPath(workspace, category, name string) string {
	return fmt.Sprintf("%s/categories/%s/artifacts/%s", WorkspaceRoot(workspace), category, name)
}

// FilePath 返回单个产物在 Agent 沙箱中的相对路径。
func (s Snapshot) FilePath(category, name string) string {
	return ArtifactPath(s.Workspace, category, name)
}

// Render 把资料清单渲染成给 Agent 的文本上下文。
// 产物正文不进入上下文，以沙箱文件为准，由 Agent 按需读取。
func (s Snapshot) Render() string {
	var b strings.Builder
	name := s.Workspace
	if s.Title != "" && s.Title != s.Workspace {
		name = fmt.Sprintf("%s（%s）", s.Title, s.Workspace)
	}
	b.WriteString("[工作区资料]\n")
	fmt.Fprintf(&b, "工作区：%s\n", name)
	if s.Description != "" {
		fmt.Fprintf(&b, "说明：%s\n", s.Description)
	}
	fmt.Fprintf(&b, "沙箱目录：%s/\n", WorkspaceRoot(s.Workspace))
	b.WriteString("工作区产物已同步到沙箱文件，需要内容时请读取文件；修改文件或按类别目录新增/删除文件后，系统会列出变更，由用户确认写回工作区。\n")
	if len(s.Resources) == 0 {
		b.WriteString("工作区内暂无产物。\n")
	}
	category := ""
	for _, resource := range s.Resources {
		if resource.Category != category {
			category = resource.Category
			fmt.Fprintf(&b, "\n## 类别：%s\n", category)
		}
		line := fmt.Sprintf("- %s", s.FilePath(resource.Category, resource.Name))
		if resource.UpdatedAt != "" {
			line += fmt.Sprintf("（更新于 %s）", resource.UpdatedAt)
		}
		b.WriteString(line + "\n")
	}
	if len(s.Omitted) > 0 {
		fmt.Fprintf(&b, "\n以下产物不是 UTF-8 文本，未同步到工作区：%s\n", strings.Join(s.Omitted, "、"))
	}
	return strings.TrimRight(b.String(), "\n")
}

// Digest 是资料清单与产物内容的摘要，用于判断上下文是否需要重新注入。
func (s Snapshot) Digest() string {
	sum := sha256.Sum256([]byte(s.Render() + "\x00" + s.WorkspaceDigest()))
	return hex.EncodeToString(sum[:])
}

// WorkspaceDigest 是完整产物内容的摘要，用于判断工作区文件是否需要重新同步。
func (s Snapshot) WorkspaceDigest() string {
	h := sha256.New()
	for _, resource := range s.Resources {
		fmt.Fprintf(h, "%s/%s/%s\x00%s\x00", resource.Category, resource.Name, resource.UpdatedAt, resource.Content)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Compose 把工作区资料上下文与用户消息拼成发给 Agent 的文本。
func Compose(snapshot *Snapshot, message string) string {
	if snapshot == nil {
		return message
	}
	return snapshot.Render() + "\n\n---\n\n[用户消息]\n" + message
}
