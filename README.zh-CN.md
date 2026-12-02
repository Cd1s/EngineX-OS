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
- **Rekordbox U 盘直读与 Pro DJ Link**：直读 rekordbox 5/6/7 U 盘（`FAT32`、`exFAT`、`NTFS` 与 Mac `HFS+` 读写；一代机只读 `APFS`），插盘即显示 `Device Library` 歌单并在播放期间后台完成 `OneLibrary` 导入，封面原位直读不拷贝，支持 Hot Cue / Memory Cue / Loop 自动写回、`曲目信息` 编辑 `Genre` / `Label` / `Comment`、`三个文件夹` 各目录顶部显示 `Stems` 行，以及 `配置 → 曲库 → rekordbox 曲库视图`（`三个文件夹` / `合并曲库` / `Device Library` / `OneLibrary`）。`设置 → 服务 → Pro DJ Link` 支持与 CDJ 及电脑 rekordbox 7（`Export` 开 `LINK`）互联、按需加载拍线与 Cue、共享 USB/SD、交接 `MASTER` 并在影子轨或一体机 `线路输入` 通道显示波形。
- **联机视图、波形与四语界面**：`布局 → ENGINEX 视图预设 → 显示联机碟机`（`关 / 开`）切换独立播放机的联机视图：开启后原厂 `布局 → 演出布局 → 碟机`（`2 轨` / `4 轨`）与 `波形`（`2 条波形` / `4 条波形`）相互独立（`2 轨 + 2 条波形` 为双碟机配对，`4 轨 + 2 条波形` 显示四条曲目标题与两条大波形，`4 轨 + 4 条波形` 显示四条波形，所有双路波形下两台均把第 1 轨放在上方），`碟轨角色` 在 `2 轨` 下提供 `自动 / 1 / 2`、在 `4 轨` 下提供全部 7 项，`显示联机碟机` 下方提示会标明本机所用碟轨，两台选同一轨时双方都会警告（配 `显示一体机` / `共享碟轨`；4 轨一体机使用 `联机视图` `原厂 / 线路输入`）。提供 `视图 1`–`视图 5`、`界面缩放`、`热标拍数倒数`、`双栏浏览`（显示 `流派`，或当前排序的 `年份`/`添加日期`/`备注`）、`节拍跳跃打击垫`（独立播放机 `Shift + LOOP`，默认关闭）、`Denon` / `RGB` / `3-Band` 波形（`配置 → 显示 → 波形样式`）与四语切换（`设置 → 设备 → 语言`）。
- **音频、拔盘保护与 Web 控制台**：内置 `配置 → 安全 → 设备拔出保护`（`强行弹出` 或热拔时继续播完已缓存的 150 MiB 内本地曲目）、`0dB 防破音软限幅`、`自动增益`、一代独立播放器 `Hi-Fi 高频补偿输出`、`推子回音`、`PRIME 4 G2` `反转交叉推子`（`设置 → 混音台`）、`PRIME 4` `(PX)` 效果、通道 `FILTER` `先锋风格效果 (Color FX)`、双击效果 `Frequency` 归零 `All Bands`、`SC LIVE 2/4` 屏幕效果路由目标徽章、`先锋效果延时模式 (PX)`、`智能同步`、21 项 DSP 保护、1 Gbps 网口与 `:8080` 控制台（Wi-Fi 传歌、丢歌重定位、Icecast WAV / Shoutcast AAC `直播推流`、`音频欠载（xrun）` 与含 `minimal-club-mode` 的 Mod 中心）。

---

## 5.3.0.5 r2 更新内容（基于 5.3.0.5 底包）

`EngineX OS 5.3.0.5 r2`（标签 `v5.3.0.5-r2`，版本号维持 `5.3.0.5`）基于 `v5.3.0.5-r1` 构建，以下四份清单概览 r2 面向 DJ 的改动（完整条目见 [notes-v5.3.0.5-r2.md](./notes-v5.3.0.5-r2.md)）：

### 1. 修复的原厂 Engine OS 5.3.0 缺陷

