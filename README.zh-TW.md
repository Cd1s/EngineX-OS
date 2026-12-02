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

- **4 軌 Stems 分軌**：在本機、rekordbox 資料夾或串流曲目上向左滑即可拆出人聲、旋律、貝斯、鼓組四軌並歸入 `Stems` 清單（對串流曲目拆分軌優先使用空閒播放機，不覆蓋已預備曲目）。可透過打擊墊或通道 EQ 旋鈕（`設定檔 → 播放 → 分軌 EQ 模式` 或 `Shift + Cue`）控制，支援本機頻譜分軌（基礎音質）或區域網路電腦執行 `htdemucs` 高音質分軌（`PRIME 4 G2` 與 `SYSTEM ONE` 在本機與串流曲目上皆使用官方 Stems Pro 並開啟 `分軌 EQ 模式`）。
- **7 大串流音源與 WebDAV/NAS**：來源選單內建 TIDAL、網易雲音樂、Spotify、Deezer、SoundCloud、Beatport 與 `Apple Music (EngineX)`（保留原廠 `Apple Music`），支援手機掃碼登入、FLAC / 320 kbps 音質切換（`設定 → 服務 → 串流音質`）、分平台快取、跨音源搜尋 `設定檔 → 曲庫 → OmniSource（在串流中顯示 USB/SD）` 與全機型歌單排序按鈕。`設定 → 服務 → 雲端` 管理多組 `WebDAV` 與 `NAS` 伺服器（各自獨立列於 `來源` 並跨 Engine Link 分享），`設定 → 裝置 → 從另一台裝置複製登入資訊` 可憑 `裝置代碼` 在播放機間複製登入與伺服器。
- **Rekordbox 隨身碟直讀與 Pro DJ Link**：直讀 rekordbox 5/6/7 隨身碟（`FAT32`、`exFAT`、`NTFS` 與 Mac `HFS+` 讀寫；一代機唯讀 `APFS`），插碟即顯示 `Device Library` 歌單並在播放期間於背景完成 `OneLibrary` 匯入，封面原位直讀不拷貝，支援 Hot Cue / Memory Cue / Loop 自動寫回、`曲目資訊` 編輯 `Genre` / `Label` / `Comment`、`三個資料夾` 各資料夾頂端顯示 `Stems` 列，以及 `設定檔 → 曲庫 → rekordbox 曲庫檢視`（`三個資料夾` / `合併曲庫` / `Device Library` / `OneLibrary`）。`設定 → 服務 → Pro DJ Link` 支援與 CDJ 及電腦 rekordbox 7（`Export` 開 `LINK`）互聯、依需求載入拍線與 Cue、分享 USB/SD、交接 `MASTER` 並在影子軌或一體機 `線路輸入` 通道顯示波形。
- **聯機視圖、波形與四語介面**：`版面 → ENGINEX 視圖預設 → 顯示聯機碟機`（`關 / 開`）切換獨立播放機的聯機視圖：開啟後原廠 `版面 → 演出配置 → 播放機`（`2 軌` / `4 軌`）與 `波形`（`2 條波形` / `4 條波形`）各自獨立（`2 軌 + 2 條波形` 為雙播放機配對，`4 軌 + 2 條波形` 顯示四條曲目標題與兩條大波形，`4 軌 + 4 條波形` 顯示四條波形，所有雙軌波形版面下兩台皆將第 1 軌置於上方），`碟軌角色` 於 `2 軌` 下提供 `自動 / 1 / 2`、於 `4 軌` 下提供全部 7 項，`顯示聯機碟機` 下方提示會標明本機所用碟軌，兩台選用同一軌時雙方皆會發出警告（配 `顯示一體機` / `共享碟軌`；4 軌一體機使用 `聯機視圖` `原廠 / 線路輸入`）。提供 `視圖 1`–`視圖 5`、`介面縮放`、`熱標拍數倒數`、`雙欄瀏覽`（顯示 `曲風`，或目前排序的 `年份`/`新增日期`/`備註`）、`節拍跳躍打擊墊`（獨立播放機 `Shift + LOOP`，預設關閉）、`Denon` / `RGB` / `3-Band` 波形（`設定檔 → 顯示 → 波形樣式`）與四語切換（`設定 → 裝置 → 語言`）。
- **音訊、拔碟保護與 Web 主控台**：內建 `設定檔 → 安全 → 儲存裝置拔除保護`（`強制退出` 或熱拔時繼續播完已快取的 150 MiB 內本機曲目）、`0dB 防破音軟限幅`、`自動增益`、一代獨立播放機 `Hi-Fi 高頻補償輸出`、`推桿回音`、`PRIME 4 G2` `反轉交叉推桿`（`設定 → 混音器`）、`PRIME 4` `(PX)` 效果、通道 `FILTER` `先鋒風格效果 (Color FX)`、雙擊效果 `Frequency` 歸零 `All Bands`、`SC LIVE 2/4` 螢幕效果路由目標徽章、`先鋒效果延遲模式 (PX)`、`智慧同步`、21 項 DSP 保護、1 Gbps 網口與 `:8080` 主控台（Wi-Fi 傳歌、遺失重新定位、Icecast WAV / Shoutcast AAC `直播推流`、`音訊欠載（xrun）` 與含 `minimal-club-mode` 的 Mod 中心）。

