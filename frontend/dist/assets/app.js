document.addEventListener("alpine:init", () => {
  Alpine.data("hopSockApp", () => ({
    config: {
      active_id: "tunnel-1",
      tunnels: [
        {
          id: "tunnel-1",
          name: "默认隧道",
          listenAddr: "127.0.0.1",
          listenPort: 10808,
          protocol: "mixed",
          hops: [
            {
              id: "hop-1",
              host: "",
              port: 22,
              username: "root",
              authType: "password",
              password: "",
              keyPath: "",
              passphrase: "",
            },
          ],
        },
      ],
    },
    tunnelStatuses: {},
    runningCount: 0,
    configPath: "",
    version: "dev",
    repoURL: "https://github.com/GitHub-hai/HopSock",
    globalLogs: [],
    logsExpanded: false,
    tunnelMenuOpen: false,
    dragIndex: null,
    dragOverIndex: null,
    dragOverPos: null,
    isDraggingTunnel: false,
    copiedTip: false,
    pinging: false,
    showSecrets: {},
    saveTimer: null,
    suppressAutoSave: false,
    updateModalOpen: false,
    updateChecking: false,
    updateApplying: false,
    updateProgress: 0,
    updateStageText: "",
    updateError: "",
    updateInfo: {
      has_update: false,
      current_version: "",
      latest_version: "",
      release_notes: "",
      html_url: "",
      download_url: "",
    },
    statusNotice: "",
    statusNoticeTimer: null,

    async init() {
      await this.loadInitialData();
      this.bindTrayMinimizeListeners();

      if (window.runtime && window.runtime.EventsOn) {
        window.runtime.EventsOn("tunnel:status", (snap) => {
          if (snap && snap.id) {
            this.applyTunnelStatus(snap);
          }
        });
        window.runtime.EventsOn("global:status", (gs) => {
          if (gs) {
            this.applyGlobalStatus(gs);
          }
        });
        window.runtime.EventsOn("tunnel:log", (entry) => {
          if (!entry || !entry.tunnelId) return;
          const prev = this.tunnelStatuses[entry.tunnelId] || this.defaultTunnelStatus(entry.tunnelId);
          const nextLogs = [...(prev.logs || []), entry].slice(-100);
          this.tunnelStatuses = {
            ...this.tunnelStatuses,
            [entry.tunnelId]: { ...prev, logs: nextLogs },
          };
          if (entry.tunnelId === this.config.active_id) {
            this.$nextTick(() => this.scrollLogsToBottom());
          }
        });
        window.runtime.EventsOn("update:progress", (p) => {
          if (!p) return;
          if (typeof p.percent === "number") {
            this.updateProgress = p.percent;
          }
          if (p.message) {
            this.updateStageText = p.message;
          }
        });
      }

      setTimeout(() => {
        this.checkForUpdates(false);
      }, 1500);
    },

    async loadInitialData() {
      if (!window.go || !window.go.main || !window.go.main.App) {
        return;
      }
      try {
        const [cfg, gs, ver, repo] = await Promise.all([
          window.go.main.App.GetConfig(),
          window.go.main.App.GetAllStatus(),
          window.go.main.App.GetVersion ? window.go.main.App.GetVersion() : Promise.resolve("dev"),
          window.go.main.App.GetRepoURL ? window.go.main.App.GetRepoURL() : Promise.resolve("https://github.com/GitHub-hai/HopSock"),
        ]);
        if (ver) {
          this.version = ver;
        }
        if (repo) {
          this.repoURL = repo;
        }
        if (cfg) {
          this.suppressAutoSave = true;
          this.config = this.normalizeClientConfig(cfg);
          this.$nextTick(() => {
            this.suppressAutoSave = false;
            this.scrollActiveTabIntoView(this.config.active_id);
          });
        }
        if (gs) {
          this.applyGlobalStatus(gs);
        }
      } catch (err) {
        console.error("加载初始配置失败:", err);
      }
    },

    normalizeClientConfig(cfg) {
      const rawTunnels = Array.isArray(cfg.tunnels) && cfg.tunnels.length > 0
        ? cfg.tunnels
        : [this.createEmptyTunnel(1, 10808, "默认隧道")];

      const tunnels = rawTunnels.map((t, idx) => {
        const tid = t.id || `tunnel-${idx + 1}`;
        const hops = Array.isArray(t.hops) && t.hops.length > 0
          ? t.hops.map((h, hIdx) => ({
              id: h.id || `hop-${tid}-${hIdx + 1}`,
              host: h.host || "",
              port: Number(h.port) || 22,
              username: h.username || "root",
              authType: h.authType === "key" ? "key" : "password",
              password: h.password || "",
              keyPath: h.keyPath || "",
              passphrase: h.passphrase || "",
            }))
          : [this.createEmptyHop(1)];

        return {
          id: tid,
          name: typeof t.name === "string" ? t.name : "",
          listenAddr: t.listenAddr === "0.0.0.0" ? "0.0.0.0" : "127.0.0.1",
          listenPort: Number(t.listenPort) || 10808,
          protocol: t.protocol || "mixed",
          hops,
        };
      });

      const activeExists = tunnels.some((t) => t.id === cfg.active_id);
      return {
        active_id: activeExists ? cfg.active_id : tunnels[0].id,
        tunnels,
      };
    },

    createEmptyHop(num) {
      return {
        id: `hop-${Date.now()}-${num || Math.floor(Math.random() * 1000)}`,
        host: "",
        port: 22,
        username: "root",
        authType: "password",
        password: "",
        keyPath: "",
        passphrase: "",
      };
    },

    createEmptyTunnel(index, port, name) {
      return {
        id: `tunnel-${Date.now()}-${index}`,
        name: name || `隧道 ${index}`,
        listenAddr: "127.0.0.1",
        listenPort: port || 10808,
        protocol: "mixed",
        hops: [this.createEmptyHop(1)],
      };
    },

    nextAvailablePort() {
      const used = new Set(this.config.tunnels.map((t) => Number(t.listenPort) || 0));
      let port = 10808;
      while (used.has(port) && port < 65535) {
        port++;
      }
      return port;
    },

    defaultTunnelStatus(id) {
      return {
        id,
        name: "",
        state: "disconnected",
        hopCount: 0,
        listenAddr: "",
        listenPort: 0,
        protocol: "mixed",
        summary: "就绪，配置跳板后点击启动代理隧道",
        lastError: "",
        latencyMs: -1,
        logs: [],
      };
    },

    applyTunnelStatus(snap) {
      this.tunnelStatuses = {
        ...this.tunnelStatuses,
        [snap.id]: {
          ...this.defaultTunnelStatus(snap.id),
          ...snap,
          logs: Array.isArray(snap.logs) ? snap.logs : [],
        },
      };
      this.recomputeRunningCount();
    },

    applyGlobalStatus(gs) {
      if (gs.tunnels && typeof gs.tunnels === "object") {
        this.tunnelStatuses = gs.tunnels;
      }
      if (typeof gs.runningCount === "number") {
        this.runningCount = gs.runningCount;
      } else {
        this.recomputeRunningCount();
      }
      if (gs.configPath) {
        this.configPath = gs.configPath;
      }
      if (Array.isArray(gs.globalLogs)) {
        this.globalLogs = gs.globalLogs;
      }
    },

    recomputeRunningCount() {
      let count = 0;
      for (const t of this.config.tunnels) {
        if (this.getTunnelState(t.id) === "connected") {
          count++;
        }
      }
      this.runningCount = count;
    },

    get activeTunnel() {
      const found = this.config.tunnels.find((t) => t.id === this.config.active_id);
      return found || this.config.tunnels[0];
    },

    get activeStatus() {
      const t = this.activeTunnel;
      if (!t) return this.defaultTunnelStatus("");
      return this.tunnelStatuses[t.id] || this.defaultTunnelStatus(t.id);
    },

    getTunnelState(id) {
      const st = this.tunnelStatuses[id];
      return st ? st.state || "disconnected" : "disconnected";
    },

    isTunnelBusy(id) {
      const s = this.getTunnelState(id);
      return s === "connecting" || s === "connected";
    },

    get isLocked() {
      return this.isTunnelBusy(this.activeTunnel.id);
    },

    get isConnected() {
      return this.activeStatus.state === "connected";
    },

    get isConnecting() {
      return this.activeStatus.state === "connecting";
    },

    get isError() {
      return this.activeStatus.state === "error";
    },

    get isLanExposed() {
      return this.activeTunnel.listenAddr === "0.0.0.0";
    },

    get hasAnyBusy() {
      return this.config.tunnels.some((t) => this.isTunnelBusy(t.id));
    },

    get hasAllBusy() {
      return this.config.tunnels.length > 0 && this.config.tunnels.every((t) => this.isTunnelBusy(t.id));
    },

    get latencyText() {
      const ms = this.activeStatus.latencyMs;
      if (typeof ms === "number" && ms >= 0) {
        return `${ms} ms`;
      }
      return "-- ms";
    },

    get latencyBadgeClass() {
      const ms = this.activeStatus.latencyMs;
      if (typeof ms !== "number" || ms < 0) {
        return "text-slate-400";
      }
      if (ms < 100) {
        return "text-emerald-400";
      }
      if (ms <= 300) {
        return "text-amber-400";
      }
      return "text-rose-400";
    },

    get statusBarText() {
      if (this.statusNotice) return this.statusNotice;
      const st = this.activeStatus;
      if (st.lastError) return st.lastError;
      if (st.summary) return st.summary;
      if (st.logs && st.logs.length > 0) return st.logs[st.logs.length - 1].message;
      if (this.globalLogs.length > 0) return this.globalLogs[this.globalLogs.length - 1].message;
      return "就绪";
    },

    showStatusNotice(msg, duration = 3500) {
      if (this.statusNoticeTimer) {
        clearTimeout(this.statusNoticeTimer);
      }
      this.statusNotice = msg;
      this.statusNoticeTimer = setTimeout(() => {
        this.statusNotice = "";
        this.statusNoticeTimer = null;
      }, duration);
    },

    tunnelTabLabel(t) {
      const port = t.listenPort || 10808;
      const remark = (t.name || "").trim() || "未命名";
      return `${port} · ${remark}`;
    },

    selectTunnel(id) {
      if (this.config.active_id === id) {
        this.scrollActiveTabIntoView(id);
        return;
      }
      this.config.active_id = id;
      this.copiedTip = false;
      this.scheduleSave();
      this.scrollActiveTabIntoView(id);
      if (this.logsExpanded) {
        this.$nextTick(() => this.scrollLogsToBottom());
      }
    },

    selectTunnelFromMenu(id) {
      if (this.isDraggingTunnel) return;
      this.tunnelMenuOpen = false;
      this.selectTunnel(id);
    },

    startTunnelDrag(event, idx) {
      if (event.button !== undefined && event.button !== 0) return;
      this.dragIndex = idx;
      this.dragOverIndex = idx;
      this.dragOverPos = null;
      this.isDraggingTunnel = true;

      const onMove = (e) => {
        const list = this.$refs.tunnelMenuList;
        if (!list) return;

        const listRect = list.getBoundingClientRect();
        if (e.clientY < listRect.top + 24) {
          list.scrollTop -= 8;
        } else if (e.clientY > listRect.bottom - 24) {
          list.scrollTop += 8;
        }

        const rows = list.querySelectorAll("[data-menu-idx]");
        let bestIdx = this.dragIndex;
        let bestPos = null;
        let minDist = Infinity;

        for (const row of rows) {
          const rIdx = parseInt(row.getAttribute("data-menu-idx"), 10);
          if (Number.isNaN(rIdx)) continue;
          const rect = row.getBoundingClientRect();
          const mid = rect.top + rect.height / 2;
          const dist = Math.abs(e.clientY - mid);
          if (e.clientY >= rect.top && e.clientY <= rect.bottom) {
            bestIdx = rIdx;
            bestPos = e.clientY < mid ? "before" : "after";
            minDist = 0;
            break;
          }
          if (dist < minDist) {
            minDist = dist;
            bestIdx = rIdx;
            bestPos = e.clientY < mid ? "before" : "after";
          }
        }

        this.dragOverIndex = bestIdx;
        this.dragOverPos = bestPos;
      };

      const onUp = () => {
        window.removeEventListener("pointermove", onMove);
        window.removeEventListener("pointerup", onUp);
        window.removeEventListener("pointercancel", onUp);
        this.commitTunnelDrag();
        this.dragIndex = null;
        this.dragOverIndex = null;
        this.dragOverPos = null;
        setTimeout(() => {
          this.isDraggingTunnel = false;
        }, 0);
      };

      window.addEventListener("pointermove", onMove);
      window.addEventListener("pointerup", onUp);
      window.addEventListener("pointercancel", onUp);
    },

    isDropTarget(idx, pos) {
      if (this.dragIndex === null || this.dragOverIndex !== idx || this.dragOverPos !== pos) {
        return false;
      }
      if (idx === this.dragIndex) return false;
      if (pos === "before" && idx === this.dragIndex + 1) return false;
      if (pos === "after" && idx === this.dragIndex - 1) return false;
      return true;
    },

    commitTunnelDrag() {
      if (this.dragIndex === null || this.dragOverIndex === null || !this.dragOverPos) {
        return;
      }
      let insertAt = this.dragOverPos === "after" ? this.dragOverIndex + 1 : this.dragOverIndex;
      if (this.dragIndex < insertAt) {
        insertAt -= 1;
      }
      if (insertAt === this.dragIndex || insertAt < 0 || insertAt >= this.config.tunnels.length) {
        return;
      }

      const next = [...this.config.tunnels];
      const [moved] = next.splice(this.dragIndex, 1);
      next.splice(insertAt, 0, moved);
      this.config.tunnels = next;
      this.scheduleSave();
      this.scrollActiveTabIntoView(this.config.active_id);
    },

    scrollActiveTabIntoView(id) {
      const targetId = id || this.config.active_id;
      this.$nextTick(() => {
        const container = this.$refs.tabScroll;
        if (!container) return;
        const buttons = container.querySelectorAll("[data-tunnel-id]");
        for (const btn of buttons) {
          if (btn.getAttribute("data-tunnel-id") === targetId) {
            btn.scrollIntoView({ behavior: "smooth", block: "nearest", inline: "center" });
            break;
          }
        }
      });
    },

    addTunnel() {
      this.tunnelMenuOpen = false;
      const nextPort = this.nextAvailablePort();
      const newTun = this.createEmptyTunnel(this.config.tunnels.length + 1, nextPort);
      this.config.tunnels.push(newTun);
      this.config.active_id = newTun.id;
      this.scheduleSave();
      this.scrollActiveTabIntoView(newTun.id);
    },

    duplicateActiveTunnel() {
      this.tunnelMenuOpen = false;
      const src = this.activeTunnel;
      const nextPort = this.nextAvailablePort();
      const baseName = (src.name || "").trim() || "隧道";
      const cloned = {
        id: `tunnel-${Date.now()}-${Math.floor(Math.random() * 1000)}`,
        name: `${baseName} 副本`,
        listenAddr: src.listenAddr,
        listenPort: nextPort,
        protocol: src.protocol,
        hops: src.hops.map((h, i) => ({
          ...h,
          id: `hop-${Date.now()}-${i + 1}`,
        })),
      };
      this.config.tunnels.push(cloned);
      this.config.active_id = cloned.id;
      this.scheduleSave();
      this.scrollActiveTabIntoView(cloned.id);
    },

    removeActiveTunnel() {
      if (this.config.tunnels.length <= 1 || this.isLocked) return;
      const idx = this.config.tunnels.findIndex((t) => t.id === this.activeTunnel.id);
      if (idx === -1) return;
      this.config.tunnels.splice(idx, 1);
      const nextIdx = Math.max(0, idx - 1);
      this.config.active_id = this.config.tunnels[nextIdx].id;
      this.scheduleSave();
      this.scrollActiveTabIntoView(this.config.active_id);
    },

    toggleListenAddr() {
      if (this.isLocked) return;
      this.activeTunnel.listenAddr = this.isLanExposed ? "127.0.0.1" : "0.0.0.0";
      this.scheduleSave();
    },

    scheduleSave() {
      if (this.suppressAutoSave) return;
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
      }
      this.saveTimer = setTimeout(() => {
        this.saveTimer = null;
        this.persistConfig();
      }, 500);
    },

    buildPayload() {
      return {
        active_id: this.config.active_id,
        tunnels: this.config.tunnels.map((t, tIdx) => ({
          id: t.id || `tunnel-${tIdx + 1}`,
          name: (t.name || "").trim(),
          listenAddr: t.listenAddr === "0.0.0.0" ? "0.0.0.0" : "127.0.0.1",
          listenPort: Math.max(1, Math.min(65535, parseInt(t.listenPort, 10) || 10808)),
          protocol: t.protocol || "mixed",
          hops: t.hops.map((h, i) => ({
            id: h.id || `hop-${tIdx + 1}-${i + 1}`,
            host: (h.host || "").trim(),
            port: Math.max(1, Math.min(65535, parseInt(h.port, 10) || 22)),
            username: (h.username || "root").trim() || "root",
            authType: h.authType === "key" ? "key" : "password",
            password: h.password || "",
            keyPath: (h.keyPath || "").trim(),
            passphrase: h.passphrase || "",
          })),
        })),
      };
    },

    async persistConfig() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      try {
        await window.go.main.App.SaveConfig(this.buildPayload());
      } catch (err) {
        console.error("自动保存失败:", err);
      }
    },

    addHop() {
      if (this.isLocked) return;
      this.activeTunnel.hops.push(this.createEmptyHop(this.activeTunnel.hops.length + 1));
      this.scheduleSave();
      this.$nextTick(() => {
        const list = this.$refs.hopList;
        if (list) list.scrollTo({ top: list.scrollHeight, behavior: "smooth" });
      });
    },

    removeHop(index) {
      if (this.isLocked || this.activeTunnel.hops.length <= 1) return;
      this.activeTunnel.hops.splice(index, 1);
      this.scheduleSave();
    },

    moveHop(index, delta) {
      if (this.isLocked) return;
      const hops = this.activeTunnel.hops;
      const target = index + delta;
      if (target < 0 || target >= hops.length) return;
      const copy = [...hops];
      const [item] = copy.splice(index, 1);
      copy.splice(target, 0, item);
      this.activeTunnel.hops = copy;
      this.scheduleSave();
    },

    setAuthType(hop, type) {
      if (this.isLocked) return;
      hop.authType = type;
      this.scheduleSave();
    },

    isSecretVisible(key) {
      return !!this.showSecrets[key];
    },

    toggleSecret(key) {
      this.showSecrets[key] = !this.showSecrets[key];
    },

    async browseKeyFile(hop) {
      if (this.isLocked) return;
      if (!window.go || !window.go.main || !window.go.main.App) return;
      try {
        const path = await window.go.main.App.SelectPrivateKeyFile();
        if (path) {
          hop.keyPath = path;
          this.scheduleSave();
        }
      } catch (err) {
        console.error("选择私钥文件失败:", err);
      }
    },

    async toggleTunnel() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      const tid = this.activeTunnel.id;

      if (this.isConnected || this.isConnecting) {
        const snap = await window.go.main.App.DisconnectTunnel(tid);
        if (snap) this.applyTunnelStatus(snap);
        return;
      }

      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }

      const payload = this.buildPayload();
      try {
        const snap = await window.go.main.App.ConnectTunnel(tid, payload);
        if (snap) this.applyTunnelStatus(snap);
      } catch (err) {
        const prev = this.tunnelStatuses[tid] || this.defaultTunnelStatus(tid);
        if (!prev.lastError) {
          this.applyTunnelStatus({ ...prev, state: "error", lastError: String(err) });
        }
      }
    },

    async connectAllTunnels() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      const gs = await window.go.main.App.ConnectAll(this.buildPayload());
      if (gs) this.applyGlobalStatus(gs);
    },

    async disconnectAllTunnels() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      const gs = await window.go.main.App.DisconnectAll();
      if (gs) this.applyGlobalStatus(gs);
    },

    async pingActiveTunnel() {
      if (!this.isConnected || this.pinging) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.PingTunnel) {
        return;
      }
      const tid = this.activeTunnel.id;
      this.pinging = true;
      const started = Date.now();
      try {
        const rttMs = await window.go.main.App.PingTunnel(tid);
        const prev = this.tunnelStatuses[tid] || this.defaultTunnelStatus(tid);
        this.applyTunnelStatus({ ...prev, latencyMs: typeof rttMs === "number" ? rttMs : -1 });
      } catch (err) {
        const prev = this.tunnelStatuses[tid] || this.defaultTunnelStatus(tid);
        this.applyTunnelStatus({ ...prev, latencyMs: -1 });
      } finally {
        const elapsed = Date.now() - started;
        if (elapsed < 220) {
          await new Promise((r) => setTimeout(r, 220 - elapsed));
        }
        this.pinging = false;
      }
    },

    async copyEndpoint() {
      if (!this.activeStatus.listenAddr) return;
      try {
        await navigator.clipboard.writeText(this.activeStatus.listenAddr);
        this.copiedTip = true;
        setTimeout(() => {
          this.copiedTip = false;
        }, 1600);
      } catch (err) {
        console.error("复制失败:", err);
      }
    },

    async clearLogs() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      const snap = await window.go.main.App.ClearTunnelLogs(this.activeTunnel.id);
      if (snap) this.applyTunnelStatus(snap);
    },

    toggleLogs() {
      this.logsExpanded = !this.logsExpanded;
      if (this.logsExpanded) {
        this.$nextTick(() => this.scrollLogsToBottom());
      }
    },

    scrollLogsToBottom() {
      const box = this.$refs.logBox;
      if (box) {
        box.scrollTop = box.scrollHeight;
      }
    },

    openRepo() {
      const target = this.repoURL || "https://github.com/GitHub-hai/HopSock";
      if (window.runtime && window.runtime.BrowserOpenURL) {
        window.runtime.BrowserOpenURL(target);
      }
    },

    async checkForUpdates(manual = false) {
      if (this.updateChecking) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.CheckUpdate) {
        return;
      }
      this.updateChecking = true;
      try {
        const info = await window.go.main.App.CheckUpdate();
        if (info && info.has_update) {
          this.updateInfo = info;
          this.updateError = "";
          this.updateProgress = 0;
          this.updateStageText = "";
          this.updateModalOpen = true;
        } else if (manual) {
          this.showStatusNotice("当前已是最新版本");
        }
      } catch (err) {
        if (manual) {
          this.showStatusNotice("检查更新失败，请稍后重试");
        }
      } finally {
        this.updateChecking = false;
      }
    },

    closeUpdateModal() {
      if (this.updateApplying) return;
      this.updateModalOpen = false;
      this.updateError = "";
    },

    openReleasePage() {
      const target = (this.updateInfo && this.updateInfo.html_url) || `${this.repoURL || "https://github.com/GitHub-hai/HopSock"}/releases/latest`;
      if (window.runtime && window.runtime.BrowserOpenURL) {
        window.runtime.BrowserOpenURL(target);
      }
    },

    async startUpdate() {
      if (this.updateApplying) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ApplyUpdate) {
        return;
      }
      this.updateApplying = true;
      this.updateError = "";
      this.updateProgress = 0;
      this.updateStageText = "正在下载...";
      try {
        await window.go.main.App.ApplyUpdate((this.updateInfo && this.updateInfo.download_url) || "");
        this.updateApplying = false;
        this.updateModalOpen = false;
      } catch (err) {
        this.updateApplying = false;
        this.updateError = String(err || "更新失败");
      }
    },

    bindTrayMinimizeListeners() {
      const checkMinimised = () => {
        if (window.go && window.go.main && window.go.main.App && window.go.main.App.HideIfMinimised) {
          window.go.main.App.HideIfMinimised().catch(() => {});
        }
      };

      document.addEventListener("visibilitychange", () => {
        if (document.hidden) {
          checkMinimised();
        }
      });

      let resizeTimer = null;
      window.addEventListener("resize", () => {
        if (resizeTimer) {
          clearTimeout(resizeTimer);
        }
        resizeTimer = setTimeout(() => {
          resizeTimer = null;
          checkMinimised();
        }, 80);
      });
    },

    minimiseWindow() {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.HideToTray) {
        window.go.main.App.HideToTray().catch(() => {});
        return;
      }
      if (window.runtime && window.runtime.WindowHide) {
        window.runtime.WindowHide();
      }
    },

    async quitWindow() {
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
        await this.persistConfig();
      }
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.QuitApp) {
        window.go.main.App.QuitApp().catch(() => {});
        return;
      }
      if (window.runtime && window.runtime.Quit) {
        window.runtime.Quit();
      }
    },
  }));
});
