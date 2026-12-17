const I18N = {
  zh: {
    checkUpdateTip: "点击检查更新",
    openRepoTip: "访问 GitHub 仓库",
    switchLangTip: "Switch to English",
    settingsTip: "设置",
    settingsLangLabel: "界面语言",
    settingsThemeLabel: "外观主题",
    themeAuto: "自动",
    themeAutoTip: "自动（跟随系统）",
    themeLight: "浅色",
    themeDark: "深色",
    langZhLabel: "简体中文",
    langEnLabel: "English",
    switchToLightTip: "切换为浅色主题",
    switchToDarkTip: "切换为深色主题",
    minimiseToTrayTip: "最小化到系统托盘",
    minimiseWindowTip: "最小化",
    maximiseWindowTip: "最大化",
    restoreWindowTip: "还原窗口",
    closeAppTip: "关闭应用",
    settingsCloseActionLabel: "关闭按钮行为",
    closeActionAsk: "每次询问",
    closeActionTray: "挂入后台",
    closeActionQuit: "直接退出",
    manageSavedHostsBtn: "管理已存节点...",
    manageKnownHostsBtn: "已知主机指纹...",
    knownHostsTitle: "已知主机指纹",
    knownHostsSearchPlaceholder: "搜索主机、算法或指纹...",
    knownHostsEmpty: "暂无已钉选的 SSH 主机指纹",
    knownHostsNoMatch: "未找到匹配的已知主机记录",
    knownHostsDeleteTip: "删除此指纹",
    knownHostsLoadError: "读取已知主机记录失败",
    hostKeyMismatchTitle: "SSH 主机指纹变更",
    hostKeyMismatchWarn: "目标主机返回的公钥与本地 known_hosts 记录不一致。若为端口转发复用、容器重建或双机切换，可追加信任使其共存；若非预期变更请取消并排查中间人风险。",
    hostKeyHopLabel: "跳板 #{index}",
    hostKeyTypeLabel: "密钥算法",
    hostKeyExistingLabel: "已信任指纹（{count}）",
    hostKeyNewLabel: "本次收到新指纹",
    hostKeyAppendBtn: "同时信任（共存）",
    hostKeyReplaceBtn: "替换旧指纹",
    hostKeyAppendHint: "保留旧指纹并追加新指纹，适合同 IP:Port 切换多台主机",
    hostKeyReplaceHint: "移除该主机的旧指纹，仅保留本次新指纹",
    clearHopTip: "清空当前跳板",
    deleteHopLockedTip: "请先删除下级跳板",
    settingsBackupLabel: "配置备份",
    exportAllBtn: "导出全部",
    importAllBtn: "导入全部",
    importAllModalTitle: "导入全部配置",
    importAllSummaryCounts: "共 {tunnels} 条隧道、{hosts} 个已存跳板",
    importAllNoPwdHint: "出于安全，导入数据不含密码及私钥路径，启动前请补充",
    importAllMergeBtn: "追加合并",
    importAllOverwriteBtn: "覆盖现有",
    importAllOverwriteWarn: "“覆盖现有”将断开当前运行中的隧道",
    closeConfirmTitle: "关闭 HopSock 窗口",
    closeConfirmDesc: "您希望将 HopSock 最小化到系统托盘后台运行，还是直接退出程序？",
    closeConfirmTrayBtn: "最小化到托盘（后台运行）",
    closeConfirmQuitBtn: "直接退出程序",
    closeConfirmHint: "可在右上角设置中随时更改",
    allTunnelsMenuTip: "展开全部隧道下拉菜单",
    newTunnelTip: "新建隧道标签",
    allTunnelsCount: "全部隧道 ({count})",
    runningCountBadge: "{count} 路运行中",
    allIdle: "均未运行",
    dragToSort: "按住拖拽排序",
    untitled: "未命名",
    defaultTunnel: "默认隧道",
    tunnelIndex: "隧道 {index}",
    copySuffix: " 副本",
    remarkPlaceholder: "备注名（选填，同步显示在标签）",
    duplicateTunnelTip: "复制当前配置为新标签",
    copyBtn: "复制",
    copiedBtn: "已复制",
    deleteLockedTip: "运行中禁止删除标签",
    deleteMinTip: "至少保留 1 个隧道标签",
    deleteTabTip: "删除此标签",
    listenAddr: "监听地址",
    lanExposedTip: "当前对局域网开放 (0.0.0.0)，点击切回仅本机",
    localOnlyTip: "当前仅本机访问 (127.0.0.1)，点击开放局域网",
    localOnly: "仅本机",
    portLabel: "端口",
    proxyProtocol: "代理协议",
    protoMixed: "Mixed (HTTP+SOCKS5混合)",
    copyEndpointTip: "点击复制代理地址",
    startTunnel: "启动代理隧道",
    connectingCancel: "正在连接... 点击取消",
    disconnect: "断开连接",
    hopsRunning: "{count} 跳运行中",
    sshHopChain: "SSH 跳板链",
    hopLevel: "{count} 级",
    lockedTip: "当前隧道运行中，配置已锁定",
    autoSaveTip: "变更自动保存",
    hostNotSet: "未填写主机地址",
    moveUp: "上移",
    moveDown: "下移",
    deleteHop: "删除",
    hostPlaceholder: "主机 IP / 域名",
    usernamePlaceholder: "用户名 (root)",
    authPassword: "密码",
    authKey: "私钥",
    passwordPlaceholder: "SSH 登录密码",
    toggleSecretTip: "显示/隐藏密码",
    keyPathPlaceholder: "私钥文件路径 (如 ~/.ssh/id_ed25519)",
    chooseFile: "选择文件",
    passphrasePlaceholder: "私钥 Passphrase（无密码保护可留空）",
    togglePassphraseTip: "显示/隐藏 Passphrase",
    addHop: "添加 SSH 跳板",
    runningSummary: "运行中: {count} 路",
    allStandby: "全部待机",
    startAll: "全部启动",
    stopAll: "全部断开",
    logsTitle: "运行日志",
    copyLogsTip: "复制全部日志",
    clearBtn: "清空",
    noLogs: "暂无日志记录",
    ready: "就绪",
    defaultSummary: "就绪，配置跳板后点击启动代理隧道",
    disconnectedSummary: "已断开连接",
    pingTip: "点击立即测速",
    toggleLogsTip: "展开或收起运行日志",
    updateTitle: "发现新版本",
    releaseNotesLabel: "更新说明",
    noReleaseNotes: "暂无更新说明，可点击查看详情前往 GitHub Release 页面。",
    laterBtn: "暂不更新",
    detailsBtn: "查看详情",
    updateNowBtn: "立即更新",
    alreadyLatest: "当前已是最新版本",
    checkFailed: "检查更新失败，请稍后重试",
    stage_downloading: "正在下载...",
    stage_extracting: "正在解压更新包...",
    stage_installing: "正在替换程序...",
    stage_restarting: "更新完成，正在重启...",
    updateFailed: "更新失败",
    savedHostsBtn: "已存节点",
    searchHostsPlaceholder: "搜索备注 / IP / 用户名...",
    noSavedHosts: "暂无已存节点，填写后可点击右侧星标收藏",
    noMatchedHosts: "无匹配节点",
    saveHostTip: "收藏到常用节点库",
    updateSyncHostTip: "节点信息已变更，点击更新并同步所有关联跳板",
    savedHostBadgeTip: "已绑定常用节点（点击修改备注或另存）",
    hostAliasPlaceholder: "节点备注名（如：香港跳板）",
    saveConfirmBtn: "保存",
    saveAsNewBtn: "另存新节点",
    cancelBtn: "取消",
    deleteSavedHostTip: "从节点库移除",
    savedHostAdded: "已收藏至常用节点库",
    savedHostUpdated: "已更新常用节点",
    savedHostSynced: "已同步更新 {count} 处关联跳板",
    savedHostDeleted: "已从节点库移除（保留当前跳板配置）",
    fillHostFirst: "请先填写主机 IP / 域名后再收藏",
    probeBtn: "拨测",
    probingBtn: "拨测中...",
    probeTip: "从第 1 跳链式拨测至此节点",
    probeSuccessText: "连通正常",
    probeFailedDefault: "拨测失败",
    probeMissingHost: "请先填写第 {index} 跳主机地址",
    hostManagerTitle: "SSH 跳板节点管理",
    newHostBtn: "新建节点",
    editHostTitle: "编辑节点",
    newHostTitle: "新建节点",
    hostAliasLabel: "跳板别名",
    hostAliasHint: "留空则默认使用 user@host:port",
    hostLinkedSyncHint: "保存后将自动同步更新 {count} 处关联跳板",
    saveHostBtn: "保存节点",
    saveAndSyncBtn: "保存并同步",
    hostManagerEmpty: "暂无已存节点，点击上方“新建节点”添加常用跳板",
    linkedCountBadge: "关联 {count} 处",
    backBtn: "返回",
    editHostTip: "编辑节点",
    exportTunnelTip: "导出当前隧道（自动脱敏不含密码）",
    importTunnelTip: "导入隧道配置 (.json)",
    exportSuccess: "已导出脱敏隧道配置",
    exportFailed: "导出失败",
    importSuccess: "隧道已导入",
    importSuccessClearPwd: "隧道已导入（出于安全已清空密码，请补充后启动）",
    importFailed: "导入失败",
    bindFailedTitle: "端口监听失败",
    bindPartialTitle: "部分地址监听成功",
    bindSucceededSection: "已正常监听",
    bindFailedSection: "监听报错",
    bindPartialHint: "已成功监听的网口代理正常运行中，关闭此提示不影响当前隧道。",
    bindFailedHint: "请检查端口占用情况或更换本地监听端口后重试。",
    bindCloseBtn: "知道了",
    bindReason_in_use: "端口已被占用",
    bindReason_permission: "权限不足（请尝试高位端口或管理员权限）",
    bindReason_unavailable: "网卡地址不可用",
    proxyAuthUserPlaceholder: "代理认证用户（选填）",
    proxyAuthPassPlaceholder: "代理密码（留空免密）",
    lanNoAuthWarn: "局域网无认证开放",
    globalRunningRatio: "运行 {running}/{total}",
    droppedSinglePill: "{label} 掉线",
    droppedMultiPill: "{count} 条掉线",
    droppedPillTip: "点击跳转定位异常掉线隧道",
    droppedBadge: "掉线",
    dismissDropBtn: "清除",
    dismissDropTip: "确认并清除异常掉线状态",
    stateStandby: "待机",
    stateConnectingShort: "连接中",
    stateRunningShort: "运行中",
    stateDroppedShort: "掉线",
    stateErrorShort: "异常",
  },
  en: {
    checkUpdateTip: "Check for updates",
    openRepoTip: "Open GitHub repository",
    switchLangTip: "切换为简体中文",
    settingsTip: "Settings",
    settingsLangLabel: "Language",
    settingsThemeLabel: "Theme",
    themeAuto: "Auto",
    themeAutoTip: "Auto (Follow System)",
    themeLight: "Light",
    themeDark: "Dark",
    langZhLabel: "简体中文",
    langEnLabel: "English",
    switchToLightTip: "Switch to Light Mode",
    switchToDarkTip: "Switch to Dark Mode",
    minimiseToTrayTip: "Minimize to system tray",
    minimiseWindowTip: "Minimize",
    maximiseWindowTip: "Maximize",
    restoreWindowTip: "Restore",
    closeAppTip: "Quit HopSock",
    settingsCloseActionLabel: "Close Action",
    closeActionAsk: "Ask",
    closeActionTray: "Tray",
    closeActionQuit: "Quit",
    manageSavedHostsBtn: "Manage Saved Nodes...",
    manageKnownHostsBtn: "Known Hosts...",
    knownHostsTitle: "Known Hosts",
    knownHostsSearchPlaceholder: "Search host, key type, or fingerprint...",
    knownHostsEmpty: "No pinned SSH host fingerprints yet",
    knownHostsNoMatch: "No matching known host entries",
    knownHostsDeleteTip: "Delete fingerprint",
    knownHostsLoadError: "Failed to load known hosts",
    hostKeyMismatchTitle: "SSH Host Key Mismatch",
    hostKeyMismatchWarn: "The server host key differs from ~/.hopsock/known_hosts. If this IP:Port is shared across multiple hosts or rebuilt, you can trust & add it to coexist; otherwise cancel and check for MITM.",
    hostKeyHopLabel: "Hop #{index}",
    hostKeyTypeLabel: "Key Type",
    hostKeyExistingLabel: "Trusted Fingerprint(s) ({count})",
    hostKeyNewLabel: "Received New Fingerprint",
    hostKeyAppendBtn: "Trust & Add",
    hostKeyReplaceBtn: "Replace Old Key",
    hostKeyAppendHint: "Keep existing key(s) and add this one (best for shared IP:Port)",
    hostKeyReplaceHint: "Remove old key(s) for this host and keep only the new one",
    clearHopTip: "Clear current hop",
    deleteHopLockedTip: "Delete downstream hop first",
    settingsBackupLabel: "Backup",
    exportAllBtn: "Export All",
    importAllBtn: "Import All",
    importAllModalTitle: "Import All Config",
    importAllSummaryCounts: "{tunnels} tunnel(s), {hosts} saved node(s)",
    importAllNoPwdHint: "Passwords and key paths are stripped for security. Please refill before starting.",
    importAllMergeBtn: "Append & Merge",
    importAllOverwriteBtn: "Overwrite Existing",
    importAllOverwriteWarn: "Overwrite will disconnect currently running tunnels",
    closeConfirmTitle: "Close HopSock",
    closeConfirmDesc: "Minimize HopSock to the system tray in the background, or quit the app?",
    closeConfirmTrayBtn: "Minimize to Tray (Background)",
    closeConfirmQuitBtn: "Quit Application",
    closeConfirmHint: "You can change this anytime in Settings",
    allTunnelsMenuTip: "All tunnels menu",
    newTunnelTip: "New tunnel tab",
    allTunnelsCount: "All Tunnels ({count})",
    runningCountBadge: "{count} running",
    allIdle: "All idle",
    dragToSort: "Drag to reorder",
    untitled: "Untitled",
    defaultTunnel: "Default Tunnel",
    tunnelIndex: "Tunnel {index}",
    copySuffix: " Copy",
    remarkPlaceholder: "Label (optional, synced to tab)",
    duplicateTunnelTip: "Duplicate current tunnel",
    copyBtn: "Copy",
    copiedBtn: "Copied",
    deleteLockedTip: "Stop tunnel before deleting",
    deleteMinTip: "Keep at least 1 tunnel tab",
    deleteTabTip: "Delete this tab",
    listenAddr: "Listen Addr",
    lanExposedTip: "LAN exposed (0.0.0.0), click for localhost only",
    localOnlyTip: "Localhost only (127.0.0.1), click to expose LAN",
    localOnly: "Local",
    portLabel: "Port",
    proxyProtocol: "Protocol",
    protoMixed: "Mixed (HTTP+SOCKS5)",
    copyEndpointTip: "Copy proxy address",
    startTunnel: "Start Proxy Tunnel",
    connectingCancel: "Connecting... Click to cancel",
    disconnect: "Disconnect",
    hopsRunning: "{count} hops active",
    sshHopChain: "SSH Hop Chain",
    hopLevel: "{count} hops",
    lockedTip: "Running, config locked",
    autoSaveTip: "Auto-saved",
    hostNotSet: "Host not set",
    moveUp: "Move up",
    moveDown: "Move down",
    deleteHop: "Delete",
    hostPlaceholder: "Host IP / Domain",
    usernamePlaceholder: "Username (root)",
    authPassword: "Password",
    authKey: "Key",
    passwordPlaceholder: "SSH password",
    toggleSecretTip: "Show/hide password",
    keyPathPlaceholder: "Private key path (e.g. ~/.ssh/id_ed25519)",
    chooseFile: "Browse",
    passphrasePlaceholder: "Key Passphrase (optional)",
    togglePassphraseTip: "Show/hide Passphrase",
    addHop: "Add SSH Hop",
    runningSummary: "Active: {count}",
    allStandby: "All idle",
    startAll: "Start All",
    stopAll: "Stop All",
    logsTitle: "Logs",
    copyLogsTip: "Copy all logs",
    clearBtn: "Clear",
    noLogs: "No logs yet",
    ready: "Ready",
    defaultSummary: "Ready. Configure hops and click Start",
    disconnectedSummary: "Disconnected",
    pingTip: "Click to ping now",
    toggleLogsTip: "Toggle runtime logs",
    updateTitle: "Update Available",
    releaseNotesLabel: "Release Notes",
    noReleaseNotes: "No release notes provided. Click Details to view on GitHub.",
    laterBtn: "Later",
    detailsBtn: "Details",
    updateNowBtn: "Update Now",
    alreadyLatest: "Already on the latest version",
    checkFailed: "Update check failed, please retry later",
    stage_downloading: "Downloading...",
    stage_extracting: "Extracting...",
    stage_installing: "Installing...",
    stage_restarting: "Restarting...",
    updateFailed: "Update failed",
    savedHostsBtn: "Saved",
    searchHostsPlaceholder: "Filter alias / host / user...",
    noSavedHosts: "No saved nodes yet. Click ★ to save one.",
    noMatchedHosts: "No matching nodes",
    saveHostTip: "Save to node library",
    updateSyncHostTip: "Modified — click to update & sync linked hops",
    savedHostBadgeTip: "Linked node (click to rename or save as new)",
    hostAliasPlaceholder: "Node alias (e.g. Bastion-HK)",
    saveConfirmBtn: "Save",
    saveAsNewBtn: "Save New",
    cancelBtn: "Cancel",
    deleteSavedHostTip: "Remove from library",
    savedHostAdded: "Saved to node library",
    savedHostUpdated: "Saved node updated",
    savedHostSynced: "Synced {count} linked hop(s)",
    savedHostDeleted: "Removed from library (hop fields kept)",
    fillHostFirst: "Enter Host IP / Domain before saving",
    probeBtn: "Test",
    probingBtn: "Testing...",
    probeTip: "Test chained SSH connectivity up to this hop",
    probeSuccessText: "Reachable",
    probeFailedDefault: "Probe failed",
    probeMissingHost: "Enter host address for hop #{index} first",
    hostManagerTitle: "Manage SSH Nodes",
    newHostBtn: "New Node",
    editHostTitle: "Edit Node",
    newHostTitle: "New Node",
    hostAliasLabel: "Node Alias",
    hostAliasHint: "Leave empty to use user@host:port",
    hostLinkedSyncHint: "Saving will sync {count} linked hop(s) across tunnels",
    saveHostBtn: "Save Node",
    saveAndSyncBtn: "Save & Sync",
    hostManagerEmpty: "No saved nodes yet. Click New Node to add one.",
    linkedCountBadge: "{count} linked",
    backBtn: "Back",
    editHostTip: "Edit node",
    exportTunnelTip: "Export tunnel (passwords stripped)",
    importTunnelTip: "Import tunnel (.json)",
    exportSuccess: "Sanitized tunnel exported",
    exportFailed: "Export failed",
    importSuccess: "Tunnel imported",
    importSuccessClearPwd: "Tunnel imported (passwords cleared for security, please refill)",
    importFailed: "Import failed",
    bindFailedTitle: "Port Binding Failed",
    bindPartialTitle: "Partial Port Binding",
    bindSucceededSection: "Listening",
    bindFailedSection: "Bind Errors",
    bindPartialHint: "Successfully bound interfaces are running normally. Closing this dialog will not affect the tunnel.",
    bindFailedHint: "Please check port usage or change the local listen port and retry.",
    bindCloseBtn: "Got it",
    bindReason_in_use: "Port already in use",
    bindReason_permission: "Permission denied (try a higher port or admin privileges)",
    bindReason_unavailable: "Interface address unavailable",
    proxyAuthUserPlaceholder: "Proxy user (optional)",
    proxyAuthPassPlaceholder: "Proxy password (optional)",
    lanNoAuthWarn: "LAN open without auth",
    globalRunningRatio: "{running}/{total} Running",
    droppedSinglePill: "{label} Dropped",
    droppedMultiPill: "{count} Dropped",
    droppedPillTip: "Click to locate dropped tunnel",
    droppedBadge: "Dropped",
    dismissDropBtn: "Dismiss",
    dismissDropTip: "Acknowledge and clear dropped state",
    stateStandby: "Standby",
    stateConnectingShort: "Connecting",
    stateRunningShort: "Running",
    stateDroppedShort: "Dropped",
    stateErrorShort: "Error",
  },
};