---

## 5.3.0.5 r2 更新內容（基於 5.3.0.5 底包）

`EngineX OS 5.3.0.5 r2`（標籤 `v5.3.0.5-r2`，版本號維持 `5.3.0.5`）基於 `v5.3.0.5-r1` 打造，以下四份清單概覽 r2 面向 DJ 的異動（完整條目見 [notes-v5.3.0.5-r2.md](./notes-v5.3.0.5-r2.md)）：

### 1. 修復的原廠 Engine OS 5.3.0 缺陷

- **縮放波形黑畫面與音訊中斷（#336）**：演出中捲動縮放波形不再偶發永久黑畫面，FLAC 曲目不再中途靜音，主輸出也不再因爆音靜音到重開機。
- **Sync 自動循環與 Instant Double（#336）**：跨邊界的自動循環在 Sync 下維持對拍，Instant Double 不再誤報音質不符，對端重開機後自動重連聯機狀態。
- **Mac 同步曲目與 HFS+ 硬碟（#322、#336）**：Mac 同步的重音或非拉丁檔名不再變紅無法載入，乾淨的 Mac `HFS+` 碟於全系 16 款機型上恢復讀寫掛載。
- **Wi-Fi 斷線、TIDAL 登出與久用卡頓（#336）**：所有機型重連後保持依介面隔離 ARP 以避免與有線衝突斷線，短暫斷網波動不再把 TIDAL 整號登出，長場演出瀏覽不再掉幀卡頓。
- **USB 錄音停錄、切層卡頓與退出提示（#336）**：USB 錄音緩衝自 4 秒擴至 24 秒避免慢碟 ~10 分鐘斷錄，消除 4 軌與 2 軌分割切層卡頓，連續退出兩張碟始終顯示失敗提示。
- **曲庫復原、封面、歷史、Stems 與搜尋篩選（#336）**：以自動快照修復損壞或誤清歌單、找回 Engine DJ Desktop 5.0.0 隱藏的歌單、保留複製碟彩色概覽波形、支援離線 Dropbox、開啟 `隱藏歌名/歌手` 不禁 Stems 實體鍵，並跨重啟保留搜尋篩選勾選。

### 2. 修復的 EngineX 自身問題

