<div align="center">

<img src="./docs/assets/hero-banner-zh-TW.svg" alt="EngineX OS 5.3.0.5" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-30363d?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-00e676?style=for-the-badge" alt="繁體中文"></a>

<br>

**[核心功能](#features)** · **[下載與安裝](#install)** · **[實機畫面](#gallery)** · **[效能對比](#benchmarks)** · **[讚賞支持](#sponsor)**

**線上使用文件**：<https://enginexdj.com> · **路線圖**：<https://enginexdj.com/#roadmap>

</div>

<br>

**EngineX OS 5.3.0.5** 是基於官方 Engine OS 5.3.0+ 建置的客製系統，支援天龍 Denon DJ、Numark 與 Rane 共 16 款獨立設備：

| 世代 | 架構 | 機型（板號） |
| :--- | :--- | :--- |
| 一代機，8 款 | 32 位元（ARM） | `SC5000 Prime`（JP07）· `SC5000M Prime`（JP08）· `PRIME GO`（JP11）· `SC6000 Prime`（JP13）· `SC6000M Prime`（JP14）· `PRIME 4`（JC11）· `PRIME 2`（JC16）· `Mixstream Pro`（NH08） |
| 二代機，6 款 | 32 位元（ARM） | `PRIME 4+`（JC11S）· `PRIME GO+`（JP11S）· `SC LIVE 2`（JP20）· `SC LIVE 4`（JP21）· `Mixstream Pro Go`（NH10）· `Mixstream Pro+`（NH08S） |
| 二代機，2 款 | 64 位元（ARM64） | `PRIME 4 G2`（JP24）· `Rane SYSTEM ONE`（RMZ2） |

16 款機型統一使用 `*-Update.img` 升級包。一代機直接用隨身碟刷入；二代機首次連接電腦執行一次 `EngineX-Installer` 解鎖 `.img` 升級鏈，之後同樣用隨身碟或螢幕線上更新（見[如何安裝與升級](#install)）。

---

<a id="features"></a>

## 核心功能

- **4 軌 Stems 分軌**：在本機或串流曲目上向左滑即可拆出人聲、旋律、貝斯、鼓組四軌並歸入側邊欄 `Stems` 清單（對串流曲目拆分軌時會優先使用空閒播放機，不覆蓋已載入曲目）。可透過打擊墊或通道 EQ 旋鈕（`設定檔 → 播放 → 分軌 EQ 模式` 或 `Shift + Cue`）控制各軌，支援播放機本機分軌（基礎音質）或呼叫同區域網路電腦執行 `htdemucs` 高音質分軌（`PRIME 4 G2` 與 `SYSTEM ONE` 在本機與串流曲目上皆使用官方 Stems Pro，並開啟 `分軌 EQ 模式`）。
- **7 大串流音源與 WebDAV/NAS**：來源選單內建 TIDAL、網易雲音樂、Spotify、Deezer、SoundCloud、Beatport 與 `Apple Music (EngineX)`（保留原廠 `Apple Music`），支援手機掃碼登入、FLAC / 320 kbps 音質切換（`設定 → 服務 → 串流音質`）、分平台本機快取、跨音源聯合搜尋 `設定檔 → 曲庫 → OmniSource（在串流中顯示 USB/SD）`，並在全機型串流歌單顯示排序按鈕。`設定 → 服務 → 雲端` 新增多組命名 `WebDAV` 與 `NAS` 伺服器（於 `來源` 中各自獨立列出並可透過 Engine Link 分享），`設定 → 裝置 → 從另一台裝置複製登入資訊` 可透過 `裝置代碼` 在播放機間複製登入與伺服器設定。
- **Rekordbox 隨身碟直讀與 Pro DJ Link**：直讀 rekordbox 5/6/7 匯出的隨身碟（支援 `FAT32`、`exFAT`、`NTFS` 與 Mac `HFS+` 讀寫；不支援 `APFS`），插碟即顯示 `Device Library` 歌單與曲目並於背景播放期間完成 `OneLibrary` 匯入，支援 Hot Cue / Memory Cue / Loop 自動寫回、於播放機 `曲目資訊` 編輯 `Genre` / `Label` / `Comment`，以及 `設定檔 → 曲庫 → rekordbox 曲庫檢視`（`三個資料夾` / `合併曲庫` / `Device Library` / `OneLibrary`）。`設定 → 服務 → Pro DJ Link` 支援與 CDJ 及電腦 rekordbox 7（`Export` 模式開啟 `LINK`）互聯、依需求載入拍線與 Cue、分享 USB/SD、交接 `MASTER`，並在影子軌或 `線路輸入`（`Line In`）通道顯示 CDJ 或聯機 EngineX 波形。
- **聯機視圖、波形樣式與四語介面**：`版面 → ENGINEX 視圖預設 → 聯機視圖` 讓獨立播放機在 `原廠`、`雙碟機配對` 與 `4 軌` 之間切換（四軌模式下可用 `顯示一體機`、原廠模式下可用 `共享碟軌` 與聯機一體機分享畫面），並讓 4 軌一體機（`PRIME 4`、`PRIME 4+`、`SC LIVE 4`、`PRIME 4 G2`）在 `原廠` 與 `線路輸入` 之間切換，提供 5 組儲存視圖（`視圖 1`–`視圖 5`）、`介面縮放`、`熱標拍數倒數`、`節拍跳躍打擊墊`（Mixstream 系列及四款獨立播放機 `Shift + LOOP`，獨立播放機預設關閉）、`Denon` / `RGB` / `3-Band` 波形（`設定檔 → 顯示 → 波形樣式`），以及繁體中文、简体中文、English、Español 免重啟切換（`設定 → 裝置 → 語言`）。
- **音訊保護、一體機效果與 Web 主控台**：內建 `0dB 防破音軟限幅`、`自動增益`、一代獨立播放機 `Hi-Fi 高頻補償輸出`（`設定檔 → 播放 → Hi-Fi 高頻補償輸出`）、`推桿回音`、`PRIME 4 G2` `反轉交叉推桿`（`設定 → 混音器`）、`PRIME 4` `(PX)` 硬體效果、通道 `FILTER` 旋鈕效果 `設定檔 → 播放 → 先鋒風格效果 (Color FX)`、一體機上雙擊效果的 `Frequency` 條回到 `All Bands`、`先鋒效果延遲模式 (PX)`、控制中心智慧同步、21 項即時 DSP 保護、1 Gbps Gigabit 有線網路，以及 `:8080` 網頁主控台（傳歌、重新定位、WAV `直播推流`、`音訊欠載（xrun）` 計數與含 `minimal-club-mode` 的 Mod 外掛中心）。

---

## 5.3.0.5 更新內容

- **原生安裝器與簽章更新**：`EngineX-Installer` 無需安裝 Python、fastboot、libusb 或 WSL 即可透過 USB 刷寫，在 Windows 下辨識處於韌體更新模式的 `PRIME 4 G2`，且安裝器與螢幕線上更新皆校驗 `SHA256SUMS.txt.sig` 簽章（#255、#239）。
- **恢復官方韌體**：`Restore-Official-Firmware` 可恢復原廠 Engine OS 5.3.0；回退原廠前請先啟動一次 5.3.0.5 並正常關機。
- **HFS+ 磁碟讀寫**：通過唯讀檢查的 Mac `HFS+` 隨身碟與 SD 卡在全部 16 款機型上以讀寫方式掛載，Engine 可直接在磁碟上儲存曲庫、Cue 與 Loop。
- **電腦 rekordbox Link、依需求載入與一體機聯動**：`設定 → 服務 → Pro DJ Link` 合併原有的兩個開關，與 CDJ-3000 聯機不再提示舊版韌體，將電腦 rekordbox 7（`Export` 模式）列為播放機音源並透過 Engine Link 依需求載入拍線、Cue 與封面（#198、#300），同時於 `版面 → ENGINEX 視圖預設` 新增 4 軌一體機的 `聯機視圖 → 線路輸入`、4 軌播放機的 `顯示一體機` 與原廠版面播放機的 `共享碟軌`（#329）。
- **影子軌顯示、串流總覽波形與平滑相位條**：為串流曲目產生真實總覽波形，從來源播放機或外接磁碟 `m.db` 分享串流分析結果使影子軌同步顯示波形，雙機同步下影子拍線偏移保持於 ±3 ms 內，影子軌 `PhaseMeter` 指針於推播間隙平滑滑動，來源播放機即時修改拍線後影子軌原地更新（#346），且僅跟隨來源位置而不實際播放以降低 CPU 佔用。
- **rekordbox 即時讀取與高速重匯**：雙曲庫 rekordbox 隨身碟插碟即顯示 `Device Library` 曲目與歌單而無需等待 `OneLibrary` 金鑰衍生（HFS+ 於約 10–12 秒磁碟檢查後剩餘時間視窗內同樣立即顯示），背景匯入可於播放期間繼續完成並自動清除遭中斷工作的殘留狀態，重新匯出僅更新異動歌單與曲目而不複製數 GB 波形（#253、#301），背景匯入或提前載入期間的播放機編輯完整保留（#328），插碟時一次性修復遭原廠覆寫的 rekordbox 列，並可於 `設定檔 → 曲庫 → rekordbox 曲庫檢視` 切換 `三個資料夾`、`合併曲庫`、`Device Library` 或 `OneLibrary`。
- **Rekordbox 拍線對齊**：為 Pro DJ Link、隨身碟與影子軌的 MP3 與 AAC/M4A 統一拍線起點偏移規則，舊轉換曲目自動重新對齊一次並保留播放機上的編輯。
- **rekordbox Cue 寫回**：在播放機上修改的 Hot Cue、Memory Cue 與 Loop 會於停止編輯後及退出時自動寫回可寫 rekordbox 隨身碟/SD 卡，並在 `/.enginex-backup/` 儲存備份（亦可於 `:8080` 網頁主控台 `擴充 → 寫回 Hot Cue / Loop 到 rekordbox 隨身碟` 手動觸發，#271、#321）。
- **曲目資料編輯**：在播放機 `曲目資訊` 中用原廠鍵盤直接編輯 `Genre`、`Label` 與 `Comment`；佇列中的改動會安全寫回 Engine 曲庫與 rekordbox 6/7 匯出（#314）。
- **隨身碟曲庫安全保護與掛載修復**：當字元集不符等原因導致大量檔名無法讀取時，曲庫更新不會改動任何資料；掛載時自動清理 `PlaylistEntity` 重複與孤立紀錄、支援按需復原 Desktop 5.0.0 剝離的歌單旗標、將本機完整的 Dropbox 離線曲目轉為本機曲目、保護雙碟同 UUID 總覽縮圖，並於日誌輸出單行掛載修復摘要（#336）。
- **通道 FILTER 旋鈕 Color FX 與 FX Frequency 雙擊復位**：修復 32 位元一體機通道 `FILTER` 旋鈕的 vtable 槽位與置中初值，使 `設定檔 → 播放 → 先鋒風格效果 (Color FX)` 下的 `Spiral`、`Pitch Echo`、`Slip Roll`、`Dub Echo` 與 `Space` 穩定生效，並在一體機上支援雙擊效果的 `Frequency` 條回到 `All Bands`（#317）。
- **Hi-Fi 高頻補償輸出**：為第一代 SC5000 / SC6000 獨立播放機新增可選的高頻補償，預設關閉，位於 `設定檔 → 播放 → Hi-Fi 高頻補償輸出`（#172）。
- **自動增益餘量與防削波**：將安靜曲目提升至約 `-4.4 dBFS` 並提供削波保護以減少泵動，`設定檔 → 播放` 中的開關名稱簡化為 `自動增益`。
- **串流圖示、WebDAV/NAS 與裝置間分享登入**：保留原廠 `Apple Music` 並以 `Apple Music (EngineX)` 區分（#323），在瀏覽清單與離線歌單顯示曲目實際所屬平台圖示（#305），全機型串流歌單顯示排序按鈕，串流拆 Stems 優先使用空閒播放機，支援 `enginex-amd` 快取 Apple Music 無損音訊與指定 Spotify 比對音源，在 `設定 → 服務 → 雲端` 新增可命名多組 `WebDAV` 與 `NAS` 伺服器（掃碼或 `手動輸入`，各伺服器獨立進入 `來源` 並跨 Engine Link 分享，支援 Cloudreve/OpenList `/dav/` 自動辨識、跨來源重導與長度偵測，#335），並於 `設定 → 裝置 → 從另一台裝置複製登入資訊` 支援以 `裝置代碼` 複製與 `復原複製的登入資訊`。
- **藍牙喇叭輸出來源**：為已配對的藍牙喇叭選擇播放的碟位或混音匯流排（`設定 → 裝置 → 藍牙 → 輸出來源`）。
- **碟機間複製設定**：經區域網路在兩台播放機間確認並複製設定，隨身碟儲存設定檔時也包含 EngineX 設定（`設定 → 裝置 → 從另一台裝置複製設定`，#205）。
- **Mixstream、4 墊與獨立播放機 Beat Jump 打擊墊**：於 `SC5000` / `SC5000M` / `SC6000` / `SC6000M` 新增 `Shift + LOOP` 跳拍打擊墊模式（由 `版面 → ENGINEX 視圖預設 → 節拍跳躍打擊墊` 開啟，四款獨立播放機預設關閉），於 Mixstream Pro / Pro+ / Pro Go 的 `版面 → ENGINEX 視圖預設` 提供 `Pitch Bend 按鍵改為 Beat Jump` 與 `FX 槽位 1–4`（#261、#286）並於 `設定檔 → 播放` 提供 `分軌 EQ 模式`，同時使 Mixstream 與 `PRIME GO` 上 Stems 保持在第 1 頁、按 `CUE` 返回熱標頁。
- **PRIME 4 效果器與一體機控制**：`PRIME 4` 瀏覽效果時保持彈窗開啟並新增 `Jet Flanger (PX)` 與更長的 `Reverb` 尾音，全部一體機支援 `推桿回音`，電動轉盤支援 4 軌視圖（#195、#207、#258、#263、#285）。
- **64 位元 `PRIME 4 G2` 與 `SYSTEM ONE`（Batch 1）**：兩款機型皆開啟 `設定檔 → 播放 → 分軌 EQ 模式` 與串流 Stems 支援，`PRIME 4 G2` 開啟 `設定 → 混音器 → 反轉交叉推桿`，並啟用全部 21 項 64 位元 AZ04 即時 DSP 保護。
- **分側反轉轉盤方向**：單轉盤機型或雙轉盤機型左右兩側可獨立反轉轉盤方向（`設定 → 裝置 → 反轉轉盤方向`，#213）。
- **推桿整數 BPM 平台與熱標倒數**：`設定檔 → 顯示 → BPM 小數位數` 設為 `2` 時在整數 BPM 處提供推桿平台，熱標拍數倒數按拍線跳變（#151）。
- **本機與串流 Stems**：不連電腦時採用保留立體聲的頻譜分軌，串流分軌按「藝人 - 標題」命名並存入私有分區，電腦端支援 RTX 50 系顯示卡（#238、#243）。
- **Web 主控台、遠端存取、xrun 計數與 Mod**：改版 `:8080` 主控台，新增關於頁掃碼、更清楚的登入錯誤訊息（#344）、`碟機 → 曲庫、網路與系統 → 音訊欠載（xrun）` 計數（#235）、Cloudflare Quick Tunnel（`設定 → 裝置 → 遠端存取`）、可選 HTTPS（`:8443`）、演出曲目表 CSV/文字匯出、`遠端載入（區域網路 API）`、`cpu-ram-monitor` Mod、`minimal-club-mode` `1.2.2` 重開機持久化與 `deploy/one-click-backend.sh` 一鍵後端（#242、#268、#281、#296）。
- **西班牙語介面與高速 SD 卡**：新增 `Español` 西班牙語介面（`設定 → 裝置 → 語言`，#282），並在 RK3288 機型上提供實驗性 50 MHz 高速 SD 卡開關（`設定 → 裝置 → 高速 SD 卡模式`）。
- **播放、串流與硬體修復**：設定開關單點即生效並持久化搜尋篩選欄位（#336），`智慧同步` 關閉後保留手動調整的變速範圍（#316），Wi-Fi 與藍牙重開機保留關閉狀態（#326），`打擊墊亮度` 立即生效（#325），Auto Loop 跨循環節拍鎖相與縮放波形不再永久黑畫面（#336），FLAC 假同步頭與錄音緩衝 / 主輸出清洗保護（#336），Instant Double 誤報音質不符與 `隱藏歌名/歌手` 保留 Stems 修復（#336），背景服務隔離至 CPU3（#236），修復 `PRIME 4` 載入曲目卡頓（#298）、全機型關閉 Wi-Fi 省電（#309）、二代機持久化儲存 SSH 密碼（#299）、登入 Engine DJ 帳號導致串流斷線（#304）、恢復一體機 `Shift + View` 切換及隨身碟設定檔匯入詢問。
- **開機自動瀏覽唯一本機磁碟**：全部 16 款機型在開機僅接有一個本機磁碟時（含稍晚掛載的磁碟）自動瀏覽並載入曲庫，不再每次彈出音源清單；感謝 @sklempert（#315）。
- **仍在推進中（尚未併入本版）**：影子軌 Loop 顯示、略過 HFS+ 掛載前 ~10–12 秒磁碟檢查（目前仍先檢查再啟動 `rb-bridge`），以及 64 位元機型（`PRIME 4 G2` / `SYSTEM ONE`）其餘後續批次功能（Color FX 旋鈕、Reverb 尾音與 rekordbox 依需求/影子軌分析）。

---

<a id="gallery"></a>

## 實機畫面

<table>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/12-4deck-shadow.png" width="100%" alt="四軌聯機與影子波形"><br>
<b>四軌聯機視圖與影子波形</b><br>
<sub>本機雙層音軌配合另一台播放機的即時影子軌</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/22-paired-player.png" width="100%" alt="雙碟機配對 2 軌視圖"><br>
<b>雙碟機配對 2 軌視圖（SC5000 / SC6000）</b><br>
<sub>本機目前 Layer 在上，配對碟機目前 Layer 在下</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/01-deck-stems-official-pads.png" width="100%" alt="4 軌 Stems 播放"><br>
<b>4 軌 Stems 分軌與 3-Band 波形</b><br>
<sub>主畫面顯示 Vocal、Melody、Bass、Drums 分軌控制</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/02-library-native-stems-list.png" width="100%" alt="曲庫 Stems 清單"><br>
<b>曲庫側邊欄 Stems 清單</b><br>
<sub>已分軌曲目歸入側邊欄歌單</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/03-sources-5-streaming-platforms.png" width="100%" alt="7 大串流音源"><br>
<b>來源選單內建 7 大串流</b><br>
<sub>TIDAL · 網易雲 · Spotify · Deezer · SoundCloud · Beatport · Apple Music (EngineX)</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/04-streaming-qr-login.png" width="100%" alt="手機掃碼登入"><br>
<b>手機 QR Code 登入</b><br>
<sub>手機掃碼登入帳號並同步歌單</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/08-control-center.png" width="100%" alt="控制中心"><br>
<b>下拉控制中心</b><br>
<sub>量化、智慧刷碟、波形樣式與智慧同步開關</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/11-layout-manager.png" width="100%" alt="版面頁視圖 1–5"><br>
<b>版面頁（視圖 1–5 與 EngineX 視圖預設）</b><br>
<sub>視圖 1–5、熱標拍數倒數、介面縮放、節拍跳躍打擊墊、聯機視圖與共享碟軌</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/05-streaming-playlists-bpm-swipe.png" width="100%" alt="串流歌單 BPM 與調性"><br>
<b>BPM 與調性預覽 + 左滑拆 Stems</b><br>
<sub>載入前查看 BPM 與調性，向左滑拆分軌</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/06b-preferences-device.png" width="100%" alt="裝置設定"><br>
<b>裝置設定選單</b><br>
<sub>語言、打擊墊亮度、電源、複製設定、複製登入資訊與高速 SD 卡模式</sub>
</td>
</tr>
<tr>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/06-preferences-enginex-github-update.png" width="100%" alt="螢幕線上升級"><br>
<b>設定 → 關於 / 更新：螢幕線上升級</b><br>
<sub>點擊螢幕「更新」按鈕下載並安裝新版本</sub>
</td>
<td width="50%" align="center" valign="top">
<img src="./docs/assets/screenshots/zh-TW/07-bluetooth-audio.png" width="100%" alt="藍牙音訊輸入與輸出"><br>
<b>藍牙音訊輸入與輸出</b><br>
<sub>連接手機播放或將播放機聲音輸出至藍牙喇叭</sub>
</td>
</tr>
</table>

---

<a id="benchmarks"></a>

## 效能與佔用對比（SC5000 實測）

| 對比項 | 官方原廠 / 舊版 | `EngineX OS 5.3.0.5`（SC5000 實測） | 實際效果 |
| :--- | :--- | :--- | :--- |
| **刷機包大小 (`*-Update.img`)** | 官方 5.3.0：`147.79 MB` | **`151.44 MB`**（SC6000 `151.58 MB`，PRIME 4 `151.52 MB`） | 比官方原廠大 `3.64 MB` |
| **刷機後 `/data` 佔用** | 舊版殘留約 `243 MB` | **核心與介面 `17.2 MB`**（含檔案系統驅動共 `45.6 MB`） | 騰出約 `200 MB` 內建儲存 |
| **閒置可用記憶體（總 `2 GB`）** | `~680 – 780 MB` | **`1,042 MB` 可用**（背景服務合計 `29.2 MB`） | 多留出 `~260 MB` 可用記憶體 |
| **Rekordbox 隨身碟讀取耗時** | 首次約 `8 分鐘`，重插 `15–24 秒` | **首次插碟 `< 2 秒`**，再次插碟 **`0.03 秒`** | 插入 Rekordbox 隨身碟即可播放 |
| **一代機 `Hi-Fi 高頻補償輸出`（`48 kHz` @ `20 kHz`）** | `-3.23 dB` 滾降（原廠關閉） | **`-0.01 dB`**（`設定檔 → 播放 → Hi-Fi 高頻補償輸出`） | 補償 `48 → 96 kHz` 輸出級高頻滾降 |
| **有線網路孔速度** | 限制在 `100 Mbps` | **`1 Gbps`** 全雙工（Wi-Fi 約 `9–10 MB/s`） | 有線網路傳歌更快 |

---

<a id="install"></a>

## 如何安裝與升級

### 1. 命令列安裝器 `EngineX-Installer`（全系 16 款——原廠二代機首次必用一次）

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-windows-amd64.zip)
- [macOS Apple Silicon M1–M4](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-linux-amd64.tar.gz)

解壓後於終端機執行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux）。安裝器自動探索區域網路內或處於 USB 韌體更新模式的播放機，校驗 `SHA256SUMS.txt.sig` 簽章並原生刷入 `*-Update.img`，無需安裝 Python、fastboot、libusb 或 WSL（Windows 按提示自動綁定微軟簽章 WinUSB 驅動；Linux USB 存取可能需要 `sudo`）。
**注意**：原廠二代機請先用 Engine DJ 官方更新工具升級至官方 Engine OS 5.3.0 或更新版本（在 `設定 → 關於 / 更新` 查看版本號：仍是 5.0.x 等舊原廠系統的播放機安裝後無法開機，安裝程式發現低於 5.3.0 會直接停止，#311），拔下隨身碟與 SD 卡，並在播放機正常執行時備份資料——二代機首次透過 USB 解鎖會清空內建 `/data` 分區（若已開啟 root SSH，走區域網路安裝會保留 `/data`）。`PRIME 4 G2` 與 `SYSTEM ONE` 在 USB 寫入完成後需按電源鍵關機再開機。刷寫過程中切勿斷電或拔線。

### 2. 一代機——隨身碟直接刷入（`*-Update.img`）

下載對應機型的 `*-Update.img`，不改名複製到 FAT32 或 exFAT 隨身碟根目錄，插入播放機後開啟 **設定 → 關於 / 更新 → 韌體更新模式 → 選項 → USB/SD**：

- **Denon DJ SC5000 Prime**：[`SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.3.0.5-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**：[`SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.3.0.5-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**：[`SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.3.0.5-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**：[`SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.3.0.5-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**：[`PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.3.0.5-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**：[`PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.3.0.5-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**：[`PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.3.0.5-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**：[`MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. 二代機——統一 `*-Update.img` 與螢幕線上升級（OTA）

二代機用 `EngineX-Installer` 解鎖一次後（或已安裝舊版 EngineX 開機自動解鎖後），即可將下方 `*-Update.img` 放入 FAT32/exFAT 隨身碟升級，或在連網後點 **設定 → 關於 / 更新 → 更新** 線上升級（5.3.0.5 Release 仍保留 `*-Data-Bundle.tar.gz`，供 `5.3.0.2` / `5.3.0.3` 二代機線上升級並自動解鎖 `.img`，`5.3.0.6+` 起徹底退役；5.3.0.4 及更早版本請先升至 5.3.0.5 以啟用簽章校驗）：

- **Denon DJ SC LIVE 4**：[`SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.3.0.5-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**：[`SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.3.0.5-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**：[`PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.3.0.5-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**：[`PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.3.0.5-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**：[`MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**：[`MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.3.0.5-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**：[`PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.3.0.5-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**：[`SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.3.0.5-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

### 4. 恢復官方韌體與選配電腦端服務

- **恢復官方 Engine OS 5.3.0**：先讓播放機啟動一次 5.3.0.5 並連入與電腦相同的區域網路，執行 `Restore-Official-Firmware.bat` / `.command` / `.sh`（`enginex-installer --restore-stock`）。第一代機型先確認清理快取，拔除含更新檔案的儲存裝置，進入電腦更新模式（SC5000/SC6000 按住 `MEDIA EJECT + SOURCE + LAYER` 開機；其他第一代機型依[官方更新說明](https://support.enginedj.com/support/solutions/articles/69000797882)操作），保持供電與 USB 連線直到官方 5.3.0 刷入完成；若第一代機型已停在原廠 Logo，請先刷入 EngineX 啟動一次再恢復。第二代機型可在 `:8080` 主控台點 `解除安裝恢復原廠` 或區域網路執行 `enginex-installer --uninstall`（保留曲庫與設定）。
- **電腦端 Stems、串流與中繼**：於同區域網路電腦解壓安裝器後執行 `./stems/run-home-worker.sh`（macOS/Linux）或 `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`（Windows）即可啟用 `htdemucs` 高音質分軌。手機以 4G/5G 掃碼登入時，可在 `http://<deck-ip>:8080` 開啟 `Cloudflare Quick Tunnel`（`設定 → 裝置 → 遠端存取`），或於 Debian 12+ / Ubuntu 24.04+ 主機執行 `sudo bash deploy/one-click-backend.sh` 部署自建中繼、Stems 與 `enginex-amd` Apple Music 後端並以 `enginex-installer --setup-backend` 綁定播放機。詳見 [`deploy/relay-host/README.md`](./deploy/relay-host/README.md)、[線上使用文件](https://enginexdj.com)與 [`CONTRIBUTING.md`](./CONTRIBUTING.md)。

---

<a id="sponsor"></a>

## 讚賞與支持

<table>
<tr>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-wechat.jpg" height="260" alt="微信讚賞碼"><br>
<b>微信讚賞碼</b><br>
<sub>微信掃碼讚賞</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-binance-pay.jpg" height="260" alt="Binance Pay 收款碼"><br>
<b>幣安支付 (Binance Pay)</b><br>
<sub>幣安 ID：<code>565380652</code>（0 手續費）</sub>
</td>
<td width="33%" align="center" valign="top">
<img src="./docs/assets/sponsor-evm-usdt.jpg" height="260" alt="USDT EVM 收款碼"><br>
<b>USDT / USDC（EVM 鏈）</b><br>
<sub><code>0x35e0c53dd887b37cd5db0064291f7c5a7442bc91</code></sub>
</td>
</tr>
</table>

<div align="center">
<sub>MIT License · EngineX OS 是獨立的開源專案，與 inMusic Brands、Denon DJ、Numark 或 Rane 無關。本儲存庫不散佈任何受版權保護的原廠韌體二進位檔案。</sub>
</div>