- **缩放波形黑屏与音频中断（#336）**：演出中滚动缩放波形不再偶发永久变黑，FLAC 曲目不再中途静音，主输出也不再因爆音静音到重启。
- **Sync 自动循环与 Instant Double（#336）**：跨边界的自动循环在 Sync 下保持对拍，Instant Double 不再误报音质不符，对端重启后自动重连联机状态。
- **Mac 同步曲目与 HFS+ 硬盘（#322、#336）**：Mac 同步的重音或非拉丁文件名不再变红无法加载，干净的 Mac `HFS+` 盘在全系 16 款机型上恢复读写挂载。
- **Wi-Fi 掉线、TIDAL 登出与久用卡顿（#336）**：所有机型重连后保持按接口隔离 ARP 以避免与有线冲突掉线，短暂断网波动不再把 TIDAL 整号登出，长场演出浏览不再掉帧卡顿。
- **USB 录音停录、切层卡顿与弹出提示（#336）**：USB 录音缓冲从 4 秒扩至 24 秒避免慢盘 ~10 分钟断录，消除 4 轨与 2 轨分屏切层卡顿，连续弹出两张盘始终显示失败提示。
- **曲库恢复、封面、历史、Stems 与搜索筛选（#336）**：用自动快照修复损坏或误清歌单、找回 Engine DJ Desktop 5.0.0 隐藏的歌单、保留克隆盘彩色概览波形、支持离线 Dropbox、开启 `隐藏歌名/歌手` 不禁 Stems 实体键，并跨重启保留搜索筛选勾选。

### 2. 修复的 EngineX 自身问题

- **4 轨与 2 轨 Instant Double**：在空轨道按住 `SYNC`（或双击 `LOAD` / 浏览旋钮）跳过静音影子副本，无需先打开 `来源` 即可切到对端磁盘抓歌并在 `1.3–1.7 秒` 内恢复原浏览来源。
- **电动转盘 `Stop Time` 联机生效（#329）**：在 `SC5000M` 和 `SC6000M` 上开启 `显示联机碟机`（4 轨与双碟机配对）时，实体 `Stop Time` 刹车旋钮与 `原厂` 模式同样生效。
- **rekordbox 原位封面、后台导入与热拔 HFS+ 恢复（#253、#301、#328）**：直接原地读取 rekordbox 封面（不拷贝文件），播歌期间在后台完成大型导入，热拔的 256 GB+ Mac `HFS+` 盘经一次健康检查后即可恢复读写。
- **影子轨拍线、Loop、相位条与局域网 Stems 回退（#197、#346）**：流媒体生成完整彩色概览波形，影子轨实时同步拍线编辑（#346）、循环区间与平滑节拍相位条；电脑端分轨断连时由碟机无缝接手完成（#197）。
- **原厂音源恢复与二代 64 位大容量存储（#244、#257、#291、#311、#323、#353、#355）**：保留原厂 `Apple Music`、`Amazon Music` 与 `Dropbox`（并与 `Apple Music (EngineX)` 并存），并将 `PRIME 4 G2` 与 `SYSTEM ONE` 内置存储从 64 MiB 自动在线扩至 ~20.8 GiB。
- **打击垫、TIDAL、列表预览与硬件细节（#316、#325、#326、#332、#337、#344）**：`SC LIVE 2` 4 垫 `STEMS` 固定在 Bank 1，真 TIDAL 移除卡死报错，试听点击限定波形区域（#337），`打击垫亮度` ~0.5 秒生效（#325），重启记住 Wi-Fi/蓝牙关闭（#326），关 `智能同步` 保留手动变速范围（#316），并保护已加载缓存曲目不被清理。

### 3. r2 新增功能与准确菜单路径

