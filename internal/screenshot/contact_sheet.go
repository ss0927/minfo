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
	"minfo/internal/taskprogress"
)

const (
	contactSheetCount    = 20
	contactSheetCols     = 4
	contactSheetThumbW   = 2560
	contactSheetFileName = "contact-sheet.jpg"
)

// appendContactSheet 在截图结果后追加合图文件；失败只记日志，不影响主流程。
func appendContactSheet(ctx context.Context, inputPath, outputDir, subtitleMode, hdrProcessor, sizeMode string, result *ScreenshotsResult, onLog LogHandler) {
	if onLog != nil {
		onLog("[合图] 开始生成 20 格缩略图合图（额外截取 20 帧）...")
	}
	sheet, frameCount, err := generateContactSheet(ctx, inputPath, outputDir, subtitleMode, hdrProcessor, sizeMode, onLog)
	if err != nil {
		msg := "[合图] 生成失败，已跳过: " + err.Error()
		if onLog != nil {
			onLog(msg)
		}
		result.Logs = mergeUploadLogs(result.Logs, msg)
		return
	}
	result.Files = append(result.Files, sheet)
	msg := fmt.Sprintf("[合图] 已生成 %d 格缩略图合图 contact-sheet.jpg", frameCount)
	if onLog != nil {
		onLog(msg)
	}
	result.Logs = mergeUploadLogs(result.Logs, msg)
}

// generateContactSheet 返回合图路径与实际截取帧数（可能少于 20）。
func generateContactSheet(ctx context.Context, inputPath, outputDir, subtitleMode, hdrProcessor, sizeMode string, onLog LogHandler) (string, int, error) {
	duration, err := probeMediaDuration(ctx, inputPath)
	if err != nil || duration <= 0 {
		return "", 0, fmt.Errorf("无法读取视频时长")
	}

	framesDir, err := os.MkdirTemp(outputDir, "contact-frames-*")
	if err != nil {
		return "", 0, err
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
	// 合图进度以统一 [进度] 合图 x/20 格式输出，供任务进度条计入合图阶段；
	// 引擎自身日志仍加 [合图] 前缀，避免与主截图进度混淆。
	if onLog != nil {
		onLog(taskprogress.FormatStep(taskprogress.StageContact, 0, contactSheetCount, "正在截取合图帧。"))
	}
	engineLog := onLog
	if onLog != nil {
		engineLog = func(line string) {
			onLog("[合图] " + line)
			if event, ok := taskprogress.ParseLogLine(line); ok && event.Kind == taskprogress.KindStep && event.Stage == taskprogress.StageCaptureDone {
				onLog(taskprogress.FormatStep(taskprogress.StageContact, event.Current, contactSheetCount, "正在截取合图帧。"))
			}
		}
	}
	engineResult, err := runEngineScreenshotsAtTimestamps(
		ctx, inputPath, framesDir, VariantPNG, subtitleMode, hdrProcessor, sizeMode, timestamps, false, true, engineLog,
	)
	if err != nil {
		return "", 0, fmt.Errorf("引擎截帧失败: %w", err)
	}
	frames := engineResult.Files
	sort.Strings(frames)
	if len(frames) == 0 {
		return "", 0, fmt.Errorf("引擎未生成任何帧")
	}
	if len(frames) < contactSheetCount && onLog != nil {
		onLog(fmt.Sprintf("[合图] 实际截取 %d 帧（少于 %d 帧），按 %d 格拼接", len(frames), contactSheetCount, len(frames)))
	}

	// 统一缩放并重命名为序号，供 tile 滤镜按序拼接。
	seqDir, err := os.MkdirTemp(outputDir, "contact-seq-*")
	if err != nil {
		return "", 0, err
	}
	defer os.RemoveAll(seqDir)
	for i, frame := range frames {
		out := filepath.Join(seqDir, fmt.Sprintf("%02d.png", i+1))
		args := []string{
			"-hide_banner", "-loglevel", "error", "-y",
			"-i", frame,
			"-vf", fmt.Sprintf("scale=min(%d\\,iw):-2:flags=lanczos", contactSheetThumbW),
			out,
		}
		if outBytes, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
			return "", 0, fmt.Errorf("第 %d 帧缩放失败: %s", i+1, strings.TrimSpace(string(outBytes)))
		}
	}

	if onLog != nil {
		onLog(fmt.Sprintf("[合图] %d 帧截取完成，正在拼接合图...", len(frames)))
		onLog(taskprogress.FormatStep(taskprogress.StageContact, contactSheetCount, contactSheetCount, "正在拼接合图。"))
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
		return "", 0, fmt.Errorf("拼接失败: %s", strings.TrimSpace(string(outBytes)))
	}
	// 图床单图上限约 10MB：超 9MB 时逐档降质量重编码（最多 3 档）直到 ≤9MB，
	// 每档都从原始合图编码、保留 yuvj444p，避免反复劣化。
	if err := shrinkContactSheet(ctx, sheetPath, onLog); err != nil && onLog != nil {
		onLog("[合图] 合图压缩失败，保留原图: " + err.Error())
	}
	return sheetPath, len(frames), nil
}

const contactSheetMaxBytes = 9 * 1024 * 1024

// shrinkContactSheet 把超过 9MB 的合图逐档降质量重编码到 ≤9MB（最多 3 档）。
func shrinkContactSheet(ctx context.Context, sheetPath string, onLog LogHandler) error {
	info, err := os.Stat(sheetPath)
	if err != nil || info.Size() <= contactSheetMaxBytes {
		return nil
	}
	origPath := sheetPath + ".orig.jpg"
	if err := os.Rename(sheetPath, origPath); err != nil {
		return err
	}
	defer os.Remove(origPath)
	for _, quality := range []string{"4", "7", "10"} {
		tmpSheet := sheetPath + ".tmp.jpg"
		reArgs := []string{"-hide_banner", "-loglevel", "error", "-y", "-i", origPath,
			"-pix_fmt", "yuvj444p", "-q:v", quality, tmpSheet}
		if outBytes, err := exec.CommandContext(ctx, "ffmpeg", reArgs...).CombinedOutput(); err != nil {
			_ = os.Remove(tmpSheet)
			_ = os.Rename(origPath, sheetPath)
			return fmt.Errorf("q=%s 重编码失败: %s", quality, strings.TrimSpace(string(outBytes)))
		}
		if err := os.Rename(tmpSheet, sheetPath); err != nil {
			_ = os.Remove(tmpSheet)
			_ = os.Rename(origPath, sheetPath)
			return err
		}
		if info, err := os.Stat(sheetPath); err == nil {
			if onLog != nil {
				onLog(fmt.Sprintf("[合图] 合图超 9MB，q=%s 重编码后 %.1fMB", quality, float64(info.Size())/1024/1024))
			}
			if info.Size() <= contactSheetMaxBytes {
				return nil
			}
		}
	}
	return nil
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
