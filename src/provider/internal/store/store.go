// Package store 提供对象存储抽象：按对象键读写与按前缀列举。
//
// 支持两种驱动：
//   - "file"：本地目录（开发环境）
//   - "oss"：阿里云 OSS（生产环境）
package store

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNotFound 表示对象键不存在。
var ErrNotFound = errors.New("store: not found")

// Store 是对象存储的统一接口。
type Store interface {
	// Get 读对象正文；键不存在回 ErrNotFound。
	Get(key string) ([]byte, error)
	// Put 整份写对象。
	Put(key string, data []byte) error
	// Delete 删除对象；不存在时幂等返回 nil。
	Delete(key string) error
	// List 列出前缀下的对象键（斜杠分隔、按字典序）。
	List(prefix string) ([]string, error)
}

// Config 是存储配置。
type Config struct {
	Driver          string
	Path            string
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
}

// New 按驱动构造存储。
func New(cfg Config) (Store, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Driver)) {
	case "", "file":
		return NewFile(cfg.Path)
	case "oss":
		return NewOSS(cfg)
	default:
		return nil, fmt.Errorf("store: 未知驱动 %q", cfg.Driver)
	}
}