document.addEventListener("alpine:init", () => {
  Alpine.data("hopSockApp", () => ({
    config: {
      language: "zh",
      theme: "",
      close_action: "",
      active_id: "tunnel-1",
      saved_hosts: [],
      tunnels: [
        {
          id: "tunnel-1",
          name: "默认隧道",
          listenAddr: "127.0.0.1",
          listenPort: 10808,
          protocol: "socks5",
          proxy_user: "",
          proxy_pass: "",
          hops: [
            {
              id: "hop-1",
              saved_host_id: "",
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
    settingsOpen: false,
    hostPickerHopIndex: null,
    hostPickerStyle: "",
    hostSearch: "",
    aliasModalHopIndex: null,
    aliasInput: "",
    dragIndex: null,
    dragOverIndex: null,
    dragOverPos: null,
    isDraggingTunnel: false,
    copiedTip: false,
    logsCopied: false,
    pinging: false,
    showSecrets: {},
    hopProbes: {},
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
    closeConfirmModalOpen: false,
    bindReportModal: null,
    bindReportQueue: [],
    isMaximized: false,
    windowResizeTimer: null,
    windowStateSyncTimer: null,
    hostManagerOpen: false,
    hostManagerSearch: "",
    hostManagerEditingId: null,
    hostManagerForm: null,
    hostManagerError: "",
    importAllModalOpen: false,
    importAllPreview: null,
    importAllBusy: false,
    importAllError: "",
    hostKeyModal: null,
    hostKeyQueue: [],
    seenHostKeyTokens: {},
    hostKeyBusy: false,
    hostKeyError: "",
    knownHostsOpen: false,
    knownHosts: [],
    knownHostsLoading: false,
    knownHostsSearch: "",
    knownHostsError: "",
    systemPrefersDark: window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)").matches : true,

    async init() {
      this.bindSystemThemeListener();
      document.addEventListener("visibilitychange", () => {
        document.documentElement.classList.toggle("app-hidden", document.hidden);
      });
      await this.loadInitialData();
      this.bindWindowResizeListener();

      if (window.runtime && window.runtime.EventsOn) {
        window.runtime.EventsOn("window:maximized", (flag) => {
          this.applyMaximizedState(!!flag);
        });
        window.runtime.EventsOn("app:confirm-close", () => {
          this.openCloseConfirmModal();
        });
        window.runtime.EventsOn("tunnel:bind-report", (report) => {
          this.enqueueBindReport(report);
        });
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
            [entry.tunnelId]: this.normalizeTunnelStatus(entry.tunnelId, { ...prev, logs: nextLogs }),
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
          if (p.stage && this.t(`stage_${p.stage}`) !== `stage_${p.stage}`) {
            this.updateStageText = this.t(`stage_${p.stage}`);
          } else if (p.message) {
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
        const [cfg, gs, ver, repo, isMax] = await Promise.all([
          window.go.main.App.GetConfig(),
          window.go.main.App.GetAllStatus(),
          window.go.main.App.GetVersion ? window.go.main.App.GetVersion() : Promise.resolve("dev"),
          window.go.main.App.GetRepoURL ? window.go.main.App.GetRepoURL() : Promise.resolve("https://github.com/GitHub-hai/HopSock"),
          window.go.main.App.IsWindowMaximised ? window.go.main.App.IsWindowMaximised() : Promise.resolve(false),
        ]);
        this.applyMaximizedState(!!isMax);
        if (ver) {
          this.version = ver;
        }
        if (repo) {
          this.repoURL = repo;
        }
        if (cfg) {
          this.suppressAutoSave = true;
          this.config = this.normalizeClientConfig(cfg);
          document.documentElement.lang = this.config.language === "en" ? "en" : "zh-CN";
          this.applyTheme(true);
          this.$nextTick(() => {
            this.suppressAutoSave = false;
            this.scrollActiveTabIntoView(this.config.active_id);
          });
        } else {
          this.applyTheme(false);
        }
        if (gs) {
          this.applyGlobalStatus(gs);
        }
      } catch (err) {
        console.error("Failed to load initial config:", err);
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
              saved_host_id: typeof h.saved_host_id === "string" ? h.saved_host_id : "",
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
          protocol: t.protocol || "socks5",
          proxy_user: typeof t.proxy_user === "string" ? t.proxy_user : "",
          proxy_pass: typeof t.proxy_pass === "string" ? t.proxy_pass : "",
          hops,
        };
      });

      const saved_hosts = Array.isArray(cfg.saved_hosts)
        ? cfg.saved_hosts.map((sh, idx) => ({
            id: sh.id || `host-${idx + 1}`,
            alias: typeof sh.alias === "string" ? sh.alias : "",
            host: sh.host || "",
            port: Number(sh.port) || 22,
            user: sh.user || "root",
            auth_type: sh.auth_type === "key" ? "key" : "password",
            password: sh.password || "",
            key_path: sh.key_path || "",
            passphrase: sh.passphrase || "",
          }))
        : [];

      const activeExists = tunnels.some((t) => t.id === cfg.active_id);
      const rawTheme = typeof cfg.theme === "string" ? cfg.theme.trim().toLowerCase() : "";
      const theme = rawTheme === "light" || rawTheme === "dark" ? rawTheme : "";
      const rawClose = typeof cfg.close_action === "string" ? cfg.close_action.trim().toLowerCase() : "";
      const close_action = rawClose === "tray" || rawClose === "quit" ? rawClose : "";
      return {
        language: cfg.language === "en" ? "en" : "zh",
        theme,
        close_action,
        active_id: activeExists ? cfg.active_id : tunnels[0].id,
        tunnels,
        saved_hosts,
      };
    },

    createEmptyHop(num) {
      return {
        id: `hop-${Date.now()}-${num || Math.floor(Math.random() * 1000)}`,
        saved_host_id: "",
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
        name: name || this.t("tunnelIndex", { index }),
        listenAddr: "127.0.0.1",
        listenPort: port || 10808,
        protocol: "socks5",
        proxy_user: "",
        proxy_pass: "",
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
        running: false,
        isDropped: false,
        hopCount: 0,
        listenAddr: "",
        listenPort: 0,
        protocol: "socks5",
        summary: "",
        lastError: "",
        latencyMs: -1,
        logs: [],
      };
    },

    normalizeTunnelStatus(id, snap) {
      const merged = {
        ...this.defaultTunnelStatus(id),
        ...(snap || {}),
        id,
        logs: snap && Array.isArray(snap.logs) ? snap.logs : [],
      };
      const state = merged.state || "disconnected";
      merged.running = merged.running === true || state === "connected";
      if (merged.running || state === "connected" || state === "disconnected" || state === "connecting") {
        merged.isDropped = false;
      }
      if (merged.running) {
        merged.lastError = "";
      }
      return merged;
    },

    applyTunnelStatus(snap) {
      if (!snap || !snap.id) return;
      this.tunnelStatuses = {
        ...this.tunnelStatuses,
        [snap.id]: this.normalizeTunnelStatus(snap.id, snap),
      };
      this.recomputeRunningCount();
      if (snap.hostKeyMismatch && snap.hostKeyMismatch.token) {
        this.enqueueHostKeyMismatch(snap.hostKeyMismatch, {
          type: "connect",
          tunnelId: snap.id,
        });
      }
    },

    applyGlobalStatus(gs) {
      if (gs.tunnels && typeof gs.tunnels === "object") {
        const normalized = {};
        for (const [id, snap] of Object.entries(gs.tunnels)) {
          normalized[id] = this.normalizeTunnelStatus(id, snap);
          if (snap && snap.hostKeyMismatch && snap.hostKeyMismatch.token) {
            this.enqueueHostKeyMismatch(snap.hostKeyMismatch, {
              type: "connect",
              tunnelId: id,
            });
          }
        }
        this.tunnelStatuses = normalized;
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

    getStatusDotClass(tunnel) {
      const id = typeof tunnel === "string" ? tunnel : (tunnel && tunnel.id) || "";
      const st = id ? this.tunnelStatuses[id] : null;
      const state = st ? st.state || "disconnected" : "disconnected";
      const dropped = this.isTunnelDropped(id);
      const dark = this.isDark;

      if (state === "connecting") {
        return dark
          ? "bg-amber-400 ring-2 ring-amber-400/25 animate-pulse"
          : "bg-amber-500 ring-2 ring-amber-500/20 animate-pulse";
      }
      if (state === "error" || dropped) {
        return dark
          ? "bg-rose-400 ring-2 ring-rose-400/25"
          : "bg-rose-500 ring-2 ring-rose-500/20";
      }
      if (state !== "connected") {
        return dark ? "bg-slate-500" : "bg-slate-400";
      }

      const ms = st ? st.latencyMs : -1;
      if (typeof ms !== "number" || ms < 0 || ms < 100) {
        return dark
          ? "bg-emerald-400 ring-2 ring-emerald-400/25"
          : "bg-emerald-500 ring-2 ring-emerald-500/20";
      }
      if (ms <= 300) {
        return dark
          ? "bg-amber-400 ring-2 ring-amber-400/25"
          : "bg-amber-500 ring-2 ring-amber-500/20";
      }
      return dark
        ? "bg-rose-400 ring-2 ring-rose-400/25"
        : "bg-rose-500 ring-2 ring-rose-500/20";
    },

    isTunnelRunning(tunnelOrId) {
      const id = typeof tunnelOrId === "string" ? tunnelOrId : (tunnelOrId && tunnelOrId.id) || "";
      if (!id) return false;
      const st = this.tunnelStatuses[id];
      return !!(st && (st.running === true || st.state === "connected"));
    },

    clearLocalDropped(id) {
      if (!id) return;
      const prev = this.tunnelStatuses[id];
      if (!prev || !prev.isDropped) return;
      this.tunnelStatuses = {
        ...this.tunnelStatuses,
        [id]: this.normalizeTunnelStatus(id, { ...prev, isDropped: false }),
      };
    },

    isTunnelDropped(tunnelOrId) {
      const id = typeof tunnelOrId === "string" ? tunnelOrId : (tunnelOrId && tunnelOrId.id) || "";
      if (!id || this.isTunnelRunning(id)) return false;
      const exists = (this.config.tunnels || []).some((t) => t.id === id);
      if (!exists) return false;
      const st = this.tunnelStatuses[id];
      return !!(st && st.isDropped === true && st.state === "error");
    },

    get isActiveDropped() {
      return this.isTunnelDropped(this.activeTunnel && this.activeTunnel.id);
    },

    get droppedTunnels() {
      return (this.config.tunnels || []).filter((t) => this.isTunnelDropped(t.id) && !this.isTunnelRunning(t.id));
    },

    get hasHiddenDroppedTunnels() {
      const activeId = this.activeTunnel && this.activeTunnel.id;
      return this.droppedTunnels.some((t) => t.id !== activeId);
    },

    get droppedPillText() {
      const list = this.droppedTunnels;
      if (list.length === 0) return "";
      if (list.length === 1) {
        const t = list[0];
        const label = t.listenPort || (t.name || "").trim() || 10808;
        return this.t("droppedSinglePill", { label });
      }
      return this.t("droppedMultiPill", { count: list.length });
    },

    jumpToDroppedTunnel() {
      const list = this.droppedTunnels;
      if (list.length === 0) return;
      const curIdx = list.findIndex((t) => t.id === this.config.active_id);
      const target = list[(curIdx + 1) % list.length];
      if (!target) return;
      this.tunnelMenuOpen = false;
      this.selectTunnel(target.id);
    },

    async acknowledgeActiveDrop() {
      const tid = this.activeTunnel && this.activeTunnel.id;
      if (!tid) return;
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.AcknowledgeTunnelDrop) {
        try {
          const snap = await window.go.main.App.AcknowledgeTunnelDrop(tid);
          if (snap) {
            this.applyTunnelStatus(snap);
          }
          return;
        } catch (err) {
          console.error("Failed to acknowledge tunnel drop:", err);
        }
      }
      const prev = this.tunnelStatuses[tid] || this.defaultTunnelStatus(tid);
      this.applyTunnelStatus({
        ...prev,
        state: prev.state === "error" ? "disconnected" : prev.state,
        isDropped: false,
        lastError: "",
        latencyMs: -1,
        summary: "Disconnected.",
      });
    },

    get unifiedStatusText() {
      if (this.isConnected) {
        const ms = this.activeStatus.latencyMs;
        const rtt = typeof ms === "number" && ms >= 0 ? `${ms}ms` : "--ms";
        return `${this.t("stateRunningShort")} · ${rtt}`;
      }
      if (this.isConnecting) {
        return this.t("stateConnectingShort");
      }
      if (this.isActiveDropped) {
        return this.t("stateDroppedShort");
      }
      if (this.isError) {
        return this.t("stateErrorShort");
      }
      return this.t("stateStandby");
    },

    get unifiedStatusTextClass() {
      if (this.isError || this.isActiveDropped) {
        return "text-rose-600 dark:text-rose-300";
      }
      if (this.isConnecting) {
        return "text-amber-600 dark:text-amber-300";
      }
      if (this.isConnected) {
        return this.latencyBadgeClass;
      }
      return "text-slate-600 dark:text-slate-300";
    },

    get footerDetailText() {
      if (this.statusNotice) return this.statusNotice;
      const st = this.activeStatus;
      if (this.isError || this.isActiveDropped) {
        return st.lastError || st.summary || this.statusBarText;
      }
      if (this.isConnected) {
        if (st.summary) return st.summary;
        return st.listenAddr || `${this.activeTunnel.listenAddr}:${this.activeTunnel.listenPort || 10808}`;
      }
      return this.statusBarText;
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
        return "text-slate-500 dark:text-slate-400";
      }
      if (ms < 100) {
        return "text-emerald-600 dark:text-emerald-400";
      }
      if (ms <= 300) {
        return "text-amber-600 dark:text-amber-400";
      }
      return "text-rose-600 dark:text-rose-400";
    },

    get resolvedTheme() {
      if (this.config.theme === "light" || this.config.theme === "dark") {
        return this.config.theme;
      }
      return this.systemPrefersDark ? "dark" : "light";
    },

    get isDark() {
      return this.resolvedTheme === "dark";
    },

    bindSystemThemeListener() {
      if (!window.matchMedia) return;
      const mq = window.matchMedia("(prefers-color-scheme: dark)");
      this.systemPrefersDark = mq.matches;
      const onChange = (e) => {
        this.systemPrefersDark = e.matches;
        if (!this.config.theme) {
          this.applyTheme(true);
        }
      };
      if (mq.addEventListener) {
        mq.addEventListener("change", onChange);
      } else if (mq.addListener) {
        mq.addListener(onChange);
      }
    },

    applyTheme(syncWindow = true) {
      const dark = this.isDark;
      document.documentElement.classList.toggle("dark", dark);
      document.documentElement.style.colorScheme = dark ? "dark" : "light";
      if (syncWindow && window.go && window.go.main && window.go.main.App && window.go.main.App.SetWindowTheme) {
        window.go.main.App.SetWindowTheme(this.resolvedTheme);
      }
    },

    toggleSettingsMenu() {
      this.settingsOpen = !this.settingsOpen;
      if (this.settingsOpen) {
        this.tunnelMenuOpen = false;
      }
    },

    setTheme(mode) {
      const next = mode === "light" || mode === "dark" ? mode : "";
      if (this.config.theme === next) return;
      this.config.theme = next;
      this.applyTheme(true);
      this.scheduleSave();
    },

    async setCloseAction(action) {
      const next = action === "tray" || action === "quit" ? action : "";
      if (this.config.close_action === next) return;
      this.config.close_action = next;
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();
    },

    async toggleTheme() {
      const next = this.isDark ? "light" : "dark";
      this.config.theme = next;
      this.applyTheme(true);
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();
    },

    get lang() {
      return this.config.language === "en" ? "en" : "zh";
    },

    t(key, vars = {}) {
      const dict = I18N[this.lang] || I18N.zh;
      let text = dict[key] !== undefined ? dict[key] : (I18N.zh[key] !== undefined ? I18N.zh[key] : key);
      for (const [k, v] of Object.entries(vars)) {
        text = text.replaceAll(`{${k}}`, String(v));
      }
      return text;
    },

    setLanguage(lang) {
      const next = lang === "en" ? "en" : "zh";
      if (this.lang === next) return;
      this.config.language = next;
      document.documentElement.lang = next === "en" ? "en" : "zh-CN";
      this.scheduleSave();
    },

    async toggleLanguage() {
      this.config.language = this.lang === "zh" ? "en" : "zh";
      document.documentElement.lang = this.config.language === "en" ? "en" : "zh-CN";
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();
    },

    get statusBarText() {
      if (this.statusNotice) return this.statusNotice;
      const st = this.activeStatus;
      if (st.lastError) return st.lastError;
      if (st.summary) {
        if (st.summary === "就绪，配置跳板后点击启动代理隧道") return "Ready. Configure hops and start a tunnel.";
        if (st.summary === "已断开连接") return "Disconnected.";
        return st.summary;
      }
      if (st.logs && st.logs.length > 0) return st.logs[st.logs.length - 1].message;
      if (this.globalLogs.length > 0) return this.globalLogs[this.globalLogs.length - 1].message;
      return "Ready. Configure hops and start a tunnel.";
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
      const remark = (t.name || "").trim() || this.t("untitled");
      return `${port} · ${remark}`;
    },

    selectTunnel(id) {
      this.closeHostPicker();
      this.aliasModalHopIndex = null;
      this.clearAllHopProbes();
      if (this.config.active_id === id) {
        this.scrollActiveTabIntoView(id);
        return;
      }
      this.config.active_id = id;
      this.copiedTip = false;
      this.logsCopied = false;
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
        requestAnimationFrame(() => {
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
      const baseName = (src.name || "").trim() || this.t("untitled");
      const cloned = {
        id: `tunnel-${Date.now()}-${Math.floor(Math.random() * 1000)}`,
        name: `${baseName}${this.t("copySuffix")}`,
        listenAddr: src.listenAddr,
        listenPort: nextPort,
        protocol: src.protocol,
        proxy_user: src.proxy_user || "",
        proxy_pass: src.proxy_pass || "",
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
      this.clearFinishedHopProbes();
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
        language: this.lang,
        theme: this.config.theme === "light" || this.config.theme === "dark" ? this.config.theme : "",
        close_action: this.config.close_action === "tray" || this.config.close_action === "quit" ? this.config.close_action : "",
        active_id: this.config.active_id,
        saved_hosts: (this.config.saved_hosts || []).map((sh, i) => ({
          id: sh.id || `host-${i + 1}`,
          alias: (sh.alias || "").trim(),
          host: (sh.host || "").trim(),
          port: Math.max(1, Math.min(65535, parseInt(sh.port, 10) || 22)),
          user: (sh.user || "root").trim() || "root",
          auth_type: sh.auth_type === "key" ? "key" : "password",
          password: sh.password || "",
          key_path: (sh.key_path || "").trim(),
          passphrase: sh.passphrase || "",
        })),
        tunnels: this.config.tunnels.map((t, tIdx) => ({
          id: t.id || `tunnel-${tIdx + 1}`,
          name: (t.name || "").trim(),
          listenAddr: t.listenAddr === "0.0.0.0" ? "0.0.0.0" : "127.0.0.1",
          listenPort: Math.max(1, Math.min(65535, parseInt(t.listenPort, 10) || 10808)),
          protocol: t.protocol || "socks5",
          proxy_user: (t.proxy_user || "").trim(),
          proxy_pass: t.proxy_pass || "",
          hops: t.hops.map((h, i) => ({
            id: h.id || `hop-${tIdx + 1}-${i + 1}`,
            saved_host_id: (h.saved_host_id || "").trim(),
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
        console.error("Auto-save failed:", err);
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
      const hops = this.activeTunnel && this.activeTunnel.hops;
      if (this.isLocked || !hops || index < 0 || index >= hops.length) return;
      // 存在多级跳板时锁定上级跳板删除按钮，仅允许删除最后一级；仅剩 1 个跳板时重置为空白跳板
      if (hops.length > 1 && index < hops.length - 1) return;

      const removed = hops[index];
      if (removed && removed.id) {
        this.clearHopProbe(removed.id);
        if (this.pwdVisible && this.pwdVisible[removed.id]) {
          const nextVis = { ...this.pwdVisible };
          delete nextVis[removed.id];
          this.pwdVisible = nextVis;
        }
      }
      if (this.hostPickerHopIndex === index) {
        this.closeHostPicker();
      } else if (this.hostPickerHopIndex !== null && this.hostPickerHopIndex > index) {
        this.hostPickerHopIndex--;
      }
      if (this.aliasModalHopIndex === index) {
        this.aliasModalHopIndex = null;
      } else if (this.aliasModalHopIndex !== null && this.aliasModalHopIndex > index) {
        this.aliasModalHopIndex--;
      }

      if (hops.length === 1) {
        hops.splice(0, 1, this.createEmptyHop(1));
      } else {
        hops.splice(index, 1);
      }
      this.scheduleSave();
    },

    moveHop(index, delta) {
      if (this.isLocked) return;
      const hops = this.activeTunnel.hops;
      const target = index + delta;
      if (target < 0 || target >= hops.length) return;
      this.clearFinishedHopProbes();
      const copy = [...hops];
      const [item] = copy.splice(index, 1);
      copy.splice(target, 0, item);
      this.activeTunnel.hops = copy;
      this.scheduleSave();
    },

    getHopProbe(hopId) {
      return (hopId && this.hopProbes[hopId]) || null;
    },

    isHopProbing(hopId) {
      const p = this.getHopProbe(hopId);
      return !!(p && p.status === "probing");
    },

    clearHopProbe(hopId) {
      if (!hopId || !this.hopProbes[hopId]) return;
      if (this.hopProbes[hopId].timer) {
        clearTimeout(this.hopProbes[hopId].timer);
      }
      const next = { ...this.hopProbes };
      delete next[hopId];
      this.hopProbes = next;
    },

    clearFinishedHopProbes() {
      let changed = false;
      const next = { ...this.hopProbes };
      for (const [id, item] of Object.entries(next)) {
        if (item && item.status !== "probing") {
          if (item.timer) clearTimeout(item.timer);
          delete next[id];
          changed = true;
        }
      }
      if (changed) {
        this.hopProbes = next;
      }
    },

    clearAllHopProbes() {
      for (const item of Object.values(this.hopProbes)) {
        if (item && item.timer) clearTimeout(item.timer);
      }
      this.hopProbes = {};
    },

    async probeHop(idx) {
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.TestHopConnectivity) return;
      const hops = this.activeTunnel && this.activeTunnel.hops;
      if (!hops || idx < 0 || idx >= hops.length) return;
      const targetHop = hops[idx];
      if (!targetHop || !targetHop.id) return;
      if (this.isHopProbing(targetHop.id)) return;

      for (let i = 0; i <= idx; i++) {
        if (!(hops[i].host || "").trim()) {
          const msg = `Hop #${i + 1} host address is required.`;
          this.clearHopProbe(targetHop.id);
          this.hopProbes = {
            ...this.hopProbes,
            [targetHop.id]: { status: "error", latencyMs: -1, errorMsg: msg, timer: null },
          };
          this.showStatusNotice(msg, 4500);
          return;
        }
      }

      this.clearHopProbe(targetHop.id);
      this.hopProbes = {
        ...this.hopProbes,
        [targetHop.id]: { status: "probing", latencyMs: -1, errorMsg: "", timer: null },
      };

      const payloadHops = hops.slice(0, idx + 1).map((h, i) => ({
        id: h.id || `hop-probe-${i + 1}`,
        saved_host_id: (h.saved_host_id || "").trim(),
        host: (h.host || "").trim(),
        port: Math.max(1, Math.min(65535, parseInt(h.port, 10) || 22)),
        username: (h.username || "root").trim() || "root",
        authType: h.authType === "key" ? "key" : "password",
        password: h.password || "",
        keyPath: (h.keyPath || "").trim(),
        passphrase: h.passphrase || "",
      }));

      try {
        const res = await window.go.main.App.TestHopConnectivity(payloadHops, idx);
        const stillExists = (this.activeTunnel && this.activeTunnel.hops || []).some((h) => h.id === targetHop.id);
        if (!stillExists) {
          this.clearHopProbe(targetHop.id);
          return;
        }
        if (res && res.success) {
          const latencyMs = typeof res.latency_ms === "number" ? res.latency_ms : 0;
          const timer = setTimeout(() => {
            this.clearHopProbe(targetHop.id);
          }, 5000);
          this.hopProbes = {
            ...this.hopProbes,
            [targetHop.id]: { status: "success", latencyMs, errorMsg: "", timer },
          };
        } else {
          const errorMsg = (res && res.error_msg) || "Probe failed.";
          this.hopProbes = {
            ...this.hopProbes,
            [targetHop.id]: { status: "error", latencyMs: -1, errorMsg, timer: null },
          };
          this.showStatusNotice(errorMsg, 5000);
          if (res && res.host_key_mismatch && res.host_key_mismatch.token) {
            this.enqueueHostKeyMismatch(res.host_key_mismatch, {
              type: "probe",
              tunnelId: this.activeTunnel.id,
              hopIndex: idx,
            });
          }
        }
      } catch (err) {
        const errorMsg = String(err || "Probe failed.");
        this.hopProbes = {
          ...this.hopProbes,
          [targetHop.id]: { status: "error", latencyMs: -1, errorMsg, timer: null },
        };
        this.showStatusNotice(errorMsg, 5000);
      }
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
        console.error("Failed to select private key file:", err);
      }
    },

    findSavedHost(id) {
      if (!id) return null;
      return (this.config.saved_hosts || []).find((sh) => sh.id === id) || null;
    },

    getHopSavedAlias(hop) {
      const sh = this.findSavedHost(hop && hop.saved_host_id);
      return sh && sh.alias ? sh.alias.trim() : "";
    },

    formatHopEndpoint(hop) {
      if (!hop || !(hop.host || "").trim()) return "";
      return `${(hop.username || "root").trim() || "root"}@${hop.host.trim()}:${Number(hop.port) || 22}`;
    },

    formatSavedHostEndpoint(sh) {
      if (!sh || !(sh.host || "").trim()) return "";
      return `${(sh.user || "root").trim() || "root"}@${sh.host.trim()}:${Number(sh.port) || 22}`;
    },

    countSavedHostLinks(hostID) {
      if (!hostID) return 0;
      let count = 0;
      for (const tun of this.config.tunnels || []) {
        for (const h of tun.hops || []) {
          if (h.saved_host_id === hostID) count++;
        }
      }
      return count;
    },

    openHostManager() {
      this.settingsOpen = false;
      this.closeHostPicker();
      this.hostManagerSearch = "";
      this.hostManagerEditingId = null;
      this.hostManagerForm = null;
      this.hostManagerError = "";
      this.hostManagerOpen = true;
    },

    closeHostManager() {
      this.hostManagerOpen = false;
      this.hostManagerEditingId = null;
      this.hostManagerForm = null;
      this.hostManagerError = "";
    },

    get filteredManagerHosts() {
      const list = this.config.saved_hosts || [];
      const q = (this.hostManagerSearch || "").trim().toLowerCase();
      if (!q) return list;
      return list.filter((sh) =>
        (sh.alias || "").toLowerCase().includes(q) ||
        (sh.host || "").toLowerCase().includes(q) ||
        (sh.user || "").toLowerCase().includes(q)
      );
    },

    startNewManagedHost() {
      this.hostManagerError = "";
      this.hostManagerEditingId = "__new__";
      this.hostManagerForm = {
        id: "",
        alias: "",
        host: "",
        port: 22,
        user: "root",
        auth_type: "password",
        password: "",
        key_path: "",
        passphrase: "",
      };
      this.$nextTick(() => {
        const el = document.querySelector("[data-mgr-alias-input]");
        if (el) el.focus();
      });
    },

    startEditManagedHost(sh) {
      if (!sh) return;
      this.hostManagerError = "";
      this.hostManagerEditingId = sh.id;
      this.hostManagerForm = {
        id: sh.id,
        alias: sh.alias || "",
        host: sh.host || "",
        port: Number(sh.port) || 22,
        user: sh.user || "root",
        auth_type: sh.auth_type === "key" ? "key" : "password",
        password: sh.password || "",
        key_path: sh.key_path || "",
        passphrase: sh.passphrase || "",
      };
      this.$nextTick(() => {
        const el = document.querySelector("[data-mgr-alias-input]");
        if (el) el.focus();
      });
    },

    cancelEditManagedHost() {
      this.hostManagerEditingId = null;
      this.hostManagerForm = null;
      this.hostManagerError = "";
    },

    async browseManagedHostKey() {
      if (!this.hostManagerForm) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.SelectPrivateKeyFile) return;
      try {
        const path = await window.go.main.App.SelectPrivateKeyFile();
        if (path) {
          this.hostManagerForm.key_path = path;
        }
      } catch (err) {
        console.error("Failed to select private key file:", err);
      }
    },

    async saveManagedHost() {
      if (!this.hostManagerForm) return;
      const f = this.hostManagerForm;
      const host = (f.host || "").trim();
      if (!host) {
        this.hostManagerError = this.t("fillHostFirst");
        return;
      }
      const user = (f.user || "root").trim() || "root";
      const port = Math.max(1, Math.min(65535, parseInt(f.port, 10) || 22));
      const alias = (f.alias || "").trim() || `${user}@${host}:${port}`;
      const isNew = this.hostManagerEditingId === "__new__" || !f.id;
      const hostID = isNew ? `host-${Date.now()}-${Math.floor(Math.random() * 1000)}` : f.id;

      const nodeObj = {
        id: hostID,
        alias,
        host,
        port,
        user,
        auth_type: f.auth_type === "key" ? "key" : "password",
        password: f.password || "",
        key_path: (f.key_path || "").trim(),
        passphrase: f.passphrase || "",
      };

      await this.syncSavedHostAcrossTunnels(nodeObj, isNew);
      this.hostManagerEditingId = null;
      this.hostManagerForm = null;
      this.hostManagerError = "";
    },

    isHopLinked(hop) {
      return !!(hop && hop.saved_host_id && this.findSavedHost(hop.saved_host_id));
    },

    isHopModifiedFromSavedHost(hop) {
      if (!hop || !hop.saved_host_id) return false;
      const sh = this.findSavedHost(hop.saved_host_id);
      if (!sh) return false;
      return (
        (hop.host || "").trim() !== (sh.host || "").trim() ||
        (Number(hop.port) || 22) !== (Number(sh.port) || 22) ||
        ((hop.username || "root").trim() || "root") !== ((sh.user || "root").trim() || "root") ||
        (hop.authType === "key" ? "key" : "password") !== (sh.auth_type === "key" ? "key" : "password") ||
        (hop.password || "") !== (sh.password || "") ||
        (hop.keyPath || "").trim() !== (sh.key_path || "").trim() ||
        (hop.passphrase || "") !== (sh.passphrase || "")
      );
    },

    openHostPicker(event, idx) {
      if (this.isLocked) return;
      if (this.hostPickerHopIndex === idx) {
        this.closeHostPicker();
        return;
      }
      this.aliasModalHopIndex = null;
      this.hostSearch = "";
      this.hostPickerHopIndex = idx;

      const btn = event && event.currentTarget;
      if (btn) {
        const rect = btn.getBoundingClientRect();
        const panelW = 248;
        const left = Math.max(8, Math.min(window.innerWidth - panelW - 8, rect.right - panelW));
        const spaceBelow = window.innerHeight - rect.bottom;
        if (spaceBelow < 220 && rect.top > 200) {
          const bottom = Math.max(8, window.innerHeight - rect.top + 4);
          this.hostPickerStyle = `left: ${left}px; bottom: ${bottom}px; width: ${panelW}px;`;
        } else {
          const top = Math.min(window.innerHeight - 230, rect.bottom + 4);
          this.hostPickerStyle = `left: ${left}px; top: ${top}px; width: ${panelW}px;`;
        }
      }
      this.$nextTick(() => {
        if (this.$refs.hostSearchInput) {
          this.$refs.hostSearchInput.focus();
        }
      });
    },

    closeHostPicker() {
      this.hostPickerHopIndex = null;
      this.hostSearch = "";
    },

    get filteredSavedHosts() {
      const list = this.config.saved_hosts || [];
      const q = (this.hostSearch || "").trim().toLowerCase();
      if (!q) return list;
      return list.filter((sh) =>
        (sh.alias || "").toLowerCase().includes(q) ||
        (sh.host || "").toLowerCase().includes(q) ||
        (sh.user || "").toLowerCase().includes(q)
      );
    },

    applySavedHost(sh) {
      if (this.isLocked || this.hostPickerHopIndex === null) return;
      const hop = this.activeTunnel.hops[this.hostPickerHopIndex];
      if (!hop || !sh) return;
      hop.saved_host_id = sh.id;
      hop.host = sh.host || "";
      hop.port = Number(sh.port) || 22;
      hop.username = sh.user || "root";
      hop.authType = sh.auth_type === "key" ? "key" : "password";
      hop.password = sh.password || "";
      hop.keyPath = sh.key_path || "";
      hop.passphrase = sh.passphrase || "";
      this.closeHostPicker();
      this.scheduleSave();
    },

    async deleteSavedHost(hostID) {
      if (!hostID) return;
      this.config.saved_hosts = (this.config.saved_hosts || []).filter((sh) => sh.id !== hostID);
      for (const tun of this.config.tunnels) {
        for (const hop of tun.hops) {
          if (hop.saved_host_id === hostID) {
            hop.saved_host_id = "";
          }
        }
      }
      await this.persistConfig();
      this.showStatusNotice("Removed saved node from library.");
    },

    async handleFavoriteAction(idx) {
      if (this.isLocked) return;
      const hop = this.activeTunnel.hops[idx];
      if (!hop) return;
      if (!(hop.host || "").trim()) {
        this.showStatusNotice("Enter host IP or domain before saving.");
        return;
      }

      // 若已绑定且连接参数有改动，直接点击同步更新所有关联跳板
      if (this.isHopModifiedFromSavedHost(hop)) {
        const existing = this.findSavedHost(hop.saved_host_id);
        await this.syncSavedHostAcrossTunnels({
          id: existing.id,
          alias: existing.alias || `${(hop.username || "root").trim() || "root"}@${hop.host.trim()}:${Number(hop.port) || 22}`,
          host: (hop.host || "").trim(),
          port: Math.max(1, Math.min(65535, parseInt(hop.port, 10) || 22)),
          user: (hop.username || "root").trim() || "root",
          auth_type: hop.authType === "key" ? "key" : "password",
          password: hop.password || "",
          key_path: (hop.keyPath || "").trim(),
          passphrase: hop.passphrase || "",
        });
        return;
      }

      if (this.aliasModalHopIndex === idx) {
        this.aliasModalHopIndex = null;
        return;
      }
      this.closeHostPicker();
      const existing = this.findSavedHost(hop.saved_host_id);
      const user = (hop.username || "root").trim() || "root";
      const port = Number(hop.port) || 22;
      this.aliasInput = existing ? existing.alias : `${user}@${(hop.host || "").trim()}:${port}`;
      this.aliasModalHopIndex = idx;
      this.$nextTick(() => {
        const inputs = document.querySelectorAll("[data-alias-input]");
        for (const el of inputs) {
          if (el.offsetParent !== null) {
            el.focus();
            el.select();
            break;
          }
        }
      });
    },

    async confirmSaveHost(asNew = false) {
      if (this.aliasModalHopIndex === null) return;
      const hop = this.activeTunnel.hops[this.aliasModalHopIndex];
      if (!hop) return;
      if (!(hop.host || "").trim()) {
        this.showStatusNotice("Enter host IP or domain before saving.");
        return;
      }

      const user = (hop.username || "root").trim() || "root";
      const port = Math.max(1, Math.min(65535, parseInt(hop.port, 10) || 22));
      const host = (hop.host || "").trim();
      const alias = (this.aliasInput || "").trim() || `${user}@${host}:${port}`;

      const isUpdatingExisting = !asNew && hop.saved_host_id && this.findSavedHost(hop.saved_host_id);
      const hostID = isUpdatingExisting ? hop.saved_host_id : `host-${Date.now()}-${Math.floor(Math.random() * 1000)}`;
      hop.saved_host_id = hostID;

      const nodeObj = {
        id: hostID,
        alias,
        host,
        port,
        user,
        auth_type: hop.authType === "key" ? "key" : "password",
        password: hop.password || "",
        key_path: (hop.keyPath || "").trim(),
        passphrase: hop.passphrase || "",
      };

      this.aliasModalHopIndex = null;
      await this.syncSavedHostAcrossTunnels(nodeObj, !isUpdatingExisting);
    },

    async syncSavedHostAcrossTunnels(nodeObj, isNewlyAdded = false) {
      const list = [...(this.config.saved_hosts || [])];
      const idx = list.findIndex((sh) => sh.id === nodeObj.id);
      if (idx >= 0) {
        list[idx] = nodeObj;
      } else {
        list.push(nodeObj);
      }
      this.config.saved_hosts = list;

      let syncedCount = 0;
      for (const tun of this.config.tunnels) {
        for (const h of tun.hops) {
          if (h.saved_host_id === nodeObj.id) {
            h.host = nodeObj.host;
            h.port = nodeObj.port;
            h.username = nodeObj.user;
            h.authType = nodeObj.auth_type;
            h.password = nodeObj.password;
            h.keyPath = nodeObj.key_path;
            h.passphrase = nodeObj.passphrase;
            syncedCount++;
          }
        }
      }

      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();

      if (isNewlyAdded) {
        this.showStatusNotice("Saved node to library.");
      } else if (syncedCount > 0) {
        this.showStatusNotice(`Synced ${syncedCount} linked hop(s).`);
      } else {
        this.showStatusNotice("Saved node updated.");
      }
    },

    async exportActiveTunnel() {
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ExportTunnel) return;
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();
      try {
        await window.go.main.App.ExportTunnel(this.activeTunnel.id);
        this.showStatusNotice("Exported sanitized tunnel config.");
      } catch (err) {
        const msg = String(err || "");
        if (msg.includes("cancelled")) return;
        this.showStatusNotice(`Export failed: ${msg}`, 4500);
      }
    },

    async importTunnelConfig() {
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ImportTunnel) return;
      try {
        const imported = await window.go.main.App.ImportTunnel();
        if (!imported) return;
        const [cfg, gs] = await Promise.all([
          window.go.main.App.GetConfig(),
          window.go.main.App.GetAllStatus(),
        ]);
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
        const hasPwdAuth = Array.isArray(imported.hops) && imported.hops.some((h) => h.authType !== "key");
        this.showStatusNotice(
          hasPwdAuth
            ? "Tunnel imported (passwords cleared for security; refill before starting)."
            : "Tunnel imported.",
          5000
        );
      } catch (err) {
        this.showStatusNotice(`Import failed: ${err}`, 4500);
      }
    },

    async exportAllConfig() {
      this.settingsOpen = false;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ExportAllConfig) return;
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();
      try {
        await window.go.main.App.ExportAllConfig();
        this.showStatusNotice("Exported all config (passwords and key paths stripped).");
      } catch (err) {
        const msg = String(err || "");
        if (msg.includes("cancelled")) return;
        this.showStatusNotice(`Export all failed: ${msg}`, 4500);
      }
    },

    async importAllConfig() {
      this.settingsOpen = false;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.PrepareImportAll) return;
      try {
        const preview = await window.go.main.App.PrepareImportAll();
        if (!preview) return;
        this.tunnelMenuOpen = false;
        this.closeHostPicker();
        this.aliasModalHopIndex = null;
        this.importAllPreview = preview;
        this.importAllError = "";
        this.importAllBusy = false;
        this.importAllModalOpen = true;
      } catch (err) {
        this.showStatusNotice(`Import all failed: ${err}`, 4500);
      }
    },

    cancelImportAllModal() {
      if (this.importAllBusy) return;
      this.importAllModalOpen = false;
      this.importAllPreview = null;
      this.importAllError = "";
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.CancelImportAll) {
        window.go.main.App.CancelImportAll().catch(() => {});
      }
    },

    async confirmImportAll(mode) {
      if (this.importAllBusy || !this.importAllPreview) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ConfirmImportAll) return;

      this.importAllBusy = true;
      this.importAllError = "";
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      try {
        await this.persistConfig();
        const nextCfg = await window.go.main.App.ConfirmImportAll(mode);
        const gs = await window.go.main.App.GetAllStatus();

        this.closeHostPicker();
        this.aliasModalHopIndex = null;
        this.clearAllHopProbes();
        this.copiedTip = false;
        this.logsCopied = false;
        if (mode === "overwrite") {
          this.bindReportModal = null;
          this.bindReportQueue = [];
          this.tunnelStatuses = {};
        }

        if (nextCfg) {
          this.suppressAutoSave = true;
          this.config = this.normalizeClientConfig(nextCfg);
          this.$nextTick(() => {
            this.suppressAutoSave = false;
            this.scrollActiveTabIntoView(this.config.active_id);
          });
        }
        if (gs) {
          this.applyGlobalStatus(gs);
        }

        const counts = `${this.importAllPreview.tunnel_count} tunnel(s), ${this.importAllPreview.saved_host_count} saved host(s)`;
        this.importAllModalOpen = false;
        this.importAllPreview = null;
        this.showStatusNotice(
          mode === "overwrite"
            ? `Overwrote config (${counts}). Passwords and key paths cleared for security.`
            : `Merged config (+${counts}). Passwords and key paths cleared for security.`,
          5000
        );
      } catch (err) {
        this.importAllError = String(err || "Import failed");
      } finally {
        this.importAllBusy = false;
      }
    },

    async toggleTunnel() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      const tid = this.activeTunnel.id;
      this.clearLocalDropped(tid);

      if (this.isConnected || this.isConnecting) {
        const snap = await window.go.main.App.DisconnectTunnel(tid);
        if (snap) this.applyTunnelStatus(snap);
        return;
      }

      await this.connectTunnelById(tid);
    },

    async connectTunnelById(tid) {
      if (!tid || !window.go || !window.go.main || !window.go.main.App) return;
      this.clearLocalDropped(tid);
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
      (this.config.tunnels || []).forEach((t) => this.clearLocalDropped(t.id));
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      const gs = await window.go.main.App.ConnectAll(this.buildPayload());
      if (gs) this.applyGlobalStatus(gs);
    },

    async disconnectAllTunnels() {
      if (!window.go || !window.go.main || !window.go.main.App) return;
      (this.config.tunnels || []).forEach((t) => this.clearLocalDropped(t.id));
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
        console.error("Failed to copy endpoint:", err);
      }
    },

    handleFooterDetailClick() {
      const sel = window.getSelection && window.getSelection();
      if (sel && sel.toString().length > 0) {
        return;
      }
      this.toggleLogs();
    },

    async copyLogs() {
      const list = (this.activeStatus && this.activeStatus.logs) || [];
      if (list.length === 0) return;
      const text = list.map((item) => `${item.time} ${item.message}`).join("\n");
      try {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          await navigator.clipboard.writeText(text);
        } else {
          const ta = document.createElement("textarea");
          ta.value = text;
          ta.style.position = "fixed";
          ta.style.opacity = "0";
          document.body.appendChild(ta);
          ta.select();
          document.execCommand("copy");
          document.body.removeChild(ta);
        }
        this.logsCopied = true;
        setTimeout(() => {
          this.logsCopied = false;
        }, 1600);
      } catch (err) {
        console.error("Failed to copy logs:", err);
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
          this.showStatusNotice("Already on the latest version.");
        }
      } catch (err) {
        if (manual) {
          this.showStatusNotice("Update check failed. Please try again later.");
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
      this.updateStageText = this.t("stage_downloading");
      try {
        await window.go.main.App.ApplyUpdate((this.updateInfo && this.updateInfo.download_url) || "");
        this.updateApplying = false;
        this.updateModalOpen = false;
      } catch (err) {
        this.updateApplying = false;
        this.updateError = String(err || this.t("updateFailed"));
      }
    },

    enqueueBindReport(report) {
      if (!report || (report.status !== "failed" && report.status !== "partial")) {
        return;
      }
      const normalized = {
        tunnel_id: report.tunnel_id || "",
        tunnel_name: report.tunnel_name || report.tunnel_id || "",
        listen_addr: report.listen_addr || "127.0.0.1",
        listen_port: Number(report.listen_port) || 10808,
        status: report.status,
        succeeded: Array.isArray(report.succeeded) ? report.succeeded : [],
        failed: Array.isArray(report.failed) ? report.failed : [],
      };
      if (!this.bindReportModal) {
        this.bindReportModal = normalized;
      } else {
        this.bindReportQueue.push(normalized);
      }
    },

    closeBindReportModal() {
      if (this.bindReportQueue.length > 0) {
        this.bindReportModal = this.bindReportQueue.shift();
      } else {
        this.bindReportModal = null;
      }
    },

    enqueueHostKeyMismatch(info, retry) {
      if (!info || !info.token) return;
      if (this.seenHostKeyTokens[info.token]) return;
      this.seenHostKeyTokens = { ...this.seenHostKeyTokens, [info.token]: true };

      const item = { info, retry: retry || null };
      if (!this.hostKeyModal) {
        this.hostKeyModal = item;
        this.hostKeyError = "";
      } else {
        this.hostKeyQueue.push(item);
      }
    },

    closeHostKeyModal() {
      if (this.hostKeyBusy) return;
      this.hostKeyError = "";
      if (this.hostKeyQueue.length > 0) {
        this.hostKeyModal = this.hostKeyQueue.shift();
      } else {
        this.hostKeyModal = null;
      }
    },

    async resolveHostKeyMismatch(mode) {
      if (this.hostKeyBusy || !this.hostKeyModal || !this.hostKeyModal.info) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ResolveHostKeyMismatch) return;

      const current = this.hostKeyModal;
      const token = current.info.token;
      const hostLabel = current.info.host || "";
      this.hostKeyBusy = true;
      this.hostKeyError = "";
      try {
        await window.go.main.App.ResolveHostKeyMismatch(token, mode);
        this.hostKeyBusy = false;
        this.closeHostKeyModal();
        this.showStatusNotice(
          mode === "replace"
            ? `Replaced SSH host key for ${hostLabel}. Retrying...`
            : `Trusted additional SSH host key for ${hostLabel}. Retrying...`,
          4500
        );
        const retry = current.retry;
        if (retry && retry.type === "connect" && retry.tunnelId) {
          this.connectTunnelById(retry.tunnelId);
        } else if (retry && retry.type === "probe" && this.activeTunnel && this.activeTunnel.id === retry.tunnelId) {
          this.probeHop(retry.hopIndex);
        }
      } catch (err) {
        this.hostKeyError = String(err || "Failed to update known_hosts");
        this.hostKeyBusy = false;
      }
    },

    get filteredKnownHosts() {
      const list = Array.isArray(this.knownHosts) ? this.knownHosts : [];
      const q = (this.knownHostsSearch || "").trim().toLowerCase();
      if (!q) return list;
      return list.filter((item) => {
        const hay = `${item.host || ""} ${item.key_type || ""} ${item.fingerprint || ""}`.toLowerCase();
        return hay.includes(q);
      });
    },

    async openKnownHostsManager() {
      this.settingsOpen = false;
      this.tunnelMenuOpen = false;
      this.closeHostPicker();
      this.knownHostsSearch = "";
      this.knownHostsError = "";
      this.knownHostsOpen = true;
      await this.refreshKnownHosts();
    },

    closeKnownHostsManager() {
      this.knownHostsOpen = false;
      this.knownHostsSearch = "";
      this.knownHostsError = "";
    },

    async refreshKnownHosts() {
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.ListKnownHosts) return;
      this.knownHostsLoading = true;
      this.knownHostsError = "";
      try {
        const list = await window.go.main.App.ListKnownHosts();
        this.knownHosts = Array.isArray(list) ? list : [];
      } catch (err) {
        this.knownHostsError = String(err || this.t("knownHostsLoadError"));
      } finally {
        this.knownHostsLoading = false;
      }
    },

    async deleteKnownHostEntry(entry) {
      if (!entry || !entry.host) return;
      if (!window.go || !window.go.main || !window.go.main.App || !window.go.main.App.DeleteKnownHost) return;
      this.knownHostsError = "";
      try {
        await window.go.main.App.DeleteKnownHost(entry.host, entry.fingerprint || "");
        await this.refreshKnownHosts();
        this.showStatusNotice(`Removed known_hosts entry for ${entry.host}.`, 3500);
      } catch (err) {
        this.knownHostsError = String(err || "Failed to delete known_hosts entry");
      }
    },

    formatBindReason(item) {
      if (!item) return "";
      if (item.reason_code && item.reason_code !== "other") {
        const key = `bindReason_${item.reason_code}`;
        const translated = this.t(key);
        if (translated !== key) {
          return translated;
        }
      }
      return item.reason || "";
    },

    openCloseConfirmModal() {
      this.settingsOpen = false;
      this.tunnelMenuOpen = false;
      this.closeHostPicker();
      this.closeConfirmModalOpen = true;
    },

    cancelCloseConfirmModal() {
      this.closeConfirmModalOpen = false;
    },

    async confirmCloseChoice(action) {
      const next = action === "tray" ? "tray" : "quit";
      this.config.close_action = next;
      this.closeConfirmModalOpen = false;
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
      }
      await this.persistConfig();

      if (next === "tray") {
        if (window.go && window.go.main && window.go.main.App && window.go.main.App.HideToTray) {
          window.go.main.App.HideToTray().catch(() => {});
          return;
        }
        if (window.runtime && window.runtime.WindowHide) {
          window.runtime.WindowHide();
        }
        return;
      }

      if (window.go && window.go.main && window.go.main.App && window.go.main.App.QuitApp) {
        window.go.main.App.QuitApp().catch(() => {});
        return;
      }
      if (window.runtime && window.runtime.Quit) {
        window.runtime.Quit();
      }
    },

    applyMaximizedState(maximized) {
      this.isMaximized = !!maximized;
      if (window.wails && window.wails.flags) {
        window.wails.flags.enableResize = !this.isMaximized;
        if (this.isMaximized) {
          window.wails.flags.resizeEdge = undefined;
          document.documentElement.style.cursor = "";
        }
      }
    },

    bindWindowResizeListener() {
      window.addEventListener("resize", () => {
        if (this.windowStateSyncTimer) {
          clearTimeout(this.windowStateSyncTimer);
        }
        this.windowStateSyncTimer = setTimeout(async () => {
          this.windowStateSyncTimer = null;
          if (window.go && window.go.main && window.go.main.App && window.go.main.App.SyncWindowState) {
            try {
              const isMax = await window.go.main.App.SyncWindowState();
              this.applyMaximizedState(!!isMax);
            } catch (_) {}
          }
        }, 500);
      });
    },

    async toggleMaximiseWindow() {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.ToggleMaximiseWindow) {
        try {
          const isMax = await window.go.main.App.ToggleMaximiseWindow();
          this.applyMaximizedState(!!isMax);
        } catch (err) {
          console.error("Failed to toggle maximize:", err);
        }
        return;
      }
      if (window.runtime && window.runtime.WindowToggleMaximise) {
        window.runtime.WindowToggleMaximise();
      }
    },

    handleHeaderDblClick(event) {
      const target = event && event.target;
      if (target && target.closest && target.closest("button, a, input, select, textarea, [data-no-dblclick]")) {
        return;
      }
      this.toggleMaximiseWindow();
    },

    minimiseWindow() {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.MinimiseWindow) {
        window.go.main.App.MinimiseWindow().catch(() => {});
        return;
      }
      if (window.runtime && window.runtime.WindowMinimise) {
        window.runtime.WindowMinimise();
      }
    },

    async quitWindow() {
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
        this.saveTimer = null;
        await this.persistConfig();
      }
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.RequestClose) {
        window.go.main.App.RequestClose().catch(() => {});
        return;
      }
      if (window.runtime && window.runtime.Quit) {
        window.runtime.Quit();
      }
    },
  }));
});
