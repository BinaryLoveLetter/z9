// Package plugin 提供 Alaric 的第三方插件系统。
// 插件可以实现 Tools() 和 Commands() 接口来扩展 Alaric 的功能。
//
// 使用方式:
//  1. 实现 Plugin 接口
//  2. 编译为 .so: go build -buildmode=plugin -o myplugin.so
//  3. 在 .alaric.toml 中配置 [plugins] load = ["myplugin.so"]
package plugin

import (
	"fmt"
	"sync"

	"github.com/alaric-ai/alaric/internal/commands"
	"github.com/alaric-ai/alaric/internal/tools"
)

// Plugin 是第三方插件必须实现的接口。
// 导出的符号名必须为 "Plugin"。
//
// 示例:
//
//	package main
//	import "github.com/alaric-ai/alaric/internal/plugin"
//	var Plugin myPlugin
//	type myPlugin struct{}
//	func (p myPlugin) Name() string { return "my-plugin" }
//	func (p myPlugin) Init(cfg map[string]any) error { return nil }
//	func (p myPlugin) Tools() []tools.Tool { return nil }
//	func (p myPlugin) Commands() []commands.Command { return nil }
type Plugin interface {
	// Name 返回插件唯一名称。
	Name() string
	// Init 初始化插件，cfg 来自 .alaric.toml 配置。
	Init(cfg map[string]any) error
	// Tools 返回插件提供的工具列表。
	Tools() []tools.Tool
	// Commands 返回插件提供的命令列表。
	Commands() []commands.Command
}

// Registry 管理已加载的插件。
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]Plugin
}

// NewRegistry 创建插件注册器。
func NewRegistry() *Registry {
	return &Registry{plugins: make(map[string]Plugin)}
}

// Register 注册一个插件。同名插件会被覆盖。
func (r *Registry) Register(p Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.Name() == "" {
		return fmt.Errorf("plugin name is required")
	}
	r.plugins[p.Name()] = p
	return nil
}

// Get 按名称获取插件。
func (r *Registry) Get(name string) (Plugin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.plugins[name]
	return p, ok
}

// AllTools 返回所有插件提供的工具。
func (r *Registry) AllTools() []tools.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var all []tools.Tool
	for _, p := range r.plugins {
		all = append(all, p.Tools()...)
	}
	return all
}

// AllCommands 返回所有插件提供的命令。
func (r *Registry) AllCommands() []commands.Command {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var all []commands.Command
	for _, p := range r.plugins {
		all = append(all, p.Commands()...)
	}
	return all
}

// List 返回所有已注册插件名称。
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.plugins))
	for name := range r.plugins {
		names = append(names, name)
	}
	return names
}

// Count 返回已注册插件数量。
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.plugins)
}
