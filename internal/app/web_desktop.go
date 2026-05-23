package app

import "github.com/alaric-ai/alaric/internal/desktop"

func webDesktopCapabilities() desktop.Capabilities {
	return desktop.NewService().Capabilities()
}
