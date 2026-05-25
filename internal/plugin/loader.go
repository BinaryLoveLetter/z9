package plugin

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"plugin"
)

// LoadFromDir 从目录加载所有 .so 插件文件和内嵌插件。
// 返回成功加载的插件数量。
func LoadFromDir(r *Registry, dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}

	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) != ".so" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if err := LoadFile(r, path, nil); err != nil {
			slog.Error("plugin.load_failed",
				"file", entry.Name(),
				"path", path,
				"error", err,
			)
			continue
		}
		count++
	}
	return count
}

// LoadFile 从 .so 文件加载一个插件。
// cfg 是可选的初始化配置。
func LoadFile(r *Registry, path string, cfg map[string]any) error {
	return loadNative(r, path, cfg)
}

// loadNative 使用 Go 原生 plugin 包加载 .so 文件。
// 注意: 仅支持 Linux/macOS，Windows 不支持 Go plugin。
func loadNative(r *Registry, path string, cfg map[string]any) error {
	if !isPluginSupported() {
		return fmt.Errorf("plugin loading not supported on this platform (Go plugin requires Linux/macOS)")
	}

	p, err := plugin.Open(path)
	if err != nil {
		return fmt.Errorf("open plugin: %w", err)
	}

	sym, err := p.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("plugin must export 'Plugin' symbol: %w", err)
	}

	plug, ok := sym.(Plugin)
	if !ok {
		return fmt.Errorf("symbol 'Plugin' does not implement plugin.Plugin interface")
	}

	if err := plug.Init(cfg); err != nil {
		return fmt.Errorf("init: %w", err)
	}

	return r.Register(plug)
}

// isPluginSupported 检查当前平台是否支持 Go plugin。
func isPluginSupported() bool {
	// Go plugin 包在 Windows 上不可用
	return os.PathSeparator != '\\'
}
