<div align="center">

<img src="./docs/assets/hero-banner-zh-CN.svg" alt="EngineX OS 5.3.0.5" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-30363d?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-00e676?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="繁體中文"></a>

<br>

**[核心功能](#features)** · **[下载与安装](#install)** · **[实机画面](#gallery)** · **[性能对比](#benchmarks)** · **[赞赏支持](#sponsor)**

**在线使用文档**：<https://enginexdj.com> · **路线图**：<https://enginexdj.com/#roadmap>

</div>

<br>

**EngineX OS 5.3.0.5** 是基于官方 Engine OS 5.3.0+ 构建的定制系统，支持天龙 Denon DJ、Numark 与 Rane 共 16 款独立设备：

| 世代 | 架构 | 机型（板号） |
| :--- | :--- | :--- |
| 一代机，8 款 | 32 位（ARM） | `SC5000 Prime`（JP07）· `SC5000M Prime`（JP08）· `PRIME GO`（JP11）· `SC6000 Prime`（JP13）· `SC6000M Prime`（JP14）· `PRIME 4`（JC11）· `PRIME 2`（JC16）· `Mixstream Pro`（NH08） |
| 二代机，6 款 | 32 位（ARM） | `PRIME 4+`（JC11S）· `PRIME GO+`（JP11S）· `SC LIVE 2`（JP20）· `SC LIVE 4`（JP21）· `Mixstream Pro Go`（NH10）· `Mixstream Pro+`（NH08S） |
| 二代机，2 款 | 64 位（ARM64） | `PRIME 4 G2`（JP24）· `Rane SYSTEM ONE`（RMZ2） |

16 款机型统一使用 `*-Update.img` 升级包。一代机直接用 U 盘刷入；二代机首次连接电脑运行一次 `EngineX-Installer` 解锁 `.img` 升级链，之后同样用 U 盘或屏幕在线更新（见[如何安装与升级](#install)）。

---

<a id="features"></a>

## 核心功能

- **4 轨 Stems 分轨**：在本地、rekordbox 文件夹或流媒体曲目上向左滑即可拆出人声、旋律、贝斯、鼓组四轨并归入 `Stems` 列表（对流媒体曲目拆分轨优先使用空闲碟机，不覆盖已预备曲目）。可通过打击垫或通道 EQ 旋钮（`配置 → 播放 → 分轨 EQ 模式` 或 `Shift + Cue`）控制，支持本机频谱分轨（基础音质）或局域网电脑运行 `htdemucs` 高音质分轨（`PRIME 4 G2` 与 `SYSTEM ONE` 在本地与流媒体曲目上均使用官方 Stems Pro 并开启 `分轨 EQ 模式`）。
- **7 大流媒体音源与 WebDAV/NAS**：音源菜单内置 TIDAL、网易云音乐、Spotify、Deezer、SoundCloud、Beatport 与 `Apple Music (EngineX)`（保留原厂 `Apple Music`），支持手机扫码登录、FLAC / 320 kbps 音质切换（`设置 → 服务 → 流媒体音质`）、分平台缓存、跨音源搜索 `配置 → 曲库 → OmniSource（在流媒体中显示 U 盘/SD）` 与全机型歌单排序按钮。`设置 → 服务 → 云端` 管理多组 `WebDAV` 与 `NAS` 服务器（各自独立列于 `来源` 并跨 Engine Link 共享），`设置 → 设备 → 从另一台设备复制登录信息` 可凭 `设备代码` 在碟机间复制登录与服务器。
- **Rekordbox U 盘直读与 Pro DJ Link**：直读 rekordbox 5/6/7 U 盘（`FAT32`、`exFAT`、`NTFS` 与 Mac `HFS+` 读写；不支持 `APFS`），插盘即显示 `Device Library` 歌单并在播放期间后台完成 `OneLibrary` 导入，封面原位直读不拷贝，支持 Hot Cue / Memory Cue / Loop 自动写回、`曲目信息` 编辑 `Genre` / `Label` / `Comment`、`三个文件夹` 各目录顶部显示 `Stems` 行，以及 `配置 → 曲库 → rekordbox 曲库视图`（`三个文件夹` / `合并曲库` / `Device Library` / `OneLibrary`）。`设置 → 服务 → Pro DJ Link` 支持与 CDJ 及电脑 rekordbox 7（`Export` 开 `LINK`）互联、按需加载拍线与 Cue、共享 USB/SD、交接 `MASTER` 并在影子轨或一体机 `线路输入` 通道显示波形。
- **联机视图、波形与四语界面**：`布局 → ENGINEX 视图预设 → 显示联机碟机`（`关 / 开`）控制独立播放机是否显示联机波形（开启后通过 `布局 → 演出布局 → 波形` 的 `2 条波形` / `4 条波形` 免重启在双碟机配对与 4 轨间切换，配 `显示一体机` / `共享碟轨`），4 轨一体机使用 `联机视图`（`原厂 / 线路输入`）。提供 `视图 1`–`视图 5`、`界面缩放`、`热标拍数倒数`、`双栏浏览`（显示 `流派`，或当前排序的 `年份`/`添加日期`/`备注`）、`节拍跳跃打击垫`（独立播放机 `Shift + LOOP`，默认关闭）、`Denon` / `RGB` / `3-Band` 波形（`配置 → 显示 → 波形样式`）与四语切换（`设置 → 设备 → 语言`）。
- **音频、拔盘保护与 Web 控制台**：内置 `配置 → 安全 → 设备拔出保护`（`强行弹出` 或热拔时继续用 `/data/inMusicTempFiles` 缓存播完 150 MiB 内本地曲目）、`0dB 防破音软限幅`、`自动增益`、一代独立播放器 `Hi-Fi 高频补偿输出`、`推子回音`、`PRIME 4 G2` `反转交叉推子`（`设置 → 混音台`）、`PRIME 4` `(PX)` 效果、通道 `FILTER` `先锋风格效果 (Color FX)`、双击效果 `Frequency` 归零 `All Bands`、`SC LIVE 2/4` 屏幕效果路由目标徽章、`先锋效果延时模式 (PX)`、`智能同步`、21 项 DSP 保护、1 Gbps 网口与 `:8080` 控制台（Wi-Fi 传歌、丢歌重定位、Icecast WAV / Shoutcast AAC `直播推流`、`音频欠载（xrun）` 与含 `minimal-club-mode` 的 Mod 中心）。

---

## 5.3.0.5 r2 更新内容（基于 5.3.0.5 底包）

`EngineX OS 5.3.0.5 r2`（标签 `v5.3.0.5-r2`，版本号维持 `5.3.0.5`）在 `v5.3.0.5-r1`（原生 `EngineX-Installer` 与 `SHA256SUMS.txt.sig` 验签、`Restore-Official-Firmware`、可写 `HFS+`、CDJ-3000 / rekordbox 7 Link、千兆网口、蓝牙音箱输出、西班牙语、`复制设置`、Mixstream / `(PX)` 效果与 Mod 中心）之上归类整理为以下四份清单：

### 1. 修复的原厂 Engine OS 5.3.0 缺陷

- **Mac 同步曲目变红无法加载（#322、#336）**：规范化 NFD/NFC 重音及非拉丁字符并解析末尾空格与 FAT 8.3 路径，避免原厂按字节精确匹配导致曲目变红。
- **曲库链断裂、空库覆盖与 `hm.db` 问题（#336）**：修复 `PlaylistEntity` 断链/孤立/重复行与 `sqlite_sequence` 滞后、用安全快照恢复误删 0 歌单的曲库、隔离损坏的 `hm.db`、清理历史软删除墓碑、恢复 Desktop 5.0.0 剥离的 `isPersisted=0` 歌单、双盘同 UUID 重置时同步迁移 `OverviewData` 缩略图，以及让本地完整的 Dropbox 离线曲目免联网加载。
- **波形黑屏、久用卡顿与音频稳定性（#309、#336）**：修复缩放波形偶发永久黑屏、2–3 小时后 `BreadcrumbStackView` 代理泄漏与大图同步解码造成的掉帧卡顿、FLAC 假同步头静音、Sync 自动循环跨界漂移、TIDAL 刷新波动触发全员退出、Engine 5.0 封面迁移卡顿、USB 录音声卡 4 秒缓冲不足（扩至 24 秒）、主输出 `NaN`/`Inf` 爆音静音与 ALSA `-EBADFD` 恢复、Wi-Fi `pwr_save=1` 掉线、Instant Double 对 `TrackLength=0` 误报音质不符、`隐藏歌名/歌手` 误关实体 Stems 键，以及嵌入式机型重启丢失搜索筛选勾选。
- **叠加弹出弹窗、Link 失联、切层卡顿与 Temp / Core Dump 修复**：修复连续弹出时 `EjectDialog` 隐藏 `"Failed to eject"` 提示、对端重启后自动重注册 `JsonRetriever` Link 状态、消除 4 轨/2 轨分屏切层每次重建 299–497 个 QML 对象、`设备拔出保护` 令 `强行弹出` 保留已缓存曲目并去掉临时拷歌每 2 MiB 的 `fdatasync`、存在 `/data/coredumps.enabled` 时允许导出 core dump。

### 2. 修复的 EngineX 自身问题

- **恢复原厂音源与二代 64 位 Mode C `/data` 扩容（#323、#244、#291、#353、#355）**：保留原厂 `Apple Music`/`Amazon Music`/`Dropbox` 并区分 `Apple Music (EngineX)`；修复首次修改设置重启误触发回退并在满盘时退回 `/run/enginex/guard`；开机与升级前将 `PRIME 4 G2` / `SYSTEM ONE` 的 `64 MiB` `/data` 在线扩至 ~20.8 GiB，并加入满盘写设置兜底与安全的 macOS USB 重试。
- **rekordbox 原位封面、HFS+ 弹出与临时清理（#253、#301、#328）**：直接原地读取 `PIONEER/Artwork` 封面（不拷贝文件）；播歌期间后台按空闲优先级继续导入且不再把可写 HFS+ 伪卸载；5 秒超时清理被杀任务锁；取消按需读取时同步清空三层并发映射；弹出在同步或通过本地网关写回时不再触发 `systemctl stop` 重开数据库；异常热拔 256 GB+ HFS+ 通过一次只读检查后用 8 字节置洁；清理热拔遗留的空 `/media/<label>` 目录；把只读期间 `/data` 新增 Cue 在下次可写插盘时写回；`stream-sync` 5 分钟清理不再误删正加载或 15 分钟内使用的本地临时曲目。
- **影子轨、Instant Double、电动转盘 `Stop Time` 与局域网 Stems（#346、#329、#197）**：4 轨与 2 轨 Instant Double 跳过静音影子副本（按住 `SYNC` 或双击 `LOAD`/浏览旋钮自动切到对端磁盘并在之后恢复原浏览来源，无需先点 Source，双碟机跳过空 3/4 槽位耗时 `1.3–1.7 秒`）；`SC5000M` / `SC6000M` 开启 `显示联机碟机`（4 轨与双碟机配对）时实体 `Stop Time` 转盘刹车同步生效（#329）；流媒体生成渐进式 RGB 概览波形并按标题与指纹缓存双向填充影子副本；影子轨支持原地更新拍线（#346）、同步显示激活与退出态 Loop 区域/长度，并以速度差外推平滑移动 `PhaseMeter` 指针；局域网 Stems 代理移出本地 CPU3 `SCHED_IDLE` 限制，并在电脑端断连或卡死时无缝切换回本机从首个缺失帧继续完成。
- **界面交互、TIDAL 与硬件细节（#316、#325、#326、#332、#337、#344）**：设置开关原子快照单击生效；`双栏浏览` 在所有排序下显示 `流派`（按 `年份`/`添加日期`/`备注` 排序时显示该项）；流媒体 404 无封面行不再重复请求；4 垫机型 `STEMS` 按键及 `SC LIVE 2`（固定 Bank 1、忽略 `BANK`）符合原厂行为；真 TIDAL 账号隐藏无效 Stems 左滑与 `"Download failed"` 并对上游报错返回 502；列表预览仅在绘制波形区触发（#337）；`:8080` 登录显示可读错误（#344）；`打击垫亮度` 硬件 ~0.5 秒生效（#325）；Wi-Fi/蓝牙记住关闭状态（#326）；关 `智能同步` 保留手动变速范围（#316）；`minimal-club-mode` 1.2.2 重启重暂停；脱敏日志保留 NTP 前日志；超时清理离线幽灵 Link 设备。

### 3. r2 新增功能与准确菜单路径

- **`配置 → 安全 → 设备拔出保护`**（默认开，与 `:8080` 控制台 `碟机 → 曲库、网络与系统 → 设备拔出保护` 同步）：保护 `/data` 留出 `min(256 MiB, /data ÷ 4)` 余量，允许在点击 `强行弹出` 或热拔 U 盘/SD 卡后继续从 `/data/inMusicTempFiles` 播完已完整缓存的 150 MiB 以内本地曲目。
- **`布局 → ENGINEX 视图预设 → 显示联机碟机`**（独立播放机）：以单个 `关 / 开` 开关替代旧 3 项联机选择器；开启后在原厂 `布局 → 演出布局 → 波形` 切换 `2 条波形` / `4 条波形` 即可免重启在双碟机配对与 4 轨间切换（自动迁移旧配置），配合 `显示一体机`、`共享碟轨` 与一体机 `联机视图 → 线路输入`（#329）。
- **`设置 → 服务 → 云端 → WebDAV`（`WebDAV 服务器`）与 `NAS`（`NAS 服务器`）（#335）**：独立开关与多服务器管理（扫码或 `手动输入`，同步 `:8080` `音乐 → 网络来源`），每台服务器独立显示在 `来源`，并可在 `设置 → 设备 → 从另一台设备复制登录信息` / `撤销复制的登录信息` 凭 `设备代码` 复制。
- **rekordbox 视图、各文件夹顶部 `Stems` 行、写回与标签编辑（#314、#321、#327）**：`配置 → 曲库 → rekordbox 曲库视图`；32 位机型在 `三个文件夹` 的 `Merged Library`、`Device Library` 与 `OneLibrary` 顶部均列出原生 `Stems` 行；Hot Cue / Memory Cue / Loop 静默与弹出写回（带 `/.enginex-backup/` 备份及 `:8080` 手动写回）；长按 `曲目信息` 编辑 `Label`、`Comment` 与 `Genre`。
- **FX 归零、效果路由徽章、Shoutcast AAC 推流、跳拍打击垫、排序图标、xrun 计数与 64 位 Batch 1（#138、#235、#261、#276、#286、#305、#317、#345）**：一体机双击效果 `Frequency` 条复位 `All Bands`；`SC LIVE 2` / `SC LIVE 4` 效果栏左侧显示实体选路目标徽章（`1`–`4` / `Main` / `–`）；`:8080` `直播推流` 新增 `Shoutcast（AAC）` 模式（`128` / `192` 默认 / `320 kbps`，推至 `端口 + 1`，Shoutcast 2 用户名填流 ID 并更新曲名）；`布局 → ENGINEX 视图预设 → 节拍跳跃打击垫`（独立播放机 `Shift + LOOP`）；流媒体歌单顶栏排序与行内平台真实图标；`:8080` `音频欠载（xrun）` 计数；`PRIME 4 G2` 与 `SYSTEM ONE` 开启 `配置 → 播放 → 分轨 EQ 模式`、左滑流媒体拆原厂 Stems Pro、21 项 DSP 保护、`PRIME 4 G2` `设置 → 混音台 → 反转交叉推子` 及 `线路输入` 联机。

### 4. r2 提速项（严格区分真机与构建机复刻环境）

- **局域网电脑 Stems（#197）**：**SC5000 真机 + Mac mini 实测** **6 分 33 秒（393 秒）曲目耗时 74.8 秒（约 5.3× 实时，16,916 个 AAC 包由电脑编码）**；**构建机碟机降速复刻环境（单核 18% ARM）实测** 5 分钟曲目 **35.0–37.9 秒 vs. 101.5–103.0 秒（快 `2.7×–2.9×`）**，Go 代理速度从 **8.1× 提至 24.4× 实时（快 `3×`，GC 455–514 次降至 29–30 次）**。
- **rekordbox U 盘与 HFS+ 挂载（#253、#301、#321）**：**SC5000 真机实测** 双曲库 HFS+ 盘在 `rb-bridge` 启动后 **545 ms** 挂出 24 首 6 歌单，原位直读封面省掉 2,440 首 FAT32 盘 **~20 分钟（2,267 张 @ 1.8 张/秒）** 的后台封面拷贝，6,000 首 OneLibrary 盘按需加载 **1.5 秒**（总览波形 **1.3 ms**），未改盘写回检查从 **1.9 秒降至 125 ms**。**构建机碟机降速复刻环境实测**：异常热拔 256 GB HFS+ 通过只读盘检后 **6 ms** 置洁（**10.0 秒** 挂载可写，避免 >17 秒超时降只读）；2.4k / 6k 曲目未改重插降至 **205–917 ms**（带封面盘 **7,810 → 1,027–1,110 ms**，后台拷贝作业 `0`）；6k 盘冷启动首首加载 **424.2 → 336.2 ms (HFS+)** / **586.7 → 500.4 ms (FAT32)**；OneLibrary SQLCipher 增量写回仅重加密 **0.4%–1.0%** 页（**1,981–4,768 ms** vs. **2,517–5,449 ms**）。
- **弹出延迟**：**SC5000 真机实测** 重叠弹出后 HFS+ 立即卸载（此前 `target is busy` 连续 30 次/40 秒失败）；**构建机挂载复刻环境实测** 已同步盘弹出钩子从 **585 ms（3 个子进程）降至 2–5 ms（0 子进程）**，需写回 Cue 时通过本地网关降至 **201–220 ms**（原 **583+ ms**）。
- **4 轨/2 轨切层、`PhaseMeter` 与数据库/封面缓存**：**构建机 Engine 沙箱实测** 切层重建 QML 对象从 **315–497 个降至 0–3 个**（18% CPU 下 4 波形切层 **785.5 → 135 ms，快 `5.8×`**），双机孪生沙箱影子 `PhaseMeter` 指针中位延迟从 **831.1 → 55.0 ms（降 `15.1×`）**，清理 25k 软删行后 `hm.db` 挂载从 **73.20 → 3.77 ms（快 `19.4×`）**，10 行流媒体 404 无封面每 3 秒刷新请求从 **160 次/分降至 0 次/分**，`打击垫亮度` 从最多 **10 秒降至 ~0.5 秒**。

---

<a id="gallery"></a>

## 实机画面

<table>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/12-4deck-shadow.png" width="100%" alt="四轨联机与影子波形"><br>
<b>四轨联机视图与影子波形</b><br>
<sub>本机双层音轨配合另一台播放器的实时影子轨</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/22-paired-player.png" width="100%" alt="双碟机配对 2 轨视图"><br>
<b>双碟机配对 2 轨视图（SC5000 / SC6000）</b><br>
<sub>本机当前 Layer 在上，配对碟机当前 Layer 在下</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/01-deck-stems-official-pads.png" width="100%" alt="4 轨 Stems 播放"><br>
<b>4 轨 Stems 分轨与 3-Band 波形</b><br>
<sub>主界面显示 Vocal、Melody、Bass、Drums 分轨控制</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/02-library-native-stems-list.png" width="100%" alt="曲库 Stems 列表"><br>
<b>曲库侧边栏 Stems 列表</b><br>
<sub>已分轨曲目归入侧边栏歌单</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/03-sources-5-streaming-platforms.png" width="100%" alt="7 大流媒体音源"><br>
<b>音源菜单内置 7 大流媒体</b><br>
<sub>TIDAL · 网易云 · Spotify · Deezer · SoundCloud · Beatport · Apple Music (EngineX)</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/04-streaming-qr-login.png" width="100%" alt="手机扫码登录"><br>
<b>手机二维码登录</b><br>
<sub>手机扫码登录账号并同步歌单</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/08-control-center.png" width="100%" alt="控制中心"><br>
<b>下拉控制中心</b><br>
<sub>量化、智能搓碟、波形样式与智能同步开关</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/11-layout-manager.png" width="100%" alt="布局页视图 1–5"><br>
<b>布局页（视图 1–5 与 EngineX 视图预设）</b><br>
<sub>视图 1–5、热标拍数倒数、界面缩放、双栏浏览、节拍跳跃打击垫、显示联机碟机与共享碟轨</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/05-streaming-playlists-bpm-swipe.png" width="100%" alt="流媒体歌单 BPM 与调性"><br>
<b>BPM 与调性预览 + 左滑拆 Stems</b><br>
<sub>加载前查看 BPM 与调性，向左滑拆分轨</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/06b-preferences-device.png" width="100%" alt="设备设置"><br>
<b>设备设置菜单</b><br>
<sub>语言、打击垫亮度、电源、复制设置、复制登录信息与高速 SD 卡模式</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/06-preferences-enginex-github-update.png" width="100%" alt="屏幕在线升级"><br>
<b>设置 → 关于 / 更新：屏幕在线升级</b><br>
<sub>点击屏幕“更新”按钮下载并安装新版本</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-CN/07-bluetooth-audio.png" width="100%" alt="蓝牙音频输入与输出"><br>
<b>蓝牙音频输入与输出</b><br>
<sub>连接手机播放或将碟机声音输出到蓝牙音箱</sub>
</td>
</tr>
</table>

---

<a id="benchmarks"></a>

## 性能与占用对比（SC5000 实测）

| 对比项 | 官方原厂 / 旧版 | `EngineX OS 5.3.0.5`（SC5000 实测） | 实际效果 |
| :--- | :--- | :--- | :--- |
| **刷机包体积 (`*-Update.img`)** | 官方 5.3.0：`147.79 MB` | **`151.44 MB`**（SC6000 `151.58 MB`，PRIME 4 `151.52 MB`） | 比官方原厂大 `3.64 MB` |
| **刷机后 `/data` 占用** | 旧版残留约 `243 MB` | **核心与界面 `17.2 MB`**（含文件系统驱动共 `45.6 MB`） | 腾出约 `200 MB` 内置存储 |
| **空闲可用内存（总 `2 GB`）** | `~680 – 780 MB` | **`1,042 MB` 可用**（后台服务合计 `29.2 MB`） | 多留出 `~260 MB` 可用内存 |
| **Rekordbox U 盘读取耗时** | 首次约 `8 分钟`，重插 `15–24 秒` | **首次插盘 `< 2 秒`**，再次插盘 **`0.03 秒`** | 插入 Rekordbox U 盘即可播放 |
| **一代机 `Hi-Fi 高频补偿输出`（`48 kHz` @ `20 kHz`）** | `-3.23 dB` 滚降（原厂关闭） | **`-0.01 dB`**（`配置 → 播放 → Hi-Fi 高频补偿输出`） | 补偿 `48 → 96 kHz` 输出级高频滚降 |
| **有线网口速度** | 限制在 `100 Mbps` | **`1 Gbps`** 全双工（Wi-Fi 约 `9–10 MB/s`） | 有线网络传歌更快 |

---

<a id="install"></a>

## 如何安装与升级

### 1. 命令行安装器 `EngineX-Installer`（全系 16 款——原厂二代机首次必用一次）

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-windows-amd64.zip)
- [macOS Apple Silicon M1–M4](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-linux-amd64.tar.gz)

解压后在终端运行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux）。安装器自动发现局域网内或处于 USB 固件更新模式的碟机，校验 `SHA256SUMS.txt.sig` 签名并原生刷入 `*-Update.img`，无需安装 Python、fastboot、libusb 或 WSL（Windows 按提示自动绑定微软签名 WinUSB 驱动；Linux USB 访问可能需要 `sudo`）。
**注意**：原厂二代机请先用 Engine DJ 官方更新工具升级到官方 Engine OS 5.3.0 或更新版本（在 `设置 → 关于 / 更新` 查看版本号：仍是 5.0.x 等旧原厂系统的碟机装完后无法开机，安装器发现低于 5.3.0 会直接停止，#311），拔下 U 盘与 SD 卡，并在碟机正常运行时备份数据——二代机首次通过 USB 解锁会清空内置 `/data` 分区（若已开启 root SSH，走局域网安装会保留 `/data`）。`PRIME 4 G2` 与 `SYSTEM ONE` 在 USB 写入完成后需按电源键关机再开机。刷写过程中切勿断电或拔线。

### 2. 一代机——U 盘直接刷入（`*-Update.img`）

下载对应机型的 `*-Update.img`，不改名复制到 FAT32 或 exFAT U 盘根目录，插入碟机后打开 **设置 → 关于 / 更新 → 固件更新模式 → 选项 → USB/SD**：

- **Denon DJ SC5000 Prime**：[`SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**：[`SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**：[`SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**：[`SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**：[`PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**：[`PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**：[`PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**：[`MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. 二代机——统一 `*-Update.img` 与屏幕在线升级（OTA）

二代机用 `EngineX-Installer` 解锁一次后（或已安装旧版 EngineX 开机自动解锁后），即可将下方 `*-Update.img` 放入 FAT32/exFAT U 盘升级，或在联网后点 **设置 → 关于 / 更新 → 更新** 在线升级（5.3.0.5 Release 仍保留 `*-Data-Bundle.tar.gz`，供 `5.3.0.2` / `5.3.0.3` 二代机在线升级并自动解锁 `.img`，`5.3.0.6+` 起彻底退役；5.3.0.4 及更早版本请先升至 5.3.0.5 以启用签名校验）：

- **Denon DJ SC LIVE 4**：[`SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**：[`SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**：[`PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**：[`PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**：[`MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**：[`MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**：[`PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**：[`SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

### 4. 恢复官方固件与可选电脑端服务

- **恢复官方 Engine OS 5.3.0**：先让碟机启动一次 5.3.0.5 并连入与电脑相同的局域网，运行 `Restore-Official-Firmware.bat` / `.command` / `.sh`（`enginex-installer --restore-stock`）。一代机先确认清理缓存，拔下含更新文件的存储设备，进入电脑更新模式（SC5000/SC6000 按住 `MEDIA EJECT + SOURCE + LAYER` 开机；其他一代机按[官方更新说明](https://support.enginedj.com/support/solutions/articles/69000797882)操作），保持供电与 USB 连接直至官方 5.3.0 刷入完成；若一代机已卡在原厂 Logo，请先刷入 EngineX 启动一次再恢复。二代机可在 `:8080` 控制台点 `卸载恢复原厂` 或局域网运行 `enginex-installer --uninstall`（保留曲库与设置）。
- **电脑端 Stems、流媒体与中继**：在同局域网电脑解压安装器后运行 `./stems/run-home-worker.sh`（macOS/Linux）或 `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`（Windows）即可启用 `htdemucs` 高音质分轨。手机用 4G/5G 扫码登录时，可在 `http://<deck-ip>:8080` 开启 `Cloudflare Quick Tunnel`（`设置 → 设备 → 远程访问`），或在 Debian 12+ / Ubuntu 24.04+ 主机运行 `sudo bash deploy/one-click-backend.sh` 部署自建中继、Stems 与 `enginex-amd` Apple Music 后端并用 `enginex-installer --setup-backend` 绑定碟机。详见 [`deploy/relay-host/README.md`](./deploy/relay-host/README.md)、[在线使用文档](https://enginexdj.com)与 [`CONTRIBUTING.md`](./CONTRIBUTING.md)。

---

<a id="sponsor"></a>

## 赞赏与支持

<table>
<tr>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-wechat.jpg" height="260" alt="微信赞赏码"><br>
<b>微信赞赏码</b><br>
<sub>微信扫码赞赏</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-binance-pay.jpg" height="260" alt="Binance Pay 收款码"><br>
<b>币安支付 (Binance Pay)</b><br>
<sub>币安 ID：<code>565380652</code>（0 手续费）</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-evm-usdt.jpg" height="260" alt="USDT EVM 收款码"><br>
<b>USDT / USDC（EVM 链）</b><br>
<sub><code>0x35e0c53dd887b37cd5db0064291f7c5a7442bc91</code></sub>
</td>
</tr>
</table>

<div align="center">
<sub>MIT License · EngineX OS 是独立的开源项目，与 inMusic Brands、Denon DJ、Numark 或 Rane 无关。本仓库不分发任何受版权保护的原厂固件二进制文件。</sub>
</div>
