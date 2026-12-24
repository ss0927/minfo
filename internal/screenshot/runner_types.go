// Package screenshot 定义截图运行器的核心状态结构。

package screenshot

import (
	"context"

	screenshotruntime "minfo/internal/screenshot/runtime"
)

type screenshotRunner struct {
	ctx              context.Context
	sourcePath       string
	dvdMediaInfoPath string
	outputDir        string
	variant          string
	subtitleMode     string
	hdrProcessor     string
	sizeMode         string
	allowLossyPNG    bool
	// skipPNGCompression 为 true 时跳过 oxipng/pngquant（合图中间帧最终拼 JPG，优化无意义）。
	skipPNGCompression bool
	requested        []float64
	settings         screenshotruntime.VariantSettings
	tools            screenshotruntime.Toolchain
	logger           screenshotruntime.Logger
	lossyPNGFiles    map[string]struct{}
	media            screenshotruntime.MediaState
	render           screenshotruntime.RenderState
	subtitleState    screenshotruntime.SubtitleState

	subtitle screenshotruntime.SubtitleSelection

	activeShot screenshotruntime.ActiveShot
}
