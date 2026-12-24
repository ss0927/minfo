const STORAGE_KEY = "minfo:webui:state:v1";
const ACTIVE_TASK_STORAGE_KEY = "minfo:webui:active-task:v1";
const LAST_RESULT_STORAGE_KEY = "minfo:webui:last-zip-result:v1";
const LAST_TASK_RESULT_STORAGE_KEY = "minfo:webui:last-task-result:v1";
const DEFAULT_STATE = {
    path: "",
    browserDir: "",
    screenshotVariant: "png",
    screenshotSubtitleMode: "auto",
    screenshotHDRProcessor: "libplacebo",
    screenshotSizeMode: "auto",
    screenshotCount: 4,
    contactSheet: true,
    pixhostDomain: "pixhost.to",
    uploadProxyURL: "",
    configExpanded: false,
    bdinfoMode: "code",
    torrentOptions: {
        format: "v1",
        pieceLength: 4 << 20,
        private: true,
        trackerURL: "",
        webSeedURL: "",
        comment: "",
        source: "",
    },
};

export function loadAppState() {
    if (!isStorageAvailable()) {
        return { ...DEFAULT_STATE };
    }

    try {
        const raw = window.localStorage.getItem(STORAGE_KEY);
        if (!raw) {
            return { ...DEFAULT_STATE };
        }
        return normalizeState(JSON.parse(raw));
    } catch {
        return { ...DEFAULT_STATE };
    }
}

export function saveAppState(state) {
    if (!isStorageAvailable()) {
        return;
    }

    try {
        const normalizedState = normalizeState(state);
        window.localStorage.setItem(STORAGE_KEY, JSON.stringify(normalizedState));
    } catch {}
}

export function loadActiveTask() {
    if (!isStorageAvailable()) {
        return null;
    }

    try {
        const raw = window.localStorage.getItem(ACTIVE_TASK_STORAGE_KEY);
        if (!raw) {
            return null;
        }
        return normalizeActiveTask(JSON.parse(raw));
    } catch {
        return null;
    }
}

export function saveActiveTask(task) {
    if (!isStorageAvailable()) {
        return;
    }

    try {
        const normalizedTask = normalizeActiveTask(task);
        if (!normalizedTask) {
            window.localStorage.removeItem(ACTIVE_TASK_STORAGE_KEY);
            return;
        }
        window.localStorage.setItem(ACTIVE_TASK_STORAGE_KEY, JSON.stringify(normalizedTask));
    } catch {}
}

export function loadLastZipResult() {
    if (!isStorageAvailable()) {
        return null;
    }
    try {
        const raw = window.localStorage.getItem(LAST_RESULT_STORAGE_KEY);
        if (!raw) {
            return null;
        }
        const parsed = JSON.parse(raw);
        if (!parsed || typeof parsed.jobId !== "string" || parsed.jobId.trim() === "") {
            return null;
        }
        return { jobId: parsed.jobId, finishedAt: Number(parsed.finishedAt) || 0, sourcePath: typeof parsed.sourcePath === "string" ? parsed.sourcePath : "" };
    } catch {
        return null;
    }
}

export function saveLastZipResult(jobId, finishedAt, sourcePath = "") {
    if (!isStorageAvailable()) {
        return;
    }
    try {
        window.localStorage.setItem(LAST_RESULT_STORAGE_KEY, JSON.stringify({ jobId, finishedAt, sourcePath }));
    } catch {}
}

export function clearLastZipResult() {
    if (!isStorageAvailable()) {
        return;
    }
    try {
        window.localStorage.removeItem(LAST_RESULT_STORAGE_KEY);
    } catch {}
}

export function clearActiveTask() {
    if (!isStorageAvailable()) {
        return;
    }
    try {
        window.localStorage.removeItem(ACTIVE_TASK_STORAGE_KEY);
    } catch {}
}

function normalizeState(value) {
    const source = value && typeof value === "object" ? value : {};

    return {
        path: typeof source.path === "string" ? source.path : DEFAULT_STATE.path,
        browserDir: typeof source.browserDir === "string" ? source.browserDir : DEFAULT_STATE.browserDir,
        screenshotVariant: normalizeVariant(source.screenshotVariant),
        screenshotSubtitleMode: normalizeSubtitleMode(source.screenshotSubtitleMode),
        screenshotHDRProcessor: normalizeHDRProcessor(source.screenshotHDRProcessor),
        screenshotSizeMode: normalizeSizeMode(source.screenshotSizeMode),
        screenshotCount: normalizeScreenshotCount(source.screenshotCount),
        contactSheet: source.contactSheet !== false,
        pixhostDomain: normalizePixhostDomain(source.pixhostDomain),
        uploadProxyURL: normalizeUploadProxyURL(source.uploadProxyURL),
        configExpanded: source.configExpanded === true,
        bdinfoMode: normalizeBDInfoMode(source.bdinfoMode),
        torrentOptions: normalizeTorrentOptions(source.torrentOptions),
    };
}

function normalizeActiveTask(value) {
    const source = value && typeof value === "object" ? value : null;
    if (!source) {
        return null;
    }

    const jobType = normalizeTaskJobType(source.jobType);
    const action = normalizeTaskAction(source.action);
    const panel = normalizeTaskPanel(source.panel);
    const jobId = typeof source.jobId === "string" ? source.jobId.trim() : "";
    const logLabel = typeof source.logLabel === "string" ? source.logLabel.trim() : "";

    if (jobType === "" || action === "" || panel === "" || jobId === "" || logLabel === "") {
        return null;
    }

    return {
        jobType,
        action,
        panel,
        jobId,
        logLabel,
        sourcePath: typeof source.sourcePath === "string" ? source.sourcePath : "",
        createdAt: Number(source.createdAt) || 0,
        linkItems: Array.isArray(source.linkItems) ? source.linkItems.slice(0, 100) : [],
    };
}