- **`配置 → 安全 → 设备拔出保护`**（默认 `开`，与 `:8080` `碟机 → 曲库、网络与系统` 同步）：保护至少 256 MiB 剩余存储，点击 `强行弹出` 或意外拔盘后继续播完已缓存的 150 MiB 以内本地曲目。
- **`布局 → ENGINEX 视图预设 → 显示联机碟机`、`碟轨角色`、`共享碟轨`、`显示一体机` 与 `线路输入`（#329）**：独立播放机开启 `显示联机碟机` 后，原厂 `布局 → 演出布局 → 碟机` 与 `波形` 各自独立切换（`2 轨 + 2 条波形` 为配对视图，`4 轨 + 2 条波形` 显示 4 个曲目标题与 2 条大波形，`4 轨 + 4 条波形` 显示 4 条波形，所有双路波形下两台均将第 1 轨放在上方）；`碟轨角色` 在 `2 轨` 下提供 `自动 / 1 / 2`、在 `4 轨` 下提供全部 7 项，`显示联机碟机` 下方提示会标明本机碟轨，两台同轨时双方均警告（另含 `共享碟轨`、`显示一体机` 与 4 轨一体机 `联机视图 → 线路输入`）。
- **`设置 → 服务 → 云端 → WebDAV` / `NAS` 与 `从另一台设备复制登录信息`（#335）**：支持多组命名 WebDAV 与 NAS 服务器（各自独立列于 `来源`），并可在 `设置 → 设备 → 从另一台设备复制登录信息` 复制账号与服务器设置（支持 `撤销复制的登录信息`）。
- **rekordbox 视图、各文件夹顶部 `Stems` 行、写回与标签编辑（#314、#321、#327）**：新增 `配置 → 曲库 → rekordbox 曲库视图`，32 位机型在 `三个文件夹` 的各目录顶部列出 `Stems` 行，自动写回碟机新增或修改的 Cue 与 Loop（#321），并支持在 `曲目信息` 编辑 `Label`、`Comment` 与 `Genre`（#314）。
- **FX 归零、`SC LIVE 2/4` 效果徽章、`节拍跳跃打击垫` 与 `Shoutcast（AAC）`（#138、#261、#276、#286、#317、#345）**：双击效果 `Frequency` 条复位 `All Bands`（#317），`SC LIVE 2 / 4` 效果栏显示实体选路目标徽章（`1`–`4` / `Main` / `–`，#276），独立播放机新增 `布局 → ENGINEX 视图预设 → 节拍跳跃打击垫`（`Shift + LOOP`，#261/#286），`:8080` `直播推流` 新增 `Shoutcast（AAC）`（`128`/`192`/`320 kbps`、`端口 + 1`，#138/#345）。
- **流媒体排序、平台图标、xrun 计数与 64 位扩展功能（#235、#244、#291、#305、#316）**：全机型流媒体歌单顶栏增加排序按钮与平台图标（#305、#316），`:8080` 新增 `音频欠载（xrun）` 实数统计（#235），`PRIME 4 G2` 与 `SYSTEM ONE` 开启 `配置 → 播放 → 分轨 EQ 模式`、左滑流媒体拆原厂 Stems Pro、21 项 DSP 保护及 `PRIME 4 G2` `反转交叉推子` / `线路输入` 联机。
- **64 位 `PRIME 4 G2` 四通道 `配置 → 播放 → 先锋风格效果 (Color FX)`（#359）**：将 `Spiral`、`Pitch Echo`、`Slip Roll`、`Dub Echo` 与 `Space`（后两者带推子后衰减尾音）映射到 `PRIME 4 G2` 四个通道的 `FILTER` 旋钮，可在 `配置 → 播放 → 先锋风格效果 (Color FX)` 与 `:8080` 网页控制台启用。

### 4. r2 提速项

- **局域网电脑 Stems（#197）**：**SC5000 真机 + Mac mini** 分离 6 分 33 秒曲目仅 **74.8 秒（约 5.3× 实时）**；**碟机降速复刻环境** 5 分钟曲目由 **101.5–103.0 秒降至 35.0–37.9 秒（快 `2.7×–2.9×`）**。
- **rekordbox U 盘与 Mac HFS+ 挂载（#253、#301、#321）**：**SC5000 真机** 双曲库 HFS+ 盘 **545 ms** 挂载，原位读图省去约 **20 分钟（2,267 张封面）** 拷贝，6,000 首曲库按需加载 **1.5 秒**，未改盘写回检查 **125 ms vs. 1.9 秒**；**碟机降速复刻环境** 热拔 256 GB HFS+ **6 ms** 置洁（**10.0 秒** 可写挂载），未改重插 **205–917 ms**。
- **弹出速度**：**SC5000 真机** 重叠弹出后 HFS+ 立即卸载（不再连续 40 秒/30 次失败）；**挂载复刻环境** 弹出检查从 **585 ms 降至 2–5 ms**。
- **切层、节拍相位条、历史挂载与打击垫响应（#325、#336）**：4 波形切层从 **785.5 ms 降至 135 ms（快 `5.8×`）**，影子节拍相位条延迟从 **831.1 ms 降至 55.0 ms（降 `15.1×`）**，2.5 万条历史曲库挂载从 **73.20 ms 降至 3.77 ms（快 `19.4×`）**，无封面轮询 **160 次/分降至 0 次/分**，`打击垫亮度` 硬件响应由最多 **10 秒降至 ~0.5 秒**。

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
| **刷机后内置存储占用** | 旧版残留约 `243 MB` | **核心与界面 `17.2 MB`**（含文件系统驱动共 `45.6 MB`） | 腾出约 `200 MB` 内置存储 |
| **空闲可用内存（总 `2 GB`）** | `~680 – 780 MB` | **`1,042 MB` 可用**（后台服务合计 `29.2 MB`） | 多留出 `~260 MB` 可用内存 |
| **Rekordbox U 盘读取耗时** | 首次约 `8 分钟`，重插 `15–24 秒` | **首次插盘 `< 2 秒`**，再次插盘 **`0.03 秒`** | 插入 Rekordbox U 盘即可播放 |
| **一代机 `Hi-Fi 高频补偿输出`（`48 kHz` @ `20 kHz`）** | `-3.23 dB` 滚降（原厂关闭） | **`-0.01 dB`**（`配置 → 播放 → Hi-Fi 高频补偿输出`） | 补偿 `48 → 96 kHz` 输出级高频滚降 |
| **有线网口速度** | 限制在 `100 Mbps` | **`1 Gbps`** 全双工（Wi-Fi 约 `9–10 MB/s`） | 有线网络传歌更快 |

