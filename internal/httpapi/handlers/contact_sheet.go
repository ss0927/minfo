// Package handlers 提供 20 格缩略图合图（contact sheet）生成接口。
// 本地修改：在官方 minfo 基础上新增，逻辑参考用户 ptgen 脚本
// （5%–95% 均匀取 20 帧，拼成一张格子图）。

package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"minfo/internal/config"
	"minfo/internal/httpapi/transport"
)

// ContactSheetHandler 处理 POST /api/contact-sheet：
// 表单参数 path（必填）、count（默认 20，1-40）、cols（默认 4）、thumb_width（默认 2560）。
// 返回 image/jpeg 合图。
func ContactSheetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		transport.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	inputPath, cleanup, err := transport.InputPath(r)
	if err != nil {
		transport.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer cleanup()

	count := clampFormInt(r.FormValue("count"), 20, 1, 40)
	cols := clampFormInt(r.FormValue("cols"), 4, 1, 10)
	thumbWidth := clampFormInt(r.FormValue("thumb_width"), 2560, 160, 3840)
	rows := (count + cols - 1) / cols

	ctx, cancel := context.WithTimeout(r.Context(), config.RequestTimeout)
	defer cancel()

	duration, err := probeDuration(ctx, inputPath)
	if err != nil || duration <= 0 {
		transport.WriteError(w, http.StatusBadRequest, "无法读取视频时长，请确认路径是视频文件")
		return
	}

	tmpDir, err := os.MkdirTemp("", "minfo-contact-*")
	if err != nil {
		transport.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer os.RemoveAll(tmpDir)

	start := duration * 0.05
	end := duration * 0.95
	for i := 0; i < count; i++ {
		var pos float64
		if count == 1 {
			pos = duration / 2
		} else {
			pos = start + (end-start)*float64(i)/float64(count-1)
		}
		out := filepath.Join(tmpDir, fmt.Sprintf("%02d.png", i+1))
		args := []string{
			"-hide_banner", "-loglevel", "error", "-y",
			"-ss", strconv.FormatFloat(pos, 'f', 3, 64),
			"-i", inputPath,
			"-frames:v", "1",
			"-vf", fmt.Sprintf("setsar=1,scale=min(%d\\,iw):-2:flags=lanczos", thumbWidth),
			out,
		}
		if outBytes, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
			transport.WriteError(w, http.StatusInternalServerError,
				fmt.Sprintf("第 %d 帧截取失败: %s", i+1, strings.TrimSpace(string(outBytes))))
			return
		}
	}

	sheetPath := filepath.Join(tmpDir, "contact-sheet.jpg")
	tileArgs := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-framerate", "1",
		"-i", filepath.Join(tmpDir, "%02d.png"),
		"-vf", fmt.Sprintf("tile=%dx%d:padding=4:margin=4,format=yuvj444p", cols, rows),
		"-frames:v", "1",
		"-pix_fmt", "yuvj444p",
		"-q:v", "1",
		sheetPath,
	}
	if outBytes, err := exec.CommandContext(ctx, "ffmpeg", tileArgs...).CombinedOutput(); err != nil {
		transport.WriteError(w, http.StatusInternalServerError,
			"合图拼接失败: "+strings.TrimSpace(string(outBytes)))
		return
	}
	// 超 9MB 时逐档降质量重编码（最多 3 档）直到 ≤9MB，保留 yuvj444p。
	shrinkStandaloneContactSheet(ctx, sheetPath)

	base := filepath.Base(inputPath)
	name := strings.TrimSuffix(base, filepath.Ext(base)) + "-contact-sheet.jpg"
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf("attachment; filename*=UTF-8''%s", urlPathEscape(name)))
	http.ServeFile(w, r, sheetPath)
}

// shrinkStandaloneContactSheet 把超过 9MB 的单独合图逐档降质量重编码；失败保留当前文件。
func shrinkStandaloneContactSheet(ctx context.Context, sheetPath string) {
	info, err := os.Stat(sheetPath)
	if err != nil || info.Size() <= 9*1024*1024 {
		return
	}
	origPath := sheetPath + ".orig.jpg"
	if err := os.Rename(sheetPath, origPath); err != nil {
		return
	}
	defer os.Remove(origPath)
	for _, quality := range []string{"4", "7", "10"} {
		tmpSheet := sheetPath + ".tmp.jpg"
		reArgs := []string{"-hide_banner", "-loglevel", "error", "-y", "-i", origPath,
			"-pix_fmt", "yuvj444p", "-q:v", quality, tmpSheet}
		if _, err := exec.CommandContext(ctx, "ffmpeg", reArgs...).CombinedOutput(); err != nil {
			_ = os.Remove(tmpSheet)
			_ = os.Rename(origPath, sheetPath)
			return
		}
		if err := os.Rename(tmpSheet, sheetPath); err != nil {
			_ = os.Remove(tmpSheet)
			_ = os.Rename(origPath, sheetPath)
			return
		}
		if info, err := os.Stat(sheetPath); err == nil && info.Size() <= 9*1024*1024 {
			return
		}
	}
}

func probeDuration(ctx context.Context, path string) (float64, error) {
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

func clampFormInt(value string, def, min, max int) int {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func urlPathEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
