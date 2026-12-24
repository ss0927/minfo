// Package screenshot 本地新增：20 格缩略图合图（contact sheet）。
// 截图流程完成后，用项目自带截图引擎（HDR 色调映射/字幕/SAR 与正常截图一致）
// 额外均匀截取 20 帧拼成一张格子图，与正常截图一起进入 ZIP / 图床链接输出。

package screenshot

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	screenshottimestamps "minfo/internal/screenshot/timestamps"
)

const (
	contactSheetCount    = 20
	contactSheetCols     = 4
	contactSheetThumbW   = 1920
	contactSheetFileName = "contact-sheet.jpg"
)

// appendContactSheet 在截图结果后追加合图文件；失败只记日志，不影响主流程。
func appendContactSheet(ctx context.Context, inputPath, outputDir, subtitleMode, hdrProcessor, sizeMode string, result *ScreenshotsResult, onLog LogHandler) {
	if onLog != nil {
		onLog("[合图] 开始生成 20 格缩略图合图（额外截取 20 帧）...")
	}
	sheet, err := generateContactSheet(ctx, inputPath, outputDir, subtitleMode, hdrProcessor, sizeMode, onLog)
	if err != nil {
		msg := "[合图] 生成失败，已跳过: " + err.Error()
		if onLog != nil {
			onLog(msg)
		}
		result.Logs = mergeUploadLogs(result.Logs, msg)
		return
	}
	result.Files = append(result.Files, sheet)
	msg := "[合图] 已生成 20 格缩略图合图 contact-sheet.jpg"
	if onLog != nil {
		onLog(msg)
	}
	result.Logs = mergeUploadLogs(result.Logs, msg)
}

func generateContactSheet(ctx context.Context, inputPath, outputDir, subtitleMode, hdrProcessor, sizeMode string, onLog LogHandler) (string, error) {
	duration, err := probeMediaDuration(ctx, inputPath)
	if err != nil || duration <= 0 {
		return "", fmt.Errorf("无法读取视频时长")
	}

	framesDir, err := os.MkdirTemp(outputDir, "contact-frames-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(framesDir)

	start := duration * 0.05
	end := duration * 0.95
	timestamps := make([]string, 0, contactSheetCount)
	for i := 0; i < contactSheetCount; i++ {
		pos := start + (end-start)*float64(i)/float64(contactSheetCount-1)
		timestamps = append(timestamps, screenshottimestamps.SecToHMS(pos))
	}

	// 用自带截图引擎截帧：HDR/DV 色调映射、字幕、SAR 处理与正常截图一致。
	// 合图固定 JPG，避免 PNG 体积过大。
	engineLog := onLog
	if onLog != nil {
		engineLog = func(line string) { onLog("[合图] " + line) }
	}
	engineResult, err := runEngineScreenshotsAtTimestampsWithLiveLogs(
		ctx, inputPath, framesDir, VariantPNG, subtitleMode, hdrProcessor, sizeMode, timestamps, false, engineLog,
	)
	if err != nil {
		return "", fmt.Errorf("引擎截帧失败: %w", err)
	}
	frames := engineResult.Files
	sort.Strings(frames)
	if len(frames) == 0 {
		return "", fmt.Errorf("引擎未生成任何帧")
	}

	// 统一缩放并重命名为序号，供 tile 滤镜按序拼接。
	seqDir, err := os.MkdirTemp(outputDir, "contact-seq-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(seqDir)
	for i, frame := range frames {
		out := filepath.Join(seqDir, fmt.Sprintf("%02d.png", i+1))
		args := []string{
			"-hide_banner", "-loglevel", "error", "-y",
			"-i", frame,
			"-vf", fmt.Sprintf("scale=%d:-2:flags=lanczos", contactSheetThumbW),
			out,
		}
		if outBytes, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
			return "", fmt.Errorf("第 %d 帧缩放失败: %s", i+1, strings.TrimSpace(string(outBytes)))
		}
	}

	if onLog != nil {
		onLog("[合图] 20 帧截取完成，正在拼接合图...")
	}
	rows := (len(frames) + contactSheetCols - 1) / contactSheetCols
	sheetPath := filepath.Join(outputDir, contactSheetFileName)
	tileArgs := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-framerate", "1",
		"-i", filepath.Join(seqDir, "%02d.png"),
		"-vf", fmt.Sprintf("tile=%dx%d:padding=4:margin=4,format=yuvj444p", contactSheetCols, rows),
		"-frames:v", "1",
		"-pix_fmt", "yuvj444p",
		"-q:v", "1",
		sheetPath,
	}
	if outBytes, err := exec.CommandContext(ctx, "ffmpeg", tileArgs...).CombinedOutput(); err != nil {
		return "", fmt.Errorf("拼接失败: %s", strings.TrimSpace(string(outBytes)))
	}
	// 图床单图上限约 10MB，超限时降一档质量重编码，避免上传被过滤。
	if info, err := os.Stat(sheetPath); err == nil && info.Size() > 9*1024*1024 {
		tmpSheet := sheetPath + ".tmp.jpg"
		reArgs := []string{"-hide_banner", "-loglevel", "error", "-y", "-i", sheetPath, "-q:v", "4", tmpSheet}
		if _, err := exec.CommandContext(ctx, "ffmpeg", reArgs...).CombinedOutput(); err == nil {
			_ = os.Rename(tmpSheet, sheetPath)
		} else {
			_ = os.Remove(tmpSheet)
		}
	}
	return sheetPath, nil
}

func probeMediaDuration(ctx context.Context, path string) (float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=nk=1:nw=1",
		path,
	).Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}
