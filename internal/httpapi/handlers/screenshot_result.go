// Package handlers 提供下载截图结果保留与预览下载接口（Fork 新增，独立模块）。
// zip 模式任务完成后截图文件保留 1 小时，前端可预览、单张下载或整包下载；
// 刷新页面后凭 job_id 恢复。移除本功能时删除本文件及 snapshot 中的结果字段即可。

package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"minfo/internal/httpapi/transport"
	screenshotdelivery "minfo/internal/screenshot/delivery"
)

const screenshotResultTTL = time.Hour

// retainScreenshotResult 把任务产出的截图文件复制到保留目录，挂到任务上供预览下载。
// 同名文件加序号后缀避免互相覆盖；失败至少记一行日志，不静默吞掉。
func (j *screenshotJob) retainScreenshotResult(files []string) {
	if len(files) == 0 {
		return
	}
	dir, err := os.MkdirTemp("", "minfo-result-*")
	if err != nil {
		j.logResultf("[结果保留] 创建保留目录失败: %v", err)
		return
	}
	names := make([]string, 0, len(files))
	used := make(map[string]bool, len(files))
	for _, file := range files {
		name := uniqueResultName(filepath.Base(file), used)
		if err := copyResultFile(file, filepath.Join(dir, name)); err != nil {
			j.logResultf("[结果保留] 复制 %s 失败: %v", filepath.Base(file), err)
			continue
		}
		used[name] = true
		names = append(names, name)
	}
	if len(names) == 0 {
		j.logResultf("[结果保留] %d 个文件全部复制失败，结果未保留", len(files))
		_ = os.RemoveAll(dir)
		return
	}
	j.mu.Lock()
	j.resultDir = dir
	j.resultFiles = names
	j.resultExpiresAt = time.Now().Add(screenshotResultTTL)
	j.mu.Unlock()
}

// uniqueResultName 在重名时给文件名加 -1、-2 序号后缀（扩展名前），保证 names 与实际文件一致。
func uniqueResultName(name string, used map[string]bool) string {
	if !used[name] {
		return name
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s-%d%s", stem, i, ext)
		if !used[candidate] {
			return candidate
		}
	}
}