- **4 軌與 2 軌 Instant Double**：於空軌道按住 `SYNC`（或雙擊 `LOAD` / 瀏覽旋鈕）略過靜音影子副本，無需先開啟 `來源` 即可切至對端磁碟抓歌並於 `1.3–1.7 秒` 內恢復原瀏覽來源。
- **電動轉盤 `Stop Time` 聯機生效（#329）**：於 `SC5000M` 與 `SC6000M` 開啟 `顯示聯機碟機`（4 軌與雙碟機配對）時，實體 `Stop Time` 煞車旋鈕與 `原廠` 模式同樣生效。
- **rekordbox 原位封面、背景匯入與熱拔 HFS+ 復原（#253、#301、#328）**：直接原地讀取 rekordbox 封面（不複製檔案），播放期間於背景完成大型匯入，熱拔的 256 GB+ Mac `HFS+` 碟經一次健康檢查後即可恢復讀寫。
- **影子軌拍線、Loop、相位條與區域網路 Stems 回退（#197、#346）**：串流產生完整彩色概覽波形，影子軌即時同步拍線編輯（#346）、循環區間與平滑節拍相位條；電腦端分軌斷線時由播放機無縫接手完成（#197）。
- **原廠音源恢復與二代 64 位元大容量儲存（#244、#257、#291、#311、#323、#353、#355）**：保留原廠 `Apple Music`、`Amazon Music` 與 `Dropbox`（並與 `Apple Music (EngineX)` 並存），並將 `PRIME 4 G2` 與 `SYSTEM ONE` 內建儲存自 64 MiB 自動線上擴至 ~20.8 GiB。
- **打擊墊、TIDAL、清單預覽與硬體細節（#316、#325、#326、#332、#337、#344）**：`SC LIVE 2` 4 墊 `STEMS` 固定於 Bank 1，真 TIDAL 移除卡住報錯，試聽點擊限定波形區域（#337），`打擊墊亮度` ~0.5 秒生效（#325），重啟記住 Wi-Fi/藍牙關閉（#326），關 `智慧同步` 保留手動變速範圍（#316），並保護已載入快取曲目不被清理。

### 3. r2 新增功能與準確選單路徑

- **`設定檔 → 安全 → 儲存裝置拔除保護`**（預設 `開`，與 `:8080` `碟機 → 曲庫、網路與系統` 同步）：保護至少 256 MiB 剩餘儲存，點選 `強制退出` 或意外拔碟後繼續播完已快取的 150 MiB 以內本機曲目。
- **`版面 → ENGINEX 視圖預設 → 顯示聯機碟機`、`碟軌角色`、`共享碟軌`、`顯示一體機` 與 `線路輸入`（#329）**：獨立播放機開啟 `顯示聯機碟機` 後，原廠 `版面 → 演出配置 → 播放機` 與 `波形` 各自獨立切換（`2 軌 + 2 條波形` 為配對視圖，`4 軌 + 2 條波形` 顯示 4 個曲目標題與 2 條大波形，`4 軌 + 4 條波形` 顯示 4 條波形，所有雙軌波形版面下兩台皆將第 1 軌置於上方）；`碟軌角色` 於 `2 軌` 下提供 `自動 / 1 / 2`、於 `4 軌` 下提供全部 7 項，`顯示聯機碟機` 下方提示會標明本機碟軌，兩台同軌時雙方皆警告（另含 `共享碟軌`、`顯示一體機` 與 4 軌一體機 `聯機視圖 → 線路輸入`）。
- **`設定 → 服務 → 雲端 → WebDAV` / `NAS` 與 `從另一台裝置複製登入資訊`（#335）**：支援多組命名 WebDAV 與 NAS 伺服器（各自獨立列於 `來源`），並可於 `設定 → 裝置 → 從另一台裝置複製登入資訊` 複製帳號與伺服器設定（支援 `復原複製的登入資訊`）。
- **rekordbox 檢視、各資料夾頂端 `Stems` 列、寫回與標籤編輯（#314、#321、#327）**：新增 `設定檔 → 曲庫 → rekordbox 曲庫檢視`，32 位元機型於 `三個資料夾` 的各資料夾頂端列出 `Stems` 列，自動寫回播放機新增或修改的 Cue 與 Loop（#321），並支援於 `曲目資訊` 編輯 `Label`、`Comment` 與 `Genre`（#314）。
- **FX 歸零、`SC LIVE 2/4` 效果徽章、`節拍跳躍打擊墊` 與 `Shoutcast（AAC）`（#138、#261、#276、#286、#317、#345）**：雙擊效果 `Frequency` 條復位 `All Bands`（#317），`SC LIVE 2 / 4` 效果欄顯示實體選路目標徽章（`1`–`4` / `Main` / `–`，#276），獨立播放機新增 `版面 → ENGINEX 視圖預設 → 節拍跳躍打擊墊`（`Shift + LOOP`，#261/#286），`:8080` `直播推流` 新增 `Shoutcast（AAC）`（`128`/`192`/`320 kbps`、`埠 + 1`，#138/#345）。
- **串流排序、平台圖示、xrun 計數與 64 位元擴充功能（#235、#244、#291、#305、#316）**：全機型串流歌單頂欄新增排序按鈕與平台圖示（#305、#316），`:8080` 新增 `音訊欠載（xrun）` 即時統計（#235），`PRIME 4 G2` 與 `SYSTEM ONE` 開啟 `設定檔 → 播放 → 分軌 EQ 模式`、左滑串流拆原廠 Stems Pro、21 項 DSP 保護及 `PRIME 4 G2` `反轉交叉推桿` / `線路輸入` 聯機。
- **64 位元 `PRIME 4 G2` 四通道 `設定檔 → 播放 → 先鋒風格效果 (Color FX)`（#359）**：將 `Spiral`、`Pitch Echo`、`Slip Roll`、`Dub Echo` 與 `Space`（後兩者具推桿後衰減尾音）映射至 `PRIME 4 G2` 四個通道的 `FILTER` 旋鈕，可於 `設定檔 → 播放 → 先鋒風格效果 (Color FX)` 與 `:8080` 網頁主控台啟用。

