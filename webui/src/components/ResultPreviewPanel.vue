<template>
    <section class="output-panel image-links-panel">
        <div class="output-header">
            <h2>截图</h2>
            <div class="output-actions">
                <a v-if="zipUrl" class="ghost output-toolbar-btn result-download-all" :href="zipUrl">下载全部 ZIP</a>
                <button class="ghost output-toolbar-btn output-toolbar-btn-danger" type="button" @click="$emit('clear')">清空</button>
            </div>
        </div>
        <div class="output-body">
            <p v-if="finishedLabel" class="result-finished-label">上次截图 · {{ finishedLabel }}（保留 1 小时）</p>
            <p v-if="expired" class="result-expired">上次截图结果已过期，请重新截取。</p>
            <div v-else-if="items.length > 0" class="output-links">
                <div class="output-link-list">
                    <article v-for="item in items" :key="item.previewUrl" class="output-link-item">
                        <a class="output-link-preview" :href="item.previewUrl" target="_blank" rel="noreferrer noopener">
                            <img :src="item.previewUrl" :alt="item.filename" loading="lazy" />
                        </a>
                        <div class="output-link-details">
                            <p class="output-link-filename" :title="item.filename">{{ item.filename }}</p>
                            <p v-if="formatFileSize(item.size)" class="result-file-size">{{ formatFileSize(item.size) }}</p>
                        </div>
                        <div class="output-link-actions">
                            <a class="ghost output-toolbar-btn result-download-btn" :href="item.downloadUrl">下载</a>
                        </div>
                    </article>
                </div>
            </div>
        </div>
    </section>
</template>

<script setup>
import { formatFileSize } from "../utils/path-browser";
defineProps({
    items: { type: Array, default: () => [] },
    zipUrl: { type: String, default: "" },
    finishedLabel: { type: String, default: "" },
    expired: { type: Boolean, default: false },
});

defineEmits(["clear"]);
</script>

<style scoped>
.output-panel {
    position: relative;
    z-index: 0;
    padding: 24px;
    border: 1px solid rgba(33, 50, 60, 0.07);
    border-radius: 20px;
    background: var(--panel);
    box-shadow: var(--shadow);
    animation: output-panel-rise 0.6s ease 0.08s both;
}
.output-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 12px;
    gap: 16px;
}
.output-actions {
    display: flex;
    gap: 8px;
    align-items: center;
}
.output-header h2 {
    margin: 0;
    font-family: var(--font-display);
}
.output-body {
    display: grid;
    gap: 16px;
}
.output-toolbar-btn {
    border-radius: 8px;
    padding: 10px 14px;
    background: rgba(255, 255, 255, 0.78);
    border-color: rgba(47, 111, 109, 0.24);
    color: var(--accent);
}
.output-toolbar-btn:hover {
    background: rgba(47, 111, 109, 0.08);
    border-color: rgba(47, 111, 109, 0.36);
    color: #245f5d;
    box-shadow: 0 8px 18px rgba(47, 111, 109, 0.08);
}
.output-toolbar-btn.output-toolbar-btn-danger:hover:not(:disabled),
.output-toolbar-btn.output-toolbar-btn-danger:focus-visible:not(:disabled) {
    background: #fef2f2;
    border-color: #f87171;
    color: #dc2626;
    box-shadow: none;
    transform: none;
}
.output-links {
    display: grid;
    gap: 12px;
}
.output-link-list {
    display: grid;
    gap: 12px;
}
.output-link-item {
    display: grid;
    grid-template-columns: minmax(220px, 280px) minmax(0, 1fr) auto;
    gap: 16px;
    align-items: start;
    padding: 14px 16px;
    border-radius: 16px;
    border: 1px solid rgba(33, 50, 60, 0.12);
    background: linear-gradient(180deg, rgba(255, 255, 255, 0.96), rgba(250, 251, 251, 0.92));
    box-shadow: 0 10px 28px rgba(14, 22, 30, 0.05);
}
.output-link-preview {
    display: block;
    position: relative;
    overflow: hidden;
    border-radius: 14px;
    background: rgba(24, 30, 34, 0.96);
    aspect-ratio: 16 / 9;
    max-width: 100%;
}
.output-link-preview img {
    display: block;
    width: 100%;
    height: 100%;
    max-width: 100%;
    object-fit: contain;
    background: rgba(255, 255, 255, 0.06);
}
.output-link-details {
    min-width: 0;
    padding-top: 2px;
}
.output-link-filename {
    margin: 0 0 8px;
    font-size: 0.94rem;
    font-weight: 600;
    color: var(--ink);
    word-break: break-all;
}
.output-link-actions {
    display: flex;
    flex-wrap: wrap;
    flex-direction: row;
    align-items: center;
    justify-self: end;
    gap: 10px;
}
@media (max-width: 900px) {
    .output-header {
        align-items: flex-start;
        flex-direction: column;
    }
    .output-actions {
        width: 100%;
        justify-content: flex-start;
        flex-wrap: wrap;
    }
    .output-toolbar-btn {
        flex: 0 1 auto;
    }
    .output-link-item {
        grid-template-columns: minmax(0, 1fr);
    }
    .output-link-actions {
        justify-self: flex-start;
        flex-wrap: wrap;
        align-items: center;
    }
}
.result-finished-label { margin: 0; color: var(--muted); font-size: 0.85rem; }
.result-expired { margin: 0; color: var(--muted); }
.result-download-btn, .result-download-all { text-align: center; text-decoration: none; }
@keyframes output-panel-rise { from { opacity: 0; transform: translateY(16px); } to { opacity: 1; transform: translateY(0); } }

.result-file-size {
    margin: 2px 0 0;
    font-size: 0.8rem;
    color: var(--muted);
}
</style>