---

<a id="install"></a>

## 如何安装与升级

### 1. 命令行安装器 `EngineX-Installer`（全系 16 款——原厂二代机首次必用一次）

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-linux-amd64.tar.gz)

解压后在终端运行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux）。安装器自动发现局域网内或处于 USB 固件更新模式的碟机，校验 `SHA256SUMS.txt.sig` 签名并原生刷入 `*-Update.img`，无需安装 Python、fastboot、libusb 或 WSL（Windows 按提示自动绑定微软签名 WinUSB 驱动；Linux USB 访问可能需要 `sudo`）。
**注意**：原厂二代机请先用 Engine DJ 官方更新工具升级到官方 Engine OS 5.3.0 或更新版本（在 `设置 → 关于 / 更新` 查看版本号：仍是 5.0.x 等旧原厂系统的碟机装完后无法开机，安装器发现低于 5.3.0 会直接停止，#311），拔下 U 盘与 SD 卡，并在碟机正常运行时备份数据——二代机首次通过 USB 解锁会清空内置存储（若已开启 root SSH，走局域网安装会保留）。`PRIME 4 G2` 与 `SYSTEM ONE` 在 USB 写入完成后需按电源键关机再开机。刷写过程中切勿断电或拔线。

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
- **电脑端 Stems 与自建后端（两种模式）**：
  - **模式 A — 一体式服务器**：在 `Debian 12`、`Debian 13` 或 `Ubuntu 24.04`（`amd64`/`arm64`，`systemd`）源码目录运行 `sudo bash deploy/one-click-backend.sh`（默认 `--stems auto`：带 NVIDIA GPU 或至少 `8 GB` 内存时自动选用 `htdemucs`，更小的主机回退到 `hpss`，r2 碟机会跳过仅 `hpss` 的后端并优先用局域网电脑或本机分轨，#238；加 `--stems demucs` 可强制启用 `htdemucs`），同一台主机同时运行登录中继、可选 Apple Music 辅助服务与 Stems 渲染器；只要碟机能访问中继地址，出门演出也能用。用 `enginex-installer --setup-backend` 或 `:8080` 绑定一次即可（默认开启 Quick Tunnel，或加 `--public https://relay.example.com` 接已有 HTTPS 反代）。
  - **模式 B — 拆分部署（轻量中继 + 家用电脑 Stems）**：小主机只跑登录中继与可选 Apple Music 辅助服务：`sudo bash deploy/one-click-backend.sh --stems none`（该模式下中继控制台的 Stems 卡片显示 `离线 / 未连接` 属正常设计；之后不带 `--stems none` 重跑一键脚本即可恢复服务端 Stems，无需重下模型或重置令牌）；同时在同局域网电脑（装好 Python 3）解压安装器并运行 `stems/run-home-worker.command`（macOS 双击）、`./stems/run-home-worker.sh`（macOS/Linux）或 `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`（Windows），打碟期间保持窗口开启，碟机免填 IP 与密码自动发现（仅服务同局域网碟机）。
  - **碟机 Stems 选择与回退顺序**：每首歌按「① 已配置的 `htdemucs` 后端（仅 `hpss`、正忙、`--stems none` 或 5 秒超时则跳过）→ ② 同局域网自动发现的 `htdemucs` 电脑服务 → ③ 本机基础分轨」依次尝试（远程中途断连/卡住会由本机接手完成，#197；状态见 `配置 → 曲库` 与 `设置 → 关于 / 更新`）。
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
<sub>MIT License · EngineX OS 是独立的开源项目，与 inMusic Brands、Denon DJ、Numark 或 Rane 无关。本仓库不分发任何受版权保护的原厂固件二进制文件。</sub>
</div>