### 4. r2 提速項

- **區域網路電腦 Stems（#197）**：**SC5000 實機 + Mac mini** 分離 6 分 33 秒曲目僅 **74.8 秒（約 5.3× 即時）**；**碟機降速複刻環境** 5 分鐘曲目自 **101.5–103.0 秒降至 35.0–37.9 秒（快 `2.7×–2.9×`）**。
- **rekordbox 隨身碟與 Mac HFS+ 掛載（#253、#301、#321）**：**SC5000 實機** 雙曲庫 HFS+ 碟 **545 ms** 掛載，原位讀圖省去約 **20 分鐘（2,267 張封面）** 拷貝，6,000 首曲庫依需求載入 **1.5 秒**，未異動寫回檢查 **125 ms vs. 1.9 秒**；**碟機降速複刻環境** 熱拔 256 GB HFS+ **6 ms** 標潔（**10.0 秒** 可寫掛載），未異動重插 **205–917 ms**。
- **退出速度**：**SC5000 實機** 重疊退出後 HFS+ 立即卸載（不再連續 40 秒/30 次失敗）；**掛載複刻環境** 退出檢查自 **585 ms 降至 2–5 ms**。
- **切層、節拍相位條、歷史掛載與打擊墊回應（#325、#336）**：4 波形切層自 **785.5 ms 降至 135 ms（快 `5.8×`）**，影子節拍相位條延遲自 **831.1 ms 降至 55.0 ms（降 `15.1×`）**，2.5 萬筆歷史曲庫掛載自 **73.20 ms 降至 3.77 ms（快 `19.4×`）**，無封面輪詢 **160 次/分降至 0 次/分**，`打擊墊亮度` 硬體回應自最多 **10 秒降至 ~0.5 秒**。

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
<sub>視圖 1–5、熱標拍數倒數、介面縮放、雙欄瀏覽、節拍跳躍打擊墊、顯示聯機碟機與共享碟軌</sub>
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
| **刷機後內建儲存佔用** | 舊版殘留約 `243 MB` | **核心與介面 `17.2 MB`**（含檔案系統驅動共 `45.6 MB`） | 騰出約 `200 MB` 內建儲存 |
| **閒置可用記憶體（總 `2 GB`）** | `~680 – 780 MB` | **`1,042 MB` 可用**（背景服務合計 `29.2 MB`） | 多留出 `~260 MB` 可用記憶體 |
| **Rekordbox 隨身碟讀取耗時** | 首次約 `8 分鐘`，重插 `15–24 秒` | **首次插碟 `< 2 秒`**，再次插碟 **`0.03 秒`** | 插入 Rekordbox 隨身碟即可播放 |
| **一代機 `Hi-Fi 高頻補償輸出`（`48 kHz` @ `20 kHz`）** | `-3.23 dB` 滾降（原廠關閉） | **`-0.01 dB`**（`設定檔 → 播放 → Hi-Fi 高頻補償輸出`） | 補償 `48 → 96 kHz` 輸出級高頻滾降 |
| **有線網路孔速度** | 限制在 `100 Mbps` | **`1 Gbps`** 全雙工（Wi-Fi 約 `9–10 MB/s`） | 有線網路傳歌更快 |

