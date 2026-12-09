document.addEventListener("alpine:init", () => {
  Alpine.data("hopSockApp", () => ({
    config: {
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
    status: {
      state: "disconnected",
      hopCount: 0,
      listenAddr: "",
      protocol: "mixed",
      summary: "就绪，配置跳板后点击启动代理隧道",
      lastError: "",
      configPath: "",
      logs: [],
    },
    logsExpanded: false,
    copiedTip: false,
    showSecrets: {},
    saveTimer: null,
    suppressAutoSave: false,

    async init() {
      await this.loadInitialData();

      if (window.runtime && window.runtime.EventsOn) {
        window.runtime.EventsOn("status:changed", (snap) => {
          if (snap) {
            this.applyStatus(snap);
          }
        });
        window.runtime.EventsOn("log:entry", (entry) => {
          if (!entry) return;
          this.status.logs = [...(this.status.logs || []), entry].slice(-100);
          this.$nextTick(() => this.scrollLogsToBottom());
        });
      }
    },

    async loadInitialData() {
      if (!window.go || !window.go.main || !window.go.main.App) {
        return;
      }
      try {
        const [cfg, snap] = await Promise.all([
          window.go.main.App.GetConfig(),
          window.go.main.App.GetStatus(),
        ]);
        if (cfg) {
          this.suppressAutoSave = true;
          this.config = this.normalizeClientConfig(cfg);
          this.$nextTick(() => {
            this.suppressAutoSave = false;
          });
        }
        if (snap) {
          this.applyStatus(snap);
        }
      } catch (err) {
        console.error("加载初始配置失败:", err);
      }
    },

    normalizeClientConfig(cfg) {
      const hops = Array.isArray(cfg.hops) && cfg.hops.length > 0
        ? cfg.hops.map((h, idx) => ({
            id: h.id || `hop-${idx + 1}-${Date.now()}`,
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
        listenAddr: cfg.listenAddr === "0.0.0.0" ? "0.0.0.0" : "127.0.0.1",
        listenPort: Number(cfg.listenPort) || 10808,
        protocol: cfg.protocol || "mixed",
        hops,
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

    applyStatus(snap) {
      this.status = {
        state: snap.state || "disconnected",
        hopCount: snap.hopCount || 0,
        listenAddr: snap.listenAddr || "",
        protocol: snap.protocol || this.config.protocol,
        summary: snap.summary || "",
        lastError: snap.lastError || "",
        configPath: snap.configPath || this.status.configPath || "",
        logs: Array.isArray(snap.logs) ? snap.logs : this.status.logs || [],
      };
    },

    get isLocked() {
      return this.status.state === "connecting" || this.status.state === "connected";
    },

    get isConnected() {
      return this.status.state === "connected";
    },

    get isConnecting() {
      return this.status.state === "connecting";
    },

    get isError() {
      return this.status.state === "error";
    },

    get isLanExposed() {
      return this.config.listenAddr === "0.0.0.0";
    },

    get statusBarText() {
      if (this.status.lastError) {
        return this.status.lastError;
      }
      if (this.status.summary) {
        return this.status.summary;
      }
      const logs = this.status.logs || [];
      if (logs.length > 0) {
        return logs[logs.length - 1].message;
      }
      return "就绪";
    },

    toggleListenAddr() {
      if (this.isLocked) return;
      this.config.listenAddr = this.isLanExposed ? "127.0.0.1" : "0.0.0.0";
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
        listenAddr: this.config.listenAddr === "0.0.0.0" ? "0.0.0.0" : "127.0.0.1",
        listenPort: Math.max(1, Math.min(65535, parseInt(this.config.listenPort, 10) || 10808)),
        protocol: this.config.protocol || "mixed",
        hops: this.config.hops.map((h, i) => ({
          id: h.id || `hop-${i + 1}`,
          host: (h.host || "").trim(),
          port: Math.max(1, Math.min(65535, parseInt(h.port, 10) || 22)),
          username: (h.username || "root").trim() || "root",
          authType: h.authType === "key" ? "key" : "password",
          password: h.password || "",
          keyPath: (h.keyPath || "").trim(),
          passphrase: h.passphrase || "",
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
      this.config.hops.push(this.createEmptyHop(this.config.hops.length + 1));
      this.scheduleSave();
      this.$nextTick(() => {
        const list = this.$refs.hopList;
        if (list) list.scrollTo({ top: list.scrollHeight, behavior: "smooth" });
      });
    },

    removeHop(index) {
      if (this.isLocked || this.config.hops.length <= 1) return;
      this.config.hops.splice(index, 1);
      this.scheduleSave();
    },

    moveHop(index, delta) {
      if (this.isLocked) return;
      const target = index + delta;
      if (target < 0 || target >= this.config.hops.length) return;
      const copy = [...this.config.hops];
      const [item] = copy.splice(index, 1);
      copy.splice(target, 0, item);
      this.config.hops = copy;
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

      if (this.isConnected || this.isConnecting) {
        const snap = await window.go.main.App.Disconnect();
        if (snap) this.applyStatus(snap);
        return;
      }

      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }

      const payload = this.buildPayload();
      try {
        const snap = await window.go.main.App.Connect(payload);
        if (snap) this.applyStatus(snap);
      } catch (err) {
        // 后端会同步推送 error 状态，这里兜底更新提示
        if (!this.status.lastError) {
          this.status.state = "error";
          this.status.lastError = String(err);
        }
      }
    },

    async copyEndpoint() {
      if (!this.status.listenAddr) return;
      try {
        await navigator.clipboard.writeText(this.status.listenAddr);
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
      const snap = await window.go.main.App.ClearLogs();
      if (snap) this.applyStatus(snap);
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

    minimiseWindow() {
      if (window.runtime && window.runtime.WindowMinimise) {
        window.runtime.WindowMinimise();
      }
    },

    quitWindow() {
      if (window.runtime && window.runtime.Quit) {
        window.runtime.Quit();
      }
    },
  }));
});