// logResultf 把保留结果相关错误写进任务日志（无 logger 时退回进程日志）。
func (j *screenshotJob) logResultf(format string, args ...any) {
	if j.logger != nil {
		j.logger.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

func copyResultFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// resultSnapshotFields 返回任务快照中的结果文件列表字段；
// 仅 succeeded 任务暴露结果，canceled/failed/canceling/running 一律不返回；过期或无结果时为空。
func (j *screenshotJob) resultSnapshotFields() ([]transport.ResultFileItem, int64) {
	j.mu.RLock()
	defer j.mu.RUnlock()
	if j.status != screenshotJobStatusSucceeded || j.resultDir == "" || len(j.resultFiles) == 0 || time.Now().After(j.resultExpiresAt) {
		return nil, 0
	}
	items := make([]transport.ResultFileItem, 0, len(j.resultFiles))
	for i, name := range j.resultFiles {
		var size int64
		if info, err := os.Stat(filepath.Join(j.resultDir, name)); err == nil {
			size = info.Size()
		}
		items = append(items, transport.ResultFileItem{
			Filename:    name,
			Size:        size,
			PreviewURL:  fmt.Sprintf("/api/screenshot-jobs/%s/result/%d", j.id, i),
			DownloadURL: fmt.Sprintf("/api/screenshot-jobs/%s/result/%d?download=1", j.id, i),
		})
	}
	return items, j.resultExpiresAt.Unix()
}

// clearScreenshotResult 删除保留的结果文件（前端清除按钮 / 任务过期时调用）。
func (j *screenshotJob) clearScreenshotResult() {
	j.mu.Lock()
	dir := j.resultDir
	j.resultDir = ""
	j.resultFiles = nil
	j.resultExpiresAt = time.Time{}
	j.mu.Unlock()
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

// handleScreenshotResult 处理 /api/screenshot-jobs/{id}/result[/{index}|.zip] 请求。
func handleScreenshotResult(w http.ResponseWriter, r *http.Request, job *screenshotJob, rest string) {
	switch {
	case rest == "result" && r.Method == http.MethodGet:
		items, expiresAt := job.resultSnapshotFields()
		if items == nil {
			writeScreenshotJobError(w, http.StatusNotFound, "result expired or not found")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "job_id": job.id, "result_files": items, "result_expires_at": expiresAt,
			"result_zip_url": fmt.Sprintf("/api/screenshot-jobs/%s/result.zip", job.id),
		})
	case rest == "result" && r.Method == http.MethodDelete:
		job.clearScreenshotResult()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	case rest == "result.zip" && r.Method == http.MethodGet:
		serveScreenshotResultZip(w, r, job)
	case strings.HasPrefix(rest, "result/") && r.Method == http.MethodGet:
		serveScreenshotResultFile(w, r, job, strings.TrimPrefix(rest, "result/"))
	default:
		writeScreenshotJobError(w, http.StatusNotFound, "result not found")
	}
}

func serveScreenshotResultFile(w http.ResponseWriter, r *http.Request, job *screenshotJob, indexText string) {
	index, err := strconv.Atoi(indexText)
	if err != nil {
		writeScreenshotJobError(w, http.StatusNotFound, "result file not found")
		return
	}
	job.mu.RLock()
	status, dir, files, expiresAt := job.status, job.resultDir, job.resultFiles, job.resultExpiresAt
	job.mu.RUnlock()
	if status != screenshotJobStatusSucceeded || dir == "" || index < 0 || index >= len(files) || time.Now().After(expiresAt) {
		writeScreenshotJobError(w, http.StatusNotFound, "result expired or not found")
		return
	}
	name := files[index]
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", urlPathEscape(name)))
	}
	http.ServeFile(w, r, filepath.Join(dir, name))
}

func serveScreenshotResultZip(w http.ResponseWriter, r *http.Request, job *screenshotJob) {
	job.mu.RLock()
	status, dir, files, expiresAt := job.status, job.resultDir, append([]string(nil), job.resultFiles...), job.resultExpiresAt
	job.mu.RUnlock()
	if status != screenshotJobStatusSucceeded || dir == "" || len(files) == 0 || time.Now().After(expiresAt) {
		writeScreenshotJobError(w, http.StatusNotFound, "result expired or not found")
		return
	}
	paths := make([]string, 0, len(files))
	for _, name := range files {
		paths = append(paths, filepath.Join(dir, name))
	}
	zipBytes, err := screenshotdelivery.ZipFiles(paths)
	if err != nil {
		writeScreenshotJobError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\"screenshots.zip\"")
	_, _ = w.Write(zipBytes)
}

var resultCleanupOnce sync.Once

// StartScreenshotResultCleanup 在服务启动时调用：先清掉上次进程遗留在
// 临时目录里的 minfo-result-* 保留目录（启动时无任务在跑，不会误删），
// 再启动后台 goroutine 每 10 分钟清理过期保留目录，不依赖接口访问触发。
func StartScreenshotResultCleanup() {
	resultCleanupOnce.Do(func() {
		removeStaleResultDirs(nil, 0)
		go func() {
			ticker := time.NewTicker(10 * time.Minute)
			defer ticker.Stop()
			for range ticker.C {
				cleanupExpiredResults(time.Now())
			}
		}()
	})
}

// cleanupExpiredResults 清除已过期任务的保留结果，并扫掉无任务引用的陈旧保留目录。
func cleanupExpiredResults(now time.Time) {
	screenshotJobs.mu.Lock()
	jobs := make([]*screenshotJob, 0, len(screenshotJobs.items))
	for _, job := range screenshotJobs.items {
		jobs = append(jobs, job)
	}
	screenshotJobs.mu.Unlock()

	active := make(map[string]bool, len(jobs))
	for _, job := range jobs {
		job.mu.RLock()
		dir, expiresAt := job.resultDir, job.resultExpiresAt
		job.mu.RUnlock()
		if dir == "" {
			continue
		}
		if !expiresAt.IsZero() && now.After(expiresAt) {
			job.clearScreenshotResult()
			continue
		}
		active[dir] = true
	}
	// 无任务引用且超过保留时长的目录（任务记录已被 prune 等情况）一并清掉；
	// 年龄门槛避免误删正在 retain、尚未挂到任务上的新目录。
	removeStaleResultDirs(active, screenshotResultTTL)
}

// removeStaleResultDirs 删除临时目录下 minfo-result-* 目录；
// keep 中的目录保留，minAge>0 时只删修改时间早于 minAge 前的目录。
func removeStaleResultDirs(keep map[string]bool, minAge time.Duration) {
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		log.Printf("[结果保留] 扫描临时目录失败: %v", err)
		return
	}
	cutoff := time.Now().Add(-minAge)
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "minfo-result-") {
			continue
		}
		dir := filepath.Join(os.TempDir(), entry.Name())
		if keep[dir] {
			continue
		}
		if minAge > 0 {
			info, err := entry.Info()
			if err != nil || info.ModTime().After(cutoff) {
				continue
			}
		}
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("[结果保留] 清理遗留目录 %s 失败: %v", dir, err)
		}
	}
}