---

<a id="install"></a>

## 如何安裝與升級

### 1. 命令列安裝器 `EngineX-Installer`（全系 16 款——原廠二代機首次必用一次）

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.3.0.5-linux-amd64.tar.gz)

解壓後於終端機執行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux）。安裝器自動探索區域網路內或處於 USB 韌體更新模式的播放機，校驗 `SHA256SUMS.txt.sig` 簽章並原生刷入 `*-Update.img`，無需安裝 Python、fastboot、libusb 或 WSL（Windows 按提示自動綁定微軟簽章 WinUSB 驅動；Linux USB 存取可能需要 `sudo`）。
**注意**：原廠二代機請先用 Engine DJ 官方更新工具升級至官方 Engine OS 5.3.0 或更新版本（在 `設定 → 關於 / 更新` 查看版本號：仍是 5.0.x 等舊原廠系統的播放機安裝後無法開機，安裝程式發現低於 5.3.0 會直接停止，#311），拔下隨身碟與 SD 卡，並在播放機正常執行時備份資料——二代機首次透過 USB 解鎖會清空內建儲存（若已開啟 root SSH，走區域網路安裝會保留）。`PRIME 4 G2` 與 `SYSTEM ONE` 在 USB 寫入完成後需按電源鍵關機再開機。刷寫過程中切勿斷電或拔線。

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
- **電腦端 Stems 與自建後端（兩種模式）**：
  - **模式 A — 一體式伺服器**：在 `Debian 12`、`Debian 13` 或 `Ubuntu 24.04`（`amd64`/`arm64`，`systemd`）原始碼目錄執行 `sudo bash deploy/one-click-backend.sh`（預設 `--stems auto`：備有 NVIDIA GPU 或至少 `8 GB` 記憶體時自動選用 `htdemucs`，較小的主機退回 `hpss`，r2 播放機會略過僅 `hpss` 的後端並改用區域網路電腦或本機分軌，#238；加 `--stems demucs` 可強制啟用 `htdemucs`），同一台主機同時執行登入中繼、選配 Apple Music 輔助服務與 Stems 渲染器；只要播放機能連上中繼位址，外出演出也能使用。以 `enginex-installer --setup-backend` 或 `:8080` 綁定一次即可（預設開啟 Quick Tunnel，或加 `--public https://relay.example.com` 接既有 HTTPS 反向代理）。
  - **模式 B — 拆分部署（輕量中繼 + 家用電腦 Stems）**：小主機只跑登入中繼與選配 Apple Music 輔助服務：`sudo bash deploy/one-click-backend.sh --stems none`（此模式下中繼主控台的 Stems 卡片顯示 `離線 / 未連線` 屬正常設計；之後不帶 `--stems none` 重跑一鍵腳本即可恢復伺服器 Stems，無需重下模型或重設權杖）；同時於同區域網路電腦（預裝 Python 3）解壓安裝器並執行 `stems/run-home-worker.command`（macOS 雙擊）、`./stems/run-home-worker.sh`（macOS/Linux）或 `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`（Windows），打碟期間保持視窗開啟，播放機免填 IP 與密碼自動探索（僅服務同區域網路播放機）。
  - **播放機 Stems 選擇與退回順序**：每首曲目依「① 已設定的 `htdemucs` 後端（僅 `hpss`、忙碌中、`--stems none` 或 5 秒逾時則跳過）→ ② 同區域網路自動探索的 `htdemucs` 電腦服務 → ③ 本機基礎分軌」依序嘗試（遠端中途斷線/卡住會由本機接手完成，#197；狀態見 `設定檔 → 曲庫` 與 `設定 → 關於 / 更新`）。
  - **4G/5G 掃碼與詳情**：手機以 4G/5G 掃碼登入時，可在 `http://<deck-ip>:8080` 開啟 `Cloudflare Quick Tunnel`（`設定 → 裝置 → 遠端存取`）或搭配上述自建後端；詳見 [`deploy/relay-host/README.md`](./deploy/relay-host/README.md)、[線上使用文件](https://enginexdj.com)與 [`CONTRIBUTING.md`](./CONTRIBUTING.md)。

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
