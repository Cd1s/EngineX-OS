<div align="center">

<img src="./docs/assets/hero-banner-zh-CN.svg" alt="EngineX OS 5.4.0.3" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-30363d?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-00e676?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="繁體中文"></a>

<br>

**[核心功能](#features)** · **[下载与安装](#install)** · **[实机画面](#gallery)** · **[性能对比](#benchmarks)** · **[赞赏支持](#sponsor)**

**在线使用文档**：<https://enginexdj.com> · **路线图**：<https://enginexdj.com/#roadmap>

</div>

<br>

**EngineX OS 5.4.0.3** 是基于官方 Engine OS 5.4.0 构建的定制系统，支持天龙 Denon DJ、Numark 与 Rane 共 16 款独立设备：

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
- **Rekordbox U 盘直读与 Pro DJ Link**：直读 rekordbox 5/6/7 U 盘（`FAT32`、`exFAT`、`NTFS` 与 Mac `HFS+` 读写；一代机 `5.4.0.1+` 与二代 32 位机只读 `APFS`），插盘即显示 `Device Library` 歌单并在播放期间后台完成 `OneLibrary` 导入，封面原位直读不拷贝，支持 Hot Cue / Memory Cue / Loop 自动写回、`曲目信息` 编辑 `Genre` / `Label` / `Comment`、`三个文件夹` 各目录顶部显示 `Stems` 行，以及 `配置 → 曲库 → rekordbox 曲库视图`（`三个文件夹` / `合并曲库` / `Device Library` / `OneLibrary`）。`设置 → 服务 → Pro DJ Link` 支持与 CDJ、XDJ-AZ 及电脑 rekordbox 7（`Export` 开 `LINK`）互联、按需加载拍线与 Cue、共享 USB/SD、交接 `MASTER` 并在影子轨或一体机 `线路输入` 通道显示波形。
- **联机视图、波形与四语界面**：`布局 → ENGINEX 视图预设 → 显示联机碟机`（`关 / 开`）切换独立播放机的联机视图：开启后原厂 `布局 → 演出布局 → 碟机`（`2 轨` / `4 轨`）与 `波形`（`2 条波形` / `4 条波形`）相互独立（`2 轨 + 2 条波形` 为双碟机配对，`4 轨 + 2 条波形` 显示四条曲目标题与两条大波形，`4 轨 + 4 条波形` 显示四条波形，所有双路波形下两台均把第 1 轨放在上方），`碟轨角色` 在 `2 轨` 下提供 `自动 / 1 / 2 / 3 / 4`、在 `4 轨` 下提供全部 9 项，`显示联机碟机` 下方提示会标明本机所用碟轨，两台选同一轨时双方都会警告（配 `显示一体机` / `共享碟轨`；4 轨一体机使用 `联机视图` `原厂 / 线路输入`）。提供 `视图 1`–`视图 5`、`界面缩放`、`热标拍数倒数`、`双栏浏览`（显示 `流派`，或当前排序的 `年份`/`添加日期`/`备注`）、`节拍跳跃打击垫`（独立播放机 `Shift + LOOP`，默认关闭）、`Denon` / `RGB` / `3-Band` 波形（`配置 → 显示 → 波形样式`）与四语切换（`设置 → 设备 → 语言`）。
- **音频、拔盘保护与 Web 控制台**：内置 `配置 → 安全 → 设备拔出保护`（`强行弹出` 或热拔时继续播完已缓存的 150 MiB 内本地曲目）、`0dB 防破音软限幅`、`自动增益`、`推子回音`、`PRIME 4 G2` `反转交叉推子`（`设置 → 混音台`）、`PRIME 4` `(PX)` 效果、通道 `FILTER` `全局 Color FX 风格`、双击效果 `Frequency` 归零 `All Bands`、`SC LIVE 2/4` 屏幕效果路由目标徽章、`先锋效果延时模式 (PX)`、`智能同步`、21 项 DSP 保护、1 Gbps 网口与 `:8080` 控制台（Wi-Fi 传歌、丢歌重定位、Icecast WAV / Shoutcast AAC `直播推流`、`音频欠载（xrun）` 与含 `minimal-club-mode` 的 Mod 中心）。

DMX Studio 可选的 MaestroDMX 集成通过 OSC 跟随带标记的曲目。音频、以太网、DMX 和可选的 Xone:96 MIDI 接线见 [MaestroDMX 设置指南](docs/mods/src/dmx-studio/README.md#maestrodmx-setup)。

---

**社区插件：** 在 [Mod 社区](https://enginexdj.com/#mods) 核对适用版本和机型。支持直接下载的控制台也可打开「扩展 → EngineX Mod 插件中心 → 社区插件下载」。下载只会将压缩包保存到浏览器，安装需另行上传。

## 5.4.0.3 更新内容（基于官方 Engine OS 5.4.0）

### 5.4.0.3 核心变更

- **r2：** 播放时可分析同一块盘上的文件夹或歌单，正在播放的曲目会跳过。曲库可写后自动保存待写入的结果，BeatGridX 载入曲目时可直接使用。联机碟机载入时显示来源碟机的速度。修复 Mixstream 混响选择及导出歌单分析问题（#460–462）。

- **混合 U 盘（#458）**：默认不把 rekordbox 导入已有的 Engine 曲库。[如何允许合并、备份或在单个 U 盘上停用桥接](docs/REKORDBOX-MIXED-DRIVES.md#简体中文)。

- **启动更快更稳、慢速 U 盘录音卡死修复**：在 `/data` 保留 Qt/Mesa 着色器缓存（上限 48 MiB，崩溃、安全模式、升级与 UI 包变更时清除），UI 包改用单一内存映射索引（可回退到散文件），减少暖启动守护与准备服务的 fork，隐藏弹窗延迟构建，并固定 4 Deck QML 时间戳使编译后的 QML 跨重启保留。向慢速 FAT32 U 盘录音时，停止、强制弹出与关机不再卡死（脏页限额、`STOPPING...` / `SLOW DRIVE...` 提示、15 秒关机看门狗）。Engine Link TCP 套接字加入有界 keepalive 与超时（#360）。
- **分析引擎可选：Engine（默认）或 BeatGridX（PR #445、#290）**：在 `配置 → 曲库 → 分析引擎`（`Engine` / `BeatGridX`；`:8080` 网页控制台 `碟机显示与音频` 中有同一选项）选择由谁分析尚未分析过的曲目。默认 `Engine`，结果与原厂完全相同。选 `BeatGridX` 后，在碟机上首次载入一首从未分析过的曲目时由 BeatGridX 接手：部分碟机的进度条小波形可能会延迟显示（#460），BPM、拍线与调性直接写入 Engine 曲库；BeatGridX 来不及完成时自动交还 Engine 自己分析，整首曲目可能比只用 Engine 更久。切换选项不会重新分析任何曲目，已有 Engine 或 rekordbox 分析的曲目、已锁定或手动改过的拍线、Cue 与 Loop 都不会被改动。BeatGridX（156 KB 模型，取代 5.4.0.2 的 `Beat This!`）支持 Engine 能播放的全部格式，MP3 的分析时间已接近 WAV。批量分析：`文件`（`Files`）文件夹的 `分析` 按钮、选中外接驱动器歌单时新增的 `分析歌单` 按钮，以及网页控制台 `扩展 → 分析曲库曲目`（文件、文件夹或歌单）都使用所选的分析引擎，流媒体曲目会跳过。恒定 BPM 的 rekordbox 拍线压缩为直线段，BPM 显示不再跳动（PR #441）。*（待实机确认）*
- **二代 32 位机 `APFS` 只读（PR #370）**：`SC LIVE 4`、`SC LIVE 2`、`PRIME 4+`、`PRIME GO+`、`Mixstream Pro+`、`Mixstream Pro Go` 通过与一代机相同的静态 `apfs-fuse` 以只读方式挂载 Mac `APFS` 磁盘。`PRIME 4 G2` 与 `SYSTEM ONE` 的内核没有 FUSE，不支持。
- **官方 Stems 工作端**：新增 `official` Stems 后端与 Switch Mode（PR #440），使用你自己安装的 Engine DJ Desktop 中的 `stems-processor`；EngineX 绝不打包或下载。网易云左滑 Stems 在 `aac2` 校验失败时不再退回本地分轨，左滑下载在 FLAC 与 MP3 320k 模式均可用。
- **Stems 管理与 `再次分析？` 提示**：`:8080` 网页控制台的 `曲库 → Stems 管理` 列出驱动器与碟机上的全部 `.stems` 文件（`扫描 / 刷新`），并标明生成者：EngineX、碟机自身或 Engine DJ Desktop；可按驱动器或来源筛选，也可按标题、艺人、路径或文件名搜索。勾选曲目后按 `重新分析`（删除 Stems 后重新生成）或 `删除`（只删除）。由碟机通过 Engine 自带的删除并重新生成流程执行，已载入碟轨的曲目不会处理，控制台会把每个请求显示为等待碟机、进行中、完成、失败或已跳过。Engine DJ Desktop 生成的 Stems 仍会显示，确认警告后可被替换。在碟机上，将已有 Stems 的本地曲目向左滑并点按 `重新分析`，在任何歌单中都会询问 `再次分析？`（`取消` / `再次分析`），确认后删除该曲目的 Stems 并重新分析，不再毫无反应。
- **碟机 Stems 列表操作与分轨来源标记**：合并曲库、Device Library 和 OneLibrary 中的 `Stems` 与驱动器根目录打开同一列表。已分轨曲目向左滑为 `重新分析`，向右滑为 `删除 Stems`；两者都会先确认，曲目载入任一碟轨时拒绝执行，完成后给出提示，`删除 Stems` 只删除不重新分析。`配置 → 曲库` 在 `Show Stems List` 前新增 `Stems 分轨方式`（与 `设置 → 服务` 中为同一选项）。每首已分轨曲目的 Stems 图标上带一个小标记，说明 Stems 由谁生成：`HTDemucs`、`HPSS`（EngineX 分轨）、`Engine`（经 EngineX 调用的官方处理器）、`本机`（碟机原厂分轨）或 `桌面版`（Engine DJ Desktop）。*（待实机确认）*
- **音源与流媒体**：OneDrive 与 Google Drive 使用你自己的 OAuth 应用，免 SSH（#348、#349）；Deezer 家庭计划子账号（#442）；流媒体歌单排序与行内速度/调性（#438）；Pro DJ Link 的 rekordbox 文件夹逐级打开并读取 Cue 与波形（#434）；外接磁盘文件夹的 `分析` 按钮（#290）；修复 Beatport 离线库/登录卡住（#451）与 `PRIME 4 G2` 切到 Beatport 崩溃（#435）。
- **碟机界面与硬件**：精细调速模式改为需 `Shift` + `-` 与 `+`（PR #452、#449）；`隐藏 Roll 三连音`（`Hide Roll Triplets`）在 Engine 重启提示后生效（#448）；`同步保护容差`（`Sync Guard Tolerance`）真正生效（#447）；`LC6000` 可经 USB 集线器使用（#436，hook 功能 `lc6000-usb-hub`）；PRIME 4 + 双 SC5000 的单碟角色 `3` 与 `4`（#433）；32 位 DJFx 碟机的 Pioneer 风格 `PX` 效果（#342）；电池冷启动使用电池亮度配置（#350）。
- **Color FX：新增重新制作的 `New` 引擎，`Classic` 更顺滑**：`配置 → 播放 → Color FX 引擎`（`Color FX Engine`，`:8080` 网页控制台中也有）可选 `经典`（`Classic`，默认，即以前版本的 Color FX）或 `新引擎`（`New`）。`New` 在通道 `FILTER` 旋钮上使用 12 个重新制作的效果处理器，并在 `全局 Color FX 风格` 与各键 `Color FX：<键>` 列表中原有的 `Spiral`、`Pitch Echo`、`Slip Roll`、`Dub Echo`、`Space`、`Filter` 之后加入 `Jet`、`Crush`、`Echo`、`Noise`、`Pitch`、`Reverb`、`Sweep`、`Gate Comp` 与 `Auto Tune`；随时可以切回 `Classic`。`Classic` 本身也改进了：按碟机实测渲染速率工作（同一旋钮位置在 44.1、48 与 96 kHz 下听感相同），`Filter` 是从原厂中位频段接入的连续谐振滤波器，快速拧动、首次转动以及从 `Filter` 切到 `Space` 都不再有爆音或突发声。仅限带混音台的一体机（独立碟机没有通道 `FILTER` 旋钮）。*（待实机试听）*
- **MIXSTREAM PRO 系列的 `Reverb` 滤波效果恢复出声**：`Mixstream Pro`、`Mixstream Pro+` 与 `Mixstream Pro Go` 上，原厂 Engine 从未创建通道 `FILTER` 旋钮的 `Reverb` Sweep FX，选中后没有声音。EngineX 现在像其他机型一样创建它：只作用于这三款机型各自的 Engine 版本，遇到任何不认识的字节都保持原厂代码不变。其他 Sweep FX、Beat FX 与其他机型均不受影响。*（待在 MIXSTREAM PRO 实机试听）*
- **SYSTEM ONE 竖屏设置页完整显示（#453）**：`布局` 页的 `视图 1`–`视图 5` 一行在 800×1280 竖屏的 `SYSTEM ONE` 上放不下时改为两行，`保存视图`、各行开关与 `界面缩放` 不再被挤出屏幕。所有 EngineX 设置页的标签页、按钮与文字都在最小与最大 `界面缩放`、四种语言下逐页检查过，西班牙语的 PX 行与 `配置` 子标签不再重叠或截断。横屏且缩放不超过 100% 时，这一行与原厂完全一样。*（待 SYSTEM ONE 实机确认）*
- **Mod Hub 与打包**：社区 Mod `splash-manager` v1.0.3（#170），Mod Hub 浏览器校验与碟机安装器一致，关机时回收影子副本工作线程，SoundCloud web-ID 缓存与 `dbhealer` 忙碌警告（PR #392 余下部分）；两次 SoundCloud 令牌刷新重叠时以最后启动的成功刷新为准，不论哪个先完成（#392），流媒体请求卡住时有时限（TIDAL 网关代理、清单获取、封面嵌入与媒体下载超时即放弃，不再挂起，#336），安装器与数据包辅助程序附带 `legacy_names.py`（PR #439）。
- **社区致谢**：PR #452 by Lewinator56，PR #439 by syntrociety，PR #370 by Mikefluff，PR #392 by Djpd66。同时感谢所有报告上述问题的用户。

### 5.4.0.2 核心变更

- **音频偏移引擎（`pkg/offsetengine`）与内置 `Beat This!` AI 拍线引擎（`v2s2.ebgw`）**：将所有 rekordbox 与 Engine 音频偏移统一收口到实测时间线规则（覆盖 Fraunhofer VBRI MP3、`udta` 前置 M4A 预热延迟、MP3 前置垃圾字节重同步与按规则版本锚定的一次性重算），并内置纯 Go `Beat This!`（`v2s2.ebgw`）神经网络拍点/重拍分析与拍线审计修复链路。
- **网页控制台播放历史与 Prepare 列表（#268）、Apple Music 边下边播（#362）与 rekordbox 热标/记忆循环回写修复（#381）**：新增按本地/Pro DJ Link 隔离的远程播放历史记录与 Prepare 列表加载；Apple Music 改为边下载解码边流式播放，无需等待整首解码；修复 rekordbox Hot Cue 与 Memory Loop 删除及回写语义。
- **四轨/界面/硬件多项修复（#339、#358、#383、#384、#424、#432、#433）与可选 `usb-4ch-mixer` 官方 Mod（DJM-450）**：修复 PRIME 4 + 双 SC5000 四轨映射（#433）、AZ04（PRIME 4 G2 / SYSTEM ONE）切换 EngineX 分轨后的 Stems 界面显示（#432）、拍线编辑重绘掉帧（#358）、Mixstream Beat FX `Amount` 默认 50% 与切效记忆（#424）、NH10 蓝牙后 Jog 转盘失灵（#339）、Hot Cue 模式参数箭头一键人声/伴奏 Stems（#383）、Beatport 歌单优先与 `[Chart] ` 前缀（#384），并新增支持 Pioneer DJM-450 USB 4 通道模式的 `usb-4ch-mixer` 官方 Mod 及无锁 4 通道音频 SHM 采集（`tap4.h`）。
- **修复 Engine 5.4.0 切层（Layer Switch）卡顿**：在 `Deck.qml` 中保持 `layer.enabled: false` 同时保留暗化透明度，彻底消除 2 轨与 4 轨布局切换 Layer 时的离屏 FBO / 场景图（`QQuickShaderEffectSource` / `Stems30x30`）重建卡顿。
- **Stems 默认改回官方引擎、免重启实时切换与 Apple Silicon HTDemucs 修复（#427、#430）**：安装后 `Stems 分轨方式` 默认 `官方引擎`（64 位机型调用原厂官方引擎，32 位机型自动回退 `Auto`），全系 16 款机型均可在不重启 Engine 的情况下切换 `官方引擎` / `自动` / `局域网电脑` / `服务器` / `本机分轨`，并修复 Apple Silicon PyTorch/MLX HTDemucs 随机偏移窗口裁切。
- **Color FX 新增“按滤波效果按键”独立风格（#420、PR #429）**：支持为每个硬件 Sweep FX 按键分别指定先锋风格 Color FX，双通道互不干扰，旋钮转动中切换按键无爆音平滑过渡。
- **短推子精细调速模式（#426、PR #428）与 Mixstream 界面修复（#422、#425）**：为 Mixstream 等短推子机型新增 `精细调速模式` 与 `精细调速范围`（含四语界面与 Mixstream 专属 WebUI / 跨机设置复制）；修复 Mixstream 碟轨图标 Beat Jump 浮层（对齐 `Overlay.overlay`）及 NH10 在 100% 缩放下热标倒数遮挡速度百分比的问题。
- **SC LIVE 4 无线 StageLinQ / 超时设置、Remote Load 过渡提示与 5.4.0 离线流媒体识别修复（PR #367、#368、#388、#389）**：为 SC LIVE 4 新增 `stagelinq-wlan` 与可调 `stagelinq-timeout`，在碟轨波形上显示 Remote Load 过渡提示，并不再将 Engine 5.4.0 离线流媒体源误判为第二块可移动磁盘。
- **一体机直播推流采集麦克风（#390）与低采样率蓝牙 SBC 抗混叠滤波（#403、PR #411）**：一体机直播推流（`/live.wav`）通过无锁内部主总线采集麦克风声音（自动排除 `JP21` 打包格式并带静音/异常回退）；16/32 kHz 蓝牙 SBC 输出加入实时安全低通滤波。
- **SC6000 触屏初始化自动重试（PR #385）、二代机升底可恢复（#396、#398）与 SMB 嵌套目录浏览（PR #386）**：SC6000 启动 Engine 前对失败的 I2C 触屏探针执行限次限时（8 秒）重试；二代机一键自动升官方 5.4.0 底座在检测、刷写与重启边界均可安全回滚或恢复；SMB NAS 支持 4 层嵌套目录扫描并过滤符号链接与系统目录。
- **RMZ2 竖屏排版、扫码页国际化与稳定性加固（#254、#371、#384、#399–#402、#419、#421）**：修复 Rane SYSTEM ONE（`RMZ2`）竖屏控制中心与登录弹窗裁切；`enginex-relay` 扫码登录页默认英文并支持简/繁中语言协商；升级自动清理过期 QML 缓存、临时标记与旧版 Mod 覆盖（#421）；修复单锚点拍线与 OneLibrary FastCues 解码（#419）、Wi-Fi 传歌并发防覆盖与目标卷剩余空间保护（#399、#400）、Mod QML 原子备份（#401）、PRIME 4 FX 延迟确认保新（#402）、TIDAL 直连配对（#371）、rekordbox `exportExt.pdb` MyTag 与颜色解析、Pro DJ Link `PWAV`/`PWV4`/`PWV6` 概览波形导出及 USB MIDI 映射插件 v1.2.0（#254）。

### 5.4.0.1 底座更新回顾

- **官方 Engine OS 5.4.0 底座**：全系 16 款机型升级至官方 Engine OS `5.4.0`（`5.4.0`、`5.4.0-sclive4`、`5.4.0-az04`），安装器要求原厂 `5.4.0+`，彻底清理不再维护的 `5.0.4` 与 `5.3.0` 旧兼容代码。
- **采纳官方高频修复，移除 `#172` 高频补偿**：官方 5.4.0 原生切换至 32-tap Kaiser Sinc `FFmpegResampler`，直接消除旧版 `48 → 96 kHz` Catmull-Rom 高频滚降；移除 EngineX 的 `#172` Hi-Fi Output 补偿开关与 DSP（旧 `settings.conf` 中的 `hifi_output=1` 会被静默忽略，升级零报错）。
- **内存与实时音频路径精简**：移除仅 5.0.4 使用的主总线 Echo Out、主总线 Pioneer FX 死代码及 `#172` 补偿链路，32 位（armhf）钩子的 `mlockall` 常驻 BSS 从 **`56.8 MiB` 降至 `41.5 MiB`**（净省约 `15.3 MiB` 物理内存），同时完整保留每通道 Color FX（Sweep FX / `FILTER` 旋钮）、PRIME 4 Beat FX 选型与原生 Transition FX。
- **rekordbox 按需模式拍线/Cue 偏移重填与 M4A 编辑列表修复（#318）**：在 `5.3.0.5` r1 或 r2 下以按需模式使用过的 rekordbox U 盘，升级后仍会保留旧的拍线、Cue 和 Loop 偏移（LAME CBR MP3、Lavc VBR MP3 与 FFmpeg M4A 约提前 23–26 ms），因为曾加载过的记录不会被重新填充。在 `5.4.0.1` 中首次插入这类 U 盘时，EngineX 会重置所有按旧规则填充的曲目并在下次加载时以修正后的偏移重填；在碟机本机分析过的曲目，以及 DJ 在碟机上改动过拍线、Cue 或 Loop 的曲目均原样保留。以空编辑项开头的 M4A 编辑列表现在也能得到正确的编码器延迟偏移（此前约偏差 23 ms），iTunes 文件仍优先使用 `iTunSMPB`。
- **XDJ-AZ + 双 SC6000 Pro DJ Link / 影子波形修复**：修复连接 XDJ-AZ 共享 U 盘时的影子波形恢复显示与兼容性识别问题。
- **流媒体 Stems 不再占用碟机**：对流媒体曲目点 Stems 不再需要空碟机，不会提示弹出已加载的碟机，不会假装把曲目载入碟机，也不会刷新浏览列表。曲目可以立即载入播放，分轨渲染完成后才切换到 Stems 版本。
- **多服务离线曲库浏览与免重算即时波形**：断网打开 **离线曲库（Offline Library）** 即可直接浏览并加载 Spotify、Deezer、网易云音乐、Apple Music (EngineX)、SoundCloud 与 Beatport 的本地缓存曲目（支持一键切换原厂 `TIDAL（原生离线）`，并修复原厂 TIDAL 行误显其他平台图标）。缓存文件就地写入真实歌曲/歌手/专辑标签（不再显示数字或 Spotify 编号），加载时直接复用既有波形与拍线，无需重新分析。
- **Engine 5.4.0 数据库 Schema `3.0.3`、首次加载转盘封面与一代机 PHONO 唱机输出修复**：完整兼容 Engine 5.4.0 的 `3.0.3` 数据库格式（同时兼容 `3.0.2`）；流媒体加载前同步暂存封面，修复转盘/碟盘屏幕首次加载不显示封面的问题；一代独立播放机 PHONO 唱机输出改为按板卡 ALSA ID（如 SC5000 的 `hw:2` `JP07`）动态绑定内置 DAC，避免被 USB 转盘屏幕与控制器占号而失效。
- **U 盘与 Pro DJ Link 稳定性修复（#372–#378、#381）**：U 盘识别更快，一个卡住的 U 盘不再拖住其他 U 盘或 SD 卡的挂载（#372、#373）；碟机延迟注册时 Deck 2 播放保持稳定（#374）；读不到 Engine 启动时间时也会保留刚缓存的流媒体曲目（#375）；通过 Pro DJ Link 浏览超过 4 万首的 rekordbox 曲库不再丢失第一页，跳过的曲目不再导致分析错位或崩溃，分析缓存限制大小并预留剩余空间（#376–#378）；设置中的 `Show Stems List` 重启后保留，重新导出已有的 rekordbox U 盘（含按需模式）会同步更新后的 Cue 点，同时保留在碟机上分析过的曲目和在碟机上做的修改（#381）。
- **打击垫、Beat Jump、Cue 显示与 Mixstream Pro 全面升级（#381）**：
  - **Hot Cue 模式直触 Hot Cue Loop**：在 Hot Cue 打击垫模式下直接触发与管理 Hot Cue Loop（激活时打击垫 LED 随拍闪烁，Shift+打击垫同步删除），普通 Hot Cue 与无关 Memory Loop 保持原厂行为。
  - **Cue 编号与 Mixstream Pro 波形扩容**：收紧 Mixstream Pro 打击垫栏上下留白以放大滚动波形；无自定义备注时显示 `Cue N` / `Loop N` 并在 Hot Cue Loop 垫上显示循环图标；概览波形 Cue 标记下方新增紧凑 `1`–`8` 数字编号徽章。
  - **Beat Jump 弹出调节与 Mixstream 碟轨快捷位**：点击 Beat Jump 数值弹出 5 秒自动关闭的 `×1/2` / `×2` 浮层；Mixstream Pro 在碟轨栏新增可配置快捷位（默认 `SLIP` 开关，可切换为内联 `Beat Jump ×1/2 ×2` 或关闭）。
  - **Mixstream Pro 解锁全部 26 种 Beat FX 与左下角选效弹窗**：为 Mixstream Pro / Pro+ / Pro Go 解锁全部 26 种 Engine Beat FX，点击左下角 `EFFECT` 即可呼出完整效果列表与 4 槽位栏，一键绑定到 4 个物理 FX 按键。
  - **Roll 隐藏三连音与自定义 Pad Mode 按键 1–4**：新增 `隐藏 Roll 三连音 (1/4T, 1/2T)` 开关（重启后切换为纯 `1/32`–`4` 拍直拍），并支持在碟机设置与 Web 控制台自定义 4 个打击垫模式键（默认 / Hot Cue / Saved Loop / Auto Loop / Roll / Slicer / Slicer Loop / Sampler / Stems / Beat Jump）。
- **Wi-Fi 与网络调优**：优化系统网络栈与 Wi-Fi 参数，改善在线流媒体与远程同步传输表现。
- **Stems 纯开源加速（Plan A）**：升级开源分轨管线与 `aac2` 编码支持（纯开源实现，绝不捆绑、提取、分发或硬编码下载专有 inMusic / zplane `stems-processor` 二进制或模型权重）。
- **发布产物精简、二代机一键自动升官方 `5.4.0` 底座与 `/data` 扩容兜底（#215）**：彻底退役 legacy `*-Data-Bundle.tar.gz`，精简为 20 个干净发布工件（16 个 `*-Update.img` + 4 个 `EngineX-Installer`）。已在运行 EngineX `5.3.0.x` 的全系 8 款二代机无需电脑或重刷，直接在屏幕点在线升级（OTA）即可自动从 U 盘或官方 CDN 拉取并 SHA-256 校验官方 Engine OS `5.4.0` 底座、自动升底并直接进入 EngineX `5.4.0.1`（保留全部音乐、曲库与设置）；开机激活新增 `5.4.0` BuildID 安全校验，并在旧底跳过激活时也会触发 `#244` `/data` 自动扩容，避免满盘导致 `Folder` 视图无歌或空间不足。
- **Color FX 默认全槽生效、控制中心快捷切换与设置排版修复**：`Color FX 触发按键` 默认改为 `全部`（开箱即可在 `Filter` / `Echo` / `Wash` / `Noise` 及 `PRIME 4 G2` 的 `Reverb` 槽位生效，选 `None` 时仍保持原厂直通），在下拉控制中心新增 `Color FX` 快捷磁贴（`<` / 弹窗选择全部 7 种风格与 6 种触发槽位 / `>`），修复宽屏与窄屏下 `ListEntry` 选项与标题重叠乱码，同时修复 Windows 安装器 UTF-8 控制台乱码与 Web 控制台输入框挤压文字。
- **Color FX 触发按键新增“按滤波效果按键”（#420）**：`Color FX 触发按键`（`配置 → 播放`、控制中心 `Color FX` 弹窗与 `:8080` 网页控制台）依次为 `全部` · `按滤波效果按键`，其后只列出该机型实际具备的 Sweep FX 按键：`PRIME 4` / `PRIME 4+` / `SC LIVE 4` / `SC LIVE 2` 为 `Filter` · `Noise` · `Echo` · `Wash`，`PRIME 4 G2` 为 `Filter` · `Noise` · `Wash` · `Reverb`（无 `Echo`），`SYSTEM ONE` 为 `Filter` · `Noise` · `Echo`（Dub Echo）· `Wash` · `Reverb`，`PRIME GO` / `GO+` 为 `Filter` · `Wash`，`PRIME 2` 仅 `Filter`；各 `Color FX：<按键>` 行同样如此。选 `按滤波效果按键` 时每个 Sweep FX 按键播放自己的风格：`Color FX：Filter` / `Noise` / `Echo` / `Wash` / `Reverb` 键可选 `关`（默认，该按键保持原厂）或 6 种风格之一（例如 `Filter` → `Filter`、`Echo` → `Dub Echo`、`Wash` → `Space`）；`全局 Color FX 风格` 变灰并显示 `关`，但保留已存的风格，切回其他触发按键即恢复。弹窗中先点选一个 Sweep FX 按键，再选它的风格；选中按钮改用深色文字以保证对比度。每个通道按自己当前的按键播放，通道 1 用 `Filter`、通道 2 用 `Dub Echo` 可同时生效；旋钮转动中切换按键会交叉淡变、无爆音。保存为 `color_fx_slot=per_sweep` 与 `pioneer_fx_filter=` … `pioneer_fx_reverb=`；选其他触发按键时行为与以往完全一致。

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

| 对比项 | 官方原厂 / 旧版 | `EngineX OS 5.4.0.3`（SC5000 实测） | 实际效果 |
| :--- | :--- | :--- | :--- |
| **刷机后内置存储占用** | 旧版残留约 `243 MB` | **核心与界面 `17.2 MB`**（含文件系统驱动共 `45.6 MB`） | 腾出约 `200 MB` 内置存储 |
| **空闲可用内存（总 `2 GB`）** | `~680 – 780 MB` | **`1,042 MB` 可用**（后台服务合计 `29.2 MB`） | 多留出 `~260 MB` 可用内存 |
| **Rekordbox U 盘读取耗时** | 首次约 `8 分钟`，重插 `15–24 秒` | **首次插盘 `< 2 秒`**，再次插盘 **`0.03 秒`** | 插入 Rekordbox U 盘即可播放 |
| **Hook 常驻内存（`mlockall` BSS）** | `56.8 MiB`（旧版 EngineX armhf） | **`41.5 MiB`**（armhf） | 净省约 `15.3 MiB` 物理内存；采纳官方 5.4.0 32-tap Kaiser Sinc 重采样 |
| **有线网口速度** | 限制在 `100 Mbps` | **`1 Gbps`** 全双工（Wi-Fi 约 `9–10 MB/s`） | 有线网络传歌更快 |

---

<a id="install"></a>

## 如何安装与升级

### 1. 命令行安装器 `EngineX-Installer`（全系 16 款——原厂二代机首次必用一次）

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-linux-amd64.tar.gz)

解压后在终端运行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux）。安装器自动发现局域网内或处于 USB 固件更新模式的碟机，校验 `SHA256SUMS.txt.sig` 签名并原生刷入 `*-Update.img`，无需安装 Python、fastboot、libusb 或 WSL（Windows 按提示自动绑定微软签名 WinUSB 驱动；Linux USB 访问可能需要 `sudo`）。
**注意**：原厂二代机请先用 Engine DJ 官方更新工具升级到官方 Engine OS 5.4.0 或更新版本（在 `设置 → 关于 / 更新` 查看版本号：安装器要求原厂 `5.4.0+` 并在旧原厂系统上直接停止，二代机启动激活也会执行 5.4.0 BuildID 安全校验），拔下 U 盘与 SD 卡，并在碟机正常运行时备份数据——二代机首次通过 USB 解锁会清空内置存储（若已开启 root SSH，走局域网安装会保留）。`PRIME 4 G2` 与 `SYSTEM ONE` 在 USB 写入完成后需按电源键关机再开机。刷写过程中切勿断电或拔线。

### 2. 一代机——U 盘直接刷入（`*-Update.img`）

下载对应机型的 `*-Update.img`，不改名复制到 FAT32 或 exFAT U 盘根目录，插入碟机后打开 **设置 → 关于 / 更新 → 固件更新模式 → 选项 → USB/SD**：

- **Denon DJ SC5000 Prime**：[`SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**：[`SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**：[`SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**：[`SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**：[`PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**：[`PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**：[`PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**：[`MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. 二代机——统一 `*-Update.img` 与屏幕在线升级（OTA）

原厂二代机先升级到官方 Engine OS `5.4.0+` 并用 `EngineX-Installer` 解锁一次后，即可将下方 `*-Update.img` 放入 FAT32/exFAT U 盘升级，或在联网后点 **设置 → 关于 / 更新 → 更新** 在线升级。已在运行 EngineX `5.3.0.x` 的二代机直接点屏幕 **设置 → 关于 / 更新 → 更新** 即可——`5.4.0.3` 会自动下载、SHA-256 校验并一并刷入官方 Engine OS `5.4.0` 底座（无需接电脑，不丢数据；U 盘放有官方 `<PREFIX>-5.4.0-Update.img` 也可离线完成）。自 `5.4.0.1` 起已彻底退役 legacy `*-Data-Bundle.tar.gz`（#215），Release 精简为 20 个统一工件（`16` 个 `*-Update.img` + `4` 个 `EngineX-Installer`）：

- **Denon DJ SC LIVE 4**：[`SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**：[`SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**：[`PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**：[`PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**：[`MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**：[`MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**：[`PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**：[`SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

### 4. 恢复官方固件与可选电脑端服务

- **恢复官方 Engine OS 5.4.0**：先让碟机启动一次 `5.4.0.3` 并连入与电脑相同的局域网，运行 `Restore-Official-Firmware.bat` / `.command` / `.sh`（`enginex-installer --restore-stock`）。一代机先确认清理缓存，拔下含更新文件的存储设备，进入电脑更新模式（SC5000/SC6000 按住 `MEDIA EJECT + SOURCE + LAYER` 开机；其他一代机按[官方更新说明](https://support.enginedj.com/support/solutions/articles/69000797882)操作），保持供电与 USB 连接直至官方 `5.4.0` 刷入完成；若一代机已卡在原厂 Logo，请先刷入 EngineX 启动一次再恢复。二代机可在 `:8080` 控制台点 `卸载恢复原厂` 或局域网运行 `enginex-installer --uninstall`（保留曲库与设置）。
- **电脑端 Stems 与自建后端（两种模式）**：
  - **模式 A — 一体式服务器**：在 `Debian 12`、`Debian 13` 或 `Ubuntu 24.04`（`amd64`/`arm64`，`systemd`）源码目录运行 `sudo bash deploy/one-click-backend.sh`（默认 `--stems auto`：带 NVIDIA GPU 或至少 `8 GB` 内存时自动选用 `htdemucs`，更小的主机回退到 `hpss`，r2 碟机会跳过仅 `hpss` 的后端并优先用局域网电脑或本机分轨，#238；加 `--stems demucs` 可强制启用 `htdemucs`），同一台主机同时运行登录中继、可选 Apple Music 辅助服务与 Stems 渲染器；只要碟机能访问中继地址，出门演出也能用。用 `enginex-installer --setup-backend` 或 `:8080` 绑定一次即可（默认开启 Quick Tunnel，或加 `--public https://relay.example.com` 接已有 HTTPS 反代）。
  - **模式 B — 拆分部署（轻量中继 + 家用电脑 Stems）**：小主机只跑登录中继与可选 Apple Music 辅助服务：`sudo bash deploy/one-click-backend.sh --stems none`（该模式下中继控制台的 Stems 卡片显示 `离线 / 未连接` 属正常设计；之后不带 `--stems none` 重跑一键脚本即可恢复服务端 Stems，无需重下模型或重置令牌）；同时在同局域网电脑（装好 Python 3）解压安装器并运行 `stems/run-home-worker.command`（macOS 双击）、`./stems/run-home-worker.sh`（macOS/Linux）或 `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`（Windows），打碟期间保持窗口开启，碟机免填 IP 与密码自动发现（仅服务同局域网碟机）。Apple Silicon macOS 支持通过 `--engine auto|torch|mlx` 选择引擎，Windows 支持 `-Engine auto|torch`。
  - **碟机 Stems 处理**：安装后默认使用 `官方引擎`。支持的 64 位机型使用 Engine 签名的官方处理器，32 位机型因没有官方机载处理器而按 `自动`（服务器 → 局域网电脑 → 本机分轨）运行。所有机型都可在 `设置 → 服务 → Stems 分轨方式` 或 `:8080` WebUI 切换为 `自动`、`局域网电脑`、`服务器` 或 `本机分轨`。桌面 worker 在 Apple Silicon 上支持 `--engine auto|torch|mlx`，Windows 支持 `-Engine auto|torch`。
  - **4G/5G 扫码与详情**：手机 4G/5G 扫码登录可在 `http://<deck-ip>:8080` 开启 `Cloudflare Quick Tunnel`（`设置 → 设备 → 远程访问`）或配合上述自建后端；详见 [`deploy/relay-host/README.md`](./deploy/relay-host/README.md)、[在线使用文档](https://enginexdj.com)与 [`CONTRIBUTING.md`](./CONTRIBUTING.md)。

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
<sub>GPL-3.0-or-later · EngineX OS 是独立的开源项目，与 inMusic Brands、Denon DJ、Numark 或 Rane 无关。本仓库不分发任何受版权保护的原厂固件二进制文件。</sub>
</div>

官方 Engine DJ Stems 可由用户自行安装 Engine DJ Desktop 后带入，并通过 Switch Mode 实时切换。详见 [tools/stems/README.md](tools/stems/README.md) 与 [deploy/stems/README.md](deploy/stems/README.md)。EngineX 不打包或下载专有 Stems 文件。