function normalizeVariant(value) {
    return ["png", "jpg"].includes(value) ? value : DEFAULT_STATE.screenshotVariant;
}

function normalizeTaskJobType(value) {
    return value === "info" || value === "screenshot" || value === "torrent" ? value : "";
}

function normalizeTaskAction(value) {
    switch (value) {
        case "mediainfo":
        case "bdinfo":
        case "download-shots":
        case "output-links":
        case "append-links":
        case "rerender-jpg":
        case "make-torrent":
            return value;
        default:
            return "";
    }
}

function normalizeTaskPanel(value) {
    return value === "output" || value === "links" ? value : "";
}

function normalizeSubtitleMode(value) {
    return value === "off" ? "off" : DEFAULT_STATE.screenshotSubtitleMode;
}

function normalizeHDRProcessor(value) {
    return ["zscale", "off"].includes(value) ? value : DEFAULT_STATE.screenshotHDRProcessor;
}

function normalizeSizeMode(value) {
    return value === "original" ? "original" : DEFAULT_STATE.screenshotSizeMode;
}

function normalizeBDInfoMode(value) {
    return value === "full" ? "full" : DEFAULT_STATE.bdinfoMode;
}

function normalizeScreenshotCount(value) {
    const parsed = Number.parseInt(`${value ?? ""}`.trim(), 10);
    if (!Number.isFinite(parsed)) {
        return DEFAULT_STATE.screenshotCount;
    }
    return Math.min(10, Math.max(1, parsed));
}

function normalizeUploadProxyURL(value) {
    return typeof value === "string" ? value.trim() : DEFAULT_STATE.uploadProxyURL;
}

function normalizePixhostDomain(value) {
    return value === "pixhost.cc" ? "pixhost.cc" : DEFAULT_STATE.pixhostDomain;
}

function normalizeTorrentOptions(value) {
    const source = value && typeof value === "object" ? value : {};
    const defaults = DEFAULT_STATE.torrentOptions;
    return {
        format: source.format === "v1" ? "v1" : defaults.format,
        pieceLength: normalizeTorrentPieceLength(source.pieceLength),
        private: source.private !== false,
        trackerURL: typeof source.trackerURL === "string" ? source.trackerURL : defaults.trackerURL,
        webSeedURL: typeof source.webSeedURL === "string" ? source.webSeedURL : defaults.webSeedURL,
        comment: typeof source.comment === "string" ? source.comment : defaults.comment,
        source: typeof source.source === "string" ? source.source : defaults.source,
    };
}

function normalizeTorrentPieceLength(value) {
    const parsed = Number.parseInt(`${value ?? ""}`.trim(), 10);
    const allowed = [
        16 << 10,
        32 << 10,
        64 << 10,
        128 << 10,
        256 << 10,
        512 << 10,
        1 << 20,
        2 << 20,
        4 << 20,
        8 << 20,
        16 << 20,
        32 << 20,
        64 << 20,
    ];
    return allowed.includes(parsed) ? parsed : DEFAULT_STATE.torrentOptions.pieceLength;
}

function isStorageAvailable() {
    return typeof window !== "undefined" && typeof window.localStorage !== "undefined";
}

// 通用「上次结果」记录：按功能 kind 分别保存（mediainfo/bdinfo/links/torrent），
// 与下载截图的 last-zip-result 同模式（保留 1 小时，主动点击才显示）。
const LAST_TASK_KINDS = ["mediainfo", "bdinfo", "links", "torrent"];

export function loadLastTaskResults() {
    if (!isStorageAvailable()) return {};
    try {
        const parsed = JSON.parse(window.localStorage.getItem(LAST_TASK_RESULT_STORAGE_KEY) || "null");
        if (!parsed || typeof parsed !== "object") return {};
        // 旧版单条记录迁移
        const source = typeof parsed.jobId === "string" ? { [parsed.kind === "info" ? "mediainfo" : parsed.kind]: parsed } : parsed;
        const records = {};
        for (const kind of LAST_TASK_KINDS) {
            const item = source[kind];
            if (item && typeof item.jobId === "string" && item.jobId.trim() !== "") {
                records[kind] = {
                    kind,
                    jobId: item.jobId,
                    label: typeof item.label === "string" ? item.label : "",
                    finishedAt: Number(item.finishedAt) || 0,
                    sourcePath: typeof item.sourcePath === "string" ? item.sourcePath : "",
                };
            }
        }
        return records;
    } catch {
        return {};
    }
}

export function saveLastTaskResult(record) {
    if (!isStorageAvailable() || !LAST_TASK_KINDS.includes(record?.kind)) return;
    try {
        const records = loadLastTaskResults();
        records[record.kind] = record;
        window.localStorage.setItem(LAST_TASK_RESULT_STORAGE_KEY, JSON.stringify(records));
    } catch {}
}

export function clearLastTaskResult(kind) {
    if (!isStorageAvailable()) return;
    try {
        if (!kind) {
            window.localStorage.removeItem(LAST_TASK_RESULT_STORAGE_KEY);
            return;
        }
        const records = loadLastTaskResults();
        delete records[kind];
        window.localStorage.setItem(LAST_TASK_RESULT_STORAGE_KEY, JSON.stringify(records));
    } catch {}
}
