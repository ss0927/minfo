// Package handlers 提供全局后台任务并发上限（Fork 新增）。
// 截图 / MediaInfo / BDInfo / 种子任务共用同一信号量，同时运行上限 2 个，
// 超出的任务停留在 pending 状态排队等待（前端显示「等待开始」），
// 排队期间被取消时 acquireJobSlot 立即返回 false，不占名额。

package handlers

import "context"

const maxConcurrentJobs = 2

var jobSlots = make(chan struct{}, maxConcurrentJobs)

// acquireJobSlot 阻塞等待一个运行名额；等待期间任务被取消则返回 false。
func acquireJobSlot(ctx context.Context) bool {
	select {
	case jobSlots <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

// releaseJobSlot 归还一个运行名额，唤醒排队中的下一个任务。
func releaseJobSlot() {
	<-jobSlots
}
