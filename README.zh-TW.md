<div align="center">

<img src="./docs/assets/hero-banner-zh-TW.svg" alt="EngineX OS 5.4.0.3" width="100%">

<br>

<a href="./README.md"><img src="https://img.shields.io/badge/English-30363d?style=for-the-badge" alt="English"></a>
<a href="./README.zh-CN.md"><img src="https://img.shields.io/badge/%E7%AE%80%E4%BD%93%E4%B8%AD%E6%96%87-30363d?style=for-the-badge" alt="简体中文"></a>
<a href="./README.zh-TW.md"><img src="https://img.shields.io/badge/%E7%B9%81%E9%AB%94%E4%B8%AD%E6%96%87-00e676?style=for-the-badge" alt="繁體中文"></a>

<br>

**[核心功能](#features)** · **[下載與安裝](#install)** · **[實機畫面](#gallery)** · **[效能對比](#benchmarks)** · **[讚賞支持](#sponsor)**

**線上使用文件**：<https://enginexdj.com> · **路線圖**：<https://enginexdj.com/#roadmap>

</div>

<br>

**EngineX OS 5.4.0.3** 是基於官方 Engine OS 5.4.0 建置的客製系統，支援天龍 Denon DJ、Numark 與 Rane 共 16 款獨立設備：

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
- **Rekordbox 隨身碟直讀與 Pro DJ Link**：直讀 rekordbox 5/6/7 隨身碟（`FAT32`、`exFAT`、`NTFS` 與 Mac `HFS+` 讀寫；一代機 `5.4.0.1+` 與二代 32 位元機唯讀 `APFS`），插碟即顯示 `Device Library` 歌單並在播放期間於背景完成 `OneLibrary` 匯入，封面原位直讀不拷貝，支援 Hot Cue / Memory Cue / Loop 自動寫回、`曲目資訊` 編輯 `Genre` / `Label` / `Comment`、`三個資料夾` 各資料夾頂端顯示 `Stems` 列，以及 `設定檔 → 曲庫 → rekordbox 曲庫檢視`（`三個資料夾` / `合併曲庫` / `Device Library` / `OneLibrary`）。`設定 → 服務 → Pro DJ Link` 支援與 CDJ、XDJ-AZ 及電腦 rekordbox 7（`Export` 開 `LINK`）互聯、依需求載入拍線與 Cue、分享 USB/SD、交接 `MASTER` 並在影子軌或一體機 `線路輸入` 通道顯示波形。
- **聯機視圖、波形與四語介面**：`版面 → ENGINEX 視圖預設 → 顯示聯機碟機`（`關 / 開`）切換獨立播放機的聯機視圖：開啟後原廠 `版面 → 演出配置 → 播放機`（`2 軌` / `4 軌`）與 `波形`（`2 條波形` / `4 條波形`）各自獨立（`2 軌 + 2 條波形` 為雙播放機配對，`4 軌 + 2 條波形` 顯示四條曲目標題與兩條大波形，`4 軌 + 4 條波形` 顯示四條波形，所有雙軌波形版面下兩台皆將第 1 軌置於上方），`碟軌角色` 於 `2 軌` 下提供 `自動 / 1 / 2 / 3 / 4`、於 `4 軌` 下提供全部 9 項，`顯示聯機碟機` 下方提示會標明本機所用碟軌，兩台選用同一軌時雙方皆會發出警告（配 `顯示一體機` / `共享碟軌`；4 軌一體機使用 `聯機視圖` `原廠 / 線路輸入`）。提供 `視圖 1`–`視圖 5`、`介面縮放`、`熱標拍數倒數`、`雙欄瀏覽`（顯示 `曲風`，或目前排序的 `年份`/`新增日期`/`備註`）、`節拍跳躍打擊墊`（獨立播放機 `Shift + LOOP`，預設關閉）、`Denon` / `RGB` / `3-Band` 波形（`設定檔 → 顯示 → 波形樣式`）與四語切換（`設定 → 裝置 → 語言`）。
- **音訊、拔碟保護與 Web 主控台**：內建 `設定檔 → 安全 → 儲存裝置拔除保護`（`強制退出` 或熱拔時繼續播完已快取的 150 MiB 內本機曲目）、`0dB 防破音軟限幅`、`自動增益`、`推桿回音`、`PRIME 4 G2` `反轉交叉推桿`（`設定 → 混音器`）、`PRIME 4` `(PX)` 效果、通道 `FILTER` `全域 Color FX 風格`、雙擊效果 `Frequency` 歸零 `All Bands`、`SC LIVE 2/4` 螢幕效果路由目標徽章、`先鋒效果延遲模式 (PX)`、`智慧同步`、21 項 DSP 保護、1 Gbps 網口與 `:8080` 主控台（Wi-Fi 傳歌、遺失重新定位、Icecast WAV / Shoutcast AAC `直播推流`、`音訊欠載（xrun）` 與含 `minimal-club-mode` 的 Mod 中心）。

DMX Studio 的選用 MaestroDMX 整合透過 OSC 跟隨已加上標記的曲目。音訊、乙太網路、DMX 和選用的 Xone:96 MIDI 接線請參閱 [MaestroDMX 設定指南](docs/mods/src/dmx-studio/README.md#maestrodmx-setup)。

---

**社群外掛：** 在 [Mod 社群](https://enginexdj.com/#mods) 核對適用版本與機型。支援直接下載的主控台也可開啟「擴充 → EngineX Mod 外掛中心 → 社群外掛下載」。下載只會將壓縮檔儲存到瀏覽器，安裝需另行上傳。

## 5.4.0.3 更新內容（基於官方 Engine OS 5.4.0）

### 5.4.0.3 核心變更

- **r2：** 播放時可分析同一個磁碟上的資料夾或歌單，正在播放的曲目會略過。曲庫可寫入後自動儲存待寫入的結果，BeatGridX 載入曲目時可直接使用。連線碟機載入時顯示來源碟機的速度。修正 Mixstream 殘響選擇及匯出歌單分析問題（#460–462）。

- **混合隨身碟（#458）**：預設不將 rekordbox 匯入既有的 Engine 曲庫。[如何允許合併、備份或在單一隨身碟停用橋接](docs/REKORDBOX-MIXED-DRIVES.md#繁體中文)。

- **啟動更快更穩、慢速 USB 錄音卡死修復**：在 `/data` 保留 Qt/Mesa 著色器快取（上限 48 MiB，當機、安全模式、升級與 UI 包變更時清除），UI 包改用單一記憶體映射索引（可回退到散檔），減少暖啟動守護與準備服務的 fork，隱藏彈窗延遲建構，並固定 4 Deck QML 時間戳使編譯後的 QML 跨重啟保留。向慢速 FAT32 USB 錄音時，停止、強制退出與關機不再卡死（髒頁限額、`STOPPING...` / `SLOW DRIVE...` 提示、15 秒關機看門狗）。Engine Link TCP 通訊端加入有界 keepalive 與逾時（#360）。
- **分析引擎可選：Engine（預設）或 BeatGridX（PR #445、#290）**：在 `設定檔 → 曲庫 → 分析引擎`（`Engine` / `BeatGridX`；`:8080` Web 主控台 `碟機顯示與音訊` 中有同一選項）選擇由誰分析尚未分析過的曲目。預設 `Engine`，結果與原廠完全相同。選 `BeatGridX` 後，在播放機上首次載入一首從未分析過的曲目時由 BeatGridX 接手：部分播放機的進度條小波形可能會延遲顯示（#460），BPM、拍線與調性直接寫入 Engine 曲庫；BeatGridX 來不及完成時自動交還 Engine 自己分析，整首曲目可能比只用 Engine 更久。切換選項不會重新分析任何曲目，已有 Engine 或 rekordbox 分析的曲目、已鎖定或手動改過的拍線、Cue 與 Loop 都不會被更動。BeatGridX（156 KB 模型，取代 5.4.0.2 的 `Beat This!`）支援 Engine 能播放的全部格式，MP3 的分析時間已接近 WAV。批次分析：`檔案`（`Files`）的 `分析` 按鈕、選取外接磁碟歌單時新增的 `分析歌單` 按鈕，以及 Web 主控台 `擴充 → 分析曲庫曲目`（檔案、資料夾或歌單）皆使用所選的分析引擎，串流曲目會略過。恆定 BPM 的 rekordbox 拍線壓縮為直線段，BPM 顯示不再跳動（PR #441）。*（待實機確認）*
- **二代 32 位機 `APFS` 唯讀（PR #370）**：`SC LIVE 4`、`SC LIVE 2`、`PRIME 4+`、`PRIME GO+`、`Mixstream Pro+`、`Mixstream Pro Go` 透過與一代機相同的靜態 `apfs-fuse` 以唯讀方式掛載 Mac `APFS` 磁碟。`PRIME 4 G2` 與 `SYSTEM ONE` 的核心沒有 FUSE，不支援。
- **官方 Stems 工作端**：新增 `official` Stems 後端與 Switch Mode（PR #440），使用你自己安裝的 Engine DJ Desktop 中的 `stems-processor`；EngineX 絕不打包或下載。網易雲左滑 Stems 在 `aac2` 驗證失敗時不再退回本機分軌，左滑下載在 FLAC 與 MP3 320k 模式均可用。
- **Stems 管理與 `再次分析？` 提示**：`:8080` Web 主控台的 `曲庫 → Stems 管理` 列出隨身碟與播放機上的所有 `.stems` 檔案（`掃描 / 重新整理`），並標明產生者：EngineX、播放機本身或 Engine DJ Desktop；可依磁碟機或來源篩選，也可依標題、藝人、路徑或檔名搜尋。勾選曲目後按 `重新分析`（刪除 Stems 後重新產生）或 `刪除`（只刪除）。由播放機透過 Engine 自帶的刪除並重新產生流程執行，已載入碟軌的曲目不會處理，主控台會把每個請求顯示為等待播放機、進行中、完成、失敗或已跳過。Engine DJ Desktop 產生的 Stems 仍會顯示，確認警告後可被取代。在播放機上，將已有 Stems 的本機曲目向左滑並點按 `重新分析`，在任何歌單中都會詢問 `再次分析？`（`取消` / `再次分析`），確認後刪除該曲目的 Stems 並重新分析，不再毫無反應。
- **播放機 Stems 清單操作與分軌來源標記**：合併曲庫、Device Library 和 OneLibrary 中的 `Stems` 與磁碟根目錄開啟同一清單。已分軌曲目向左滑為 `重新分析`，向右滑為 `刪除 Stems`；兩者都會先確認，曲目載入任一碟軌時拒絕執行，完成後給出提示，`刪除 Stems` 只刪除不重新分析。`設定檔 → 曲庫` 在 `Show Stems List` 前新增 `Stems 分軌方式`（與 `設定 → 服務` 中為同一選項）。每首已分軌曲目的 Stems 圖示上帶一個小標記，說明 Stems 由誰產生：`HTDemucs`、`HPSS`（EngineX 分軌）、`Engine`（經 EngineX 呼叫的官方處理器）、`本機`（播放機原廠分軌）或 `桌面版`（Engine DJ Desktop）。*（待實機確認）*
- **音源與串流**：OneDrive 與 Google Drive 使用你自己的 OAuth 應用，免 SSH（#348、#349）；Deezer 家庭方案子帳號（#442）；串流歌單排序與列內速度/調性（#438）；Pro DJ Link 的 rekordbox 資料夾逐層開啟並讀取 Cue 與波形（#434）；外接磁碟資料夾的 `分析` 按鈕（#290）；修復 Beatport 離線庫/登入卡住（#451）與 `PRIME 4 G2` 切到 Beatport 當機（#435）。
- **播放機介面與硬體**：精細調速模式改為需 `Shift` + `-` 與 `+`（PR #452、#449）；`隱藏 Roll 三連音`（`Hide Roll Triplets`）在 Engine 重啟提示後生效（#448）；`同步保護容差`（`Sync Guard Tolerance`）真正生效（#447）；`LC6000` 可經 USB 集線器使用（#436，hook 功能 `lc6000-usb-hub`）；PRIME 4 + 雙 SC5000 的單碟角色 `3` 與 `4`（#433）；32 位 DJFx 播放機的 Pioneer 風格 `PX` 效果（#342）；電池冷啟動使用電池亮度設定（#350）。
- **Color FX：新增重新製作的 `New` 引擎，`Classic` 更順暢**：`設定檔 → 播放 → Color FX 引擎`（`Color FX Engine`，`:8080` Web 主控台中也有）可選 `經典`（`Classic`，預設，即先前版本的 Color FX）或 `新引擎`（`New`）。`New` 在通道 `FILTER` 旋鈕上使用 12 個重新製作的效果處理器，並在 `全域 Color FX 風格` 與各鍵 `Color FX：<鍵>` 清單中原有的 `Spiral`、`Pitch Echo`、`Slip Roll`、`Dub Echo`、`Space`、`Filter` 之後加入 `Jet`、`Crush`、`Echo`、`Noise`、`Pitch`、`Reverb`、`Sweep`、`Gate Comp` 與 `Auto Tune`；隨時可以切回 `Classic`。`Classic` 本身也改進了：依播放機實測渲染速率運作（同一旋鈕位置在 44.1、48 與 96 kHz 下聽感相同），`Filter` 是從原廠中位頻段接入的連續諧振濾波器，快速轉動、首次轉動以及從 `Filter` 切到 `Space` 都不再有爆音或突發聲。僅限帶混音台的一體機（獨立播放機沒有通道 `FILTER` 旋鈕）。*（待實機試聽）*
- **MIXSTREAM PRO 系列的 `Reverb` 濾波效果恢復出聲**：`Mixstream Pro`、`Mixstream Pro+` 與 `Mixstream Pro Go` 上，原廠 Engine 從未建立通道 `FILTER` 旋鈕的 `Reverb` Sweep FX，選取後沒有聲音。EngineX 現在像其他機型一樣建立它：只作用於這三款機型各自的 Engine 版本，遇到任何不認得的位元組都保持原廠程式碼不變。其他 Sweep FX、Beat FX 與其他機型均不受影響。*（待在 MIXSTREAM PRO 實機試聽）*
- **SYSTEM ONE 直立螢幕設定頁完整顯示（#453）**：`版面` 頁的 `視圖 1`–`視圖 5` 一列在 800×1280 直立螢幕的 `SYSTEM ONE` 上放不下時改為兩列，`儲存視圖`、各列開關與 `介面縮放` 不再被擠出螢幕。所有 EngineX 設定頁的分頁、按鈕與文字都在最小與最大 `介面縮放`、四種語言下逐頁檢查過，西班牙語的 PX 列與 `設定檔` 子分頁不再重疊或截斷。橫向且縮放不超過 100% 時，這一列與原廠完全相同。*（待 SYSTEM ONE 實機確認）*
- **Mod Hub 與打包**：社群 Mod `splash-manager` v1.0.3（#170），Mod Hub 瀏覽器驗證與播放機安裝器一致，關機時回收影子副本工作執行緒，SoundCloud web-ID 快取與 `dbhealer` 忙碌警告（PR #392 其餘部分）；兩次 SoundCloud 權杖更新重疊時以最後啟動的成功更新為準，不論哪個先完成（#392），串流請求卡住時有時限（TIDAL 閘道代理、清單取得、封面嵌入與媒體下載逾時即放棄，不再掛起，#336），安裝器與資料包輔助程式附帶 `legacy_names.py`（PR #439）。
- **社群致謝**：PR #452 by Lewinator56，PR #439 by syntrociety，PR #370 by Mikefluff，PR #392 by Djpd66。同時感謝所有回報上述問題的使用者。

### 5.4.0.2 核心變更

- **音訊偏移引擎（`pkg/offsetengine`）與內建 `Beat This!` AI 拍線引擎（`v2s2.ebgw`）**：將所有 rekordbox 與 Engine 音訊偏移統一收口至實測時間線規則（涵蓋 Fraunhofer VBRI MP3、`udta` 前置 M4A 預熱延遲、MP3 前置雜訊位元組重同步與依規則版本錨定的一次性重算），並內建純 Go `Beat This!`（`v2s2.ebgw`）神經網路拍點/重拍分析與拍線稽核修復鏈路。
- **網頁主控台播放紀錄與 Prepare 清單（#268）、Apple Music 邊下邊播（#362）與 rekordbox 熱標/記憶迴圈回寫修復（#381）**：新增依本機/Pro DJ Link 隔離的遠端播放紀錄與 Prepare 清單載入；Apple Music 改為邊下載解碼邊串流播放，無須等待整首解碼；修復 rekordbox Hot Cue 與 Memory Loop 刪除及回寫語意。
- **四軌/介面/硬體多項修復（#339、#358、#383、#384、#424、#432、#433）與可選 `usb-4ch-mixer` 官方 Mod（DJM-450）**：修復 PRIME 4 + 雙 SC5000 四軌對應（#433）、AZ04（PRIME 4 G2 / SYSTEM ONE）切換 EngineX 分軌後的 Stems 介面顯示（#432）、拍線編輯重繪掉幀（#358）、Mixstream Beat FX `Amount` 預設 50% 與切效記憶（#424）、NH10 藍牙後 Jog 轉盤失靈（#339）、Hot Cue 模式參數箭頭一鍵人聲/伴奏 Stems（#383）、Beatport 歌單優先與 `[Chart] ` 前綴（#384），並新增支援 Pioneer DJM-450 USB 4 聲道模式的 `usb-4ch-mixer` 官方 Mod 及無鎖 4 聲道音訊 SHM 擷取（`tap4.h`）。
- **修復 Engine 5.4.0 切層（Layer Switch）卡頓**：於 `Deck.qml` 維持 `layer.enabled: false` 同時保留暗化透明度，徹底消除 2 軌與 4 軌版面切換 Layer 時的離屏 FBO / 場景圖（`QQuickShaderEffectSource` / `Stems30x30`）重建卡頓。
- **Stems 預設改回官方引擎、免重啟即時切換與 Apple Silicon HTDemucs 修復（#427、#430）**：安裝後 `Stems 分軌方式` 預設 `官方引擎`（64 位元機型呼叫原廠官方引擎，32 位元機型自動退回 `Auto`），全系 16 款機型皆可在不重啟 Engine 的情況下切換 `官方引擎` / `自動` / `區域網路電腦` / `伺服器` / `本機分軌`，並修復 Apple Silicon PyTorch/MLX HTDemucs 隨機偏移視窗裁切。
- **Color FX 新增「依濾波效果按鍵」獨立風格（#420、PR #429）**：支援為每個實體 Sweep FX 按鍵分別指定先鋒風格 Color FX，雙通道互不干擾，旋鈕轉動中切換按鍵無爆音平滑過渡。
- **短推桿精細調速模式（#426、PR #428）與 Mixstream 介面修復（#422、#425）**：為 Mixstream 等短推桿機型新增 `精細調速模式` 與 `精細調速範圍`（含四語介面與 Mixstream 專屬 WebUI / 跨機設定複製）；修復 Mixstream 碟軌圖示 Beat Jump 浮層（對齊 `Overlay.overlay`）及 NH10 於 100% 縮放下熱標倒數遮擋速度百分比的問題。
- **SC LIVE 4 無線 StageLinQ / 逾時設定、Remote Load 過渡提示與 5.4.0 離線串流辨識修復（PR #367、#368、#388、#389）**：為 SC LIVE 4 新增 `stagelinq-wlan` 與可調 `stagelinq-timeout`，在碟軌波形上顯示 Remote Load 過渡提示，並不再將 Engine 5.4.0 離線串流來源誤判為第二顆可移除磁碟。
- **一體機直播推流擷取麥克風（#390）與低取樣率藍牙 SBC 抗混疊濾波（#403、PR #411）**：一體機直播推流（`/live.wav`）透過無鎖內部主匯流排擷取麥克風聲音（自動排除 `JP21` 打包格式並帶靜音/異常退回）；16/32 kHz 藍牙 SBC 輸出加入即時安全低通濾波。
- **SC6000 觸控螢幕初始化自動重試（PR #385）、二代機升底可復原（#396、#398）與 SMB 巢狀目錄瀏覽（PR #386）**：SC6000 啟動 Engine 前對失敗的 I2C 觸控探針執行限次限時（8 秒）重試；二代機一鍵自動升官方 5.4.0 底座在偵測、刷寫與重開機邊界皆可安全回滾或復原；SMB NAS 支援 4 層巢狀目錄掃描並過濾符號連結與系統資料夾。
- **RMZ2 直螢幕排版、掃碼頁國際化與穩定性加固（#254、#371、#384、#399–#402、#419、#421）**：修復 Rane SYSTEM ONE（`RMZ2`）直螢幕控制中心與登入彈窗裁切；`enginex-relay` 掃碼登入頁預設英文並支援簡/繁中語言協商；升級自動清理過期 QML 快取、暫存標記與舊版 Mod 覆蓋（#421）；修復單錨點拍線與 OneLibrary FastCues 解碼（#419）、Wi-Fi 傳歌並行防覆蓋與目標磁區剩餘空間保護（#399、#400）、Mod QML 原子備份（#401）、PRIME 4 FX 延遲確認保新（#402）、TIDAL 直連配對（#371）、rekordbox `exportExt.pdb` MyTag 與顏色解析、Pro DJ Link `PWAV`/`PWV4`/`PWV6` 概覽波形匯出及 USB MIDI 映射外掛 v1.2.0（#254）。

### 5.4.0.1 底座更新回顧

- **官方 Engine OS 5.4.0 底座**：全系 16 款機型升級至官方 Engine OS `5.4.0`（`5.4.0`、`5.4.0-sclive4`、`5.4.0-az04`），安裝器要求原廠 `5.4.0+`，徹底清理不再維護的 `5.0.4` 與 `5.3.0` 舊相容程式碼。
- **採納官方高頻修復，移除 `#172` 高頻補償**：官方 5.4.0 原生切換至 32-tap Kaiser Sinc `FFmpegResampler`，直接消除舊版 `48 → 96 kHz` Catmull-Rom 高頻滾降；移除 EngineX 的 `#172` Hi-Fi Output 補償開關與 DSP（舊 `settings.conf` 中的 `hifi_output=1` 會被靜默忽略，升級零報錯）。
- **記憶體與即時音訊路徑精簡**：移除僅 5.0.4 使用的主匯流排 Echo Out、主匯流排 Pioneer FX 死程式碼與 `#172` 補償鏈路，32 位元（armhf）鉤子的 `mlockall` 常駐 BSS 自 **`56.8 MiB` 降至 `41.5 MiB`**（淨省約 `15.3 MiB` 實體記憶體），同時完整保留每通道 Color FX（Sweep FX / `FILTER` 旋鈕）、PRIME 4 Beat FX 選型與原生 Transition FX。
- **rekordbox 隨需模式拍線/Cue 偏移重填與 M4A 編輯清單修復（#318）**：在 `5.3.0.5` r1 或 r2 下以隨需模式使用過的 rekordbox 隨身碟，升級後仍會保留舊的拍線、Cue 與 Loop 偏移（LAME CBR MP3、Lavc VBR MP3 與 FFmpeg M4A 約提前 23–26 ms），因為已載入過一次的項目不會被重新填充。在 `5.4.0.1` 中首次插入這類隨身碟時，EngineX 會重設所有按舊規則填充的曲目，並在下次載入時以修正後的偏移重填；於播放機本機分析過的曲目，以及 DJ 在播放機上修改過拍線、Cue 或 Loop 的曲目皆原樣保留。以空編輯項開頭的 M4A 編輯清單現在也能取得正確的編碼器延遲偏移（此前約偏差 23 ms），iTunes 檔案仍優先使用 `iTunSMPB`。
- **XDJ-AZ + 雙 SC6000 Pro DJ Link / 影子波形修復**：修復連接 XDJ-AZ 共享隨身碟時的影子波形恢復顯示與相容性辨識問題。
- **串流 Stems 不再佔用播放機**：對串流曲目點 Stems 不再需要空播放機，不會提示退出已載入的播放機，不會假裝把曲目載入播放機，也不會重新整理瀏覽清單。曲目可以立即載入播放，分軌渲染完成後才切換到 Stems 版本。
- **多服務離線曲庫瀏覽與免重算即時波形**：斷網開啟 **離線曲庫（Offline Library）** 即可直接瀏覽並載入 Spotify、Deezer、網易雲音樂、Apple Music (EngineX)、SoundCloud 與 Beatport 的本機快取曲目（支援一鍵切換原廠 `TIDAL（原生離線）`，並修復原廠 TIDAL 列誤顯示其他平台圖示）。快取檔案就地寫入真實曲名/歌手/專輯標籤（不再顯示數字或 Spotify 編碼），載入時直接複用既有波形與拍線，無需重新分析。
- **Engine 5.4.0 資料庫 Schema `3.0.3`、首次載入轉盤封面與一代機 PHONO 唱機輸出修復**：完整相容 Engine 5.4.0 的 `3.0.3` 資料庫格式（同時相容 `3.0.2`）；串流載入前同步暫存封面，修復轉盤螢幕首次載入不顯示封面的問題；一代獨立播放機 PHONO 唱機輸出改為依板卡 ALSA ID（如 SC5000 的 `hw:2` `JP07`）動態繫結內建 DAC，避免被 USB 轉盤螢幕與控制器佔號而失效。
- **隨身碟與 Pro DJ Link 穩定性修復（#372–#378、#381）**：隨身碟辨識更快，一支卡住的隨身碟不再拖住其他隨身碟或 SD 卡的掛載（#372、#373）；播放機延遲註冊時 Deck 2 播放保持穩定（#374）；讀不到 Engine 啟動時間時也會保留剛快取的串流曲目（#375）；透過 Pro DJ Link 瀏覽超過 4 萬首的 rekordbox 曲庫不再遺失第一頁，略過的曲目不再導致分析錯位或當機，分析快取限制大小並預留剩餘空間（#376–#378）；設定中的 `Show Stems List` 重新開機後保留，重新匯出既有的 rekordbox 隨身碟（含隨需模式）會同步更新後的 Cue 點，同時保留在播放機上分析過的曲目與在播放機上做的修改（#381）。
- **打擊墊、Beat Jump、Cue 顯示與 Mixstream Pro 全面升級（#381）**：
  - **Hot Cue 模式直觸 Hot Cue Loop**：在 Hot Cue 打擊墊模式下直接觸發與管理 Hot Cue Loop（啟用時打擊墊 LED 隨拍閃爍，Shift+打擊墊同步刪除），普通 Hot Cue 與無關 Memory Loop 維持原廠行為。
  - **Cue 編號與 Mixstream Pro 波形擴容**：收緊 Mixstream Pro 打擊墊列上下留白以放大捲動波形；無自訂備註時顯示 `Cue N` / `Loop N` 並在 Hot Cue Loop 墊上顯示循環圖示；概覽波形 Cue 標記下方新增精簡 `1`–`8` 數字編號徽章。
  - **Beat Jump 彈出調整與 Mixstream 碟軌快捷位**：點擊 Beat Jump 數值彈出 5 秒自動關閉的 `×1/2` / `×2` 浮層；Mixstream Pro 在碟軌列新增可設定快捷位（預設 `SLIP` 開關，可切換為內嵌 `Beat Jump ×1/2 ×2` 或關閉）。
  - **Mixstream Pro 解鎖全部 26 種 Beat FX 與左下角選效彈窗**：為 Mixstream Pro / Pro+ / Pro Go 解鎖全部 26 種 Engine Beat FX，點擊左下角 `EFFECT` 即可呼出完整效果清單與 4 槽位列，一鍵指派到 4 個實體 FX 按鍵。
  - **Roll 隱藏三連音與自訂 Pad Mode 按鍵 1–4**：新增 `隱藏 Roll 三連音 (1/4T, 1/2T)` 開關（重開機後切換為純 `1/32`–`4` 拍直拍），並支援在播放機設定與 Web 控制台自訂 4 個打擊墊模式鍵（預設 / Hot Cue / Saved Loop / Auto Loop / Roll / Slicer / Slicer Loop / Sampler / Stems / Beat Jump）。
- **Wi-Fi 與網路調校**：最佳化系統網路堆疊與 Wi-Fi 參數，改善線上串流與遠端同步傳輸表現。
- **Stems 純開源加速（Plan A）**：升級開源分軌管線與 `aac2` 編碼支援（純開源實作，絕不捆綁、擷取、散佈或寫死下載專有 inMusic / zplane `stems-processor` 二進位檔或模型權重）。
- **發佈產物精簡、二代機一鍵自動升官方 `5.4.0` 底座與 `/data` 擴容兜底（#215）**：徹底退役 legacy `*-Data-Bundle.tar.gz`，精簡為 20 個乾淨發佈工件（16 個 `*-Update.img` + 4 個 `EngineX-Installer`）。已在執行 EngineX `5.3.0.x` 的全系 8 款二代機無需電腦或重刷，直接在螢幕點線上升級（OTA）即可自動從隨身碟或官方 CDN 下載並 SHA-256 校驗官方 Engine OS `5.4.0` 底座、自動升底並直接進入 EngineX `5.4.0.1`（保留全部音樂、曲庫與設定）；開機啟用新增 `5.4.0` BuildID 安全校驗，並在舊底略過啟用時也會觸發 `#244` `/data` 自動擴容，避免滿碟導致 `Folder` 檢視無歌或空間不足。
- **Color FX 預設全槽生效、控制中心快捷切換與設定排版修復**：`Color FX 觸發按鍵` 預設改為 `全部`（開箱即可於 `Filter` / `Echo` / `Wash` / `Noise` 及 `PRIME 4 G2` 的 `Reverb` 槽位生效，選 `None` 時仍維持原廠直通），於下拉控制中心新增 `Color FX` 快捷磁貼（`<` / 彈窗選擇全部 7 種風格與 6 種觸發槽位 / `>`），修復寬螢幕與窄螢幕下 `ListEntry` 選項與標題重疊亂碼，同時修復 Windows 安裝器 UTF-8 主控台亂碼與 Web 主控台輸入框擠壓文字。
- **Color FX 觸發按鍵新增「依濾波效果按鍵」（#420）**：`Color FX 觸發按鍵`（`設定檔 → 播放`、控制中心 `Color FX` 彈窗與 `:8080` 網頁主控台）依序為 `全部` · `依濾波效果按鍵`，其後只列出該機型實際具備的 Sweep FX 按鍵：`PRIME 4` / `PRIME 4+` / `SC LIVE 4` / `SC LIVE 2` 為 `Filter` · `Noise` · `Echo` · `Wash`，`PRIME 4 G2` 為 `Filter` · `Noise` · `Wash` · `Reverb`（無 `Echo`），`SYSTEM ONE` 為 `Filter` · `Noise` · `Echo`（Dub Echo）· `Wash` · `Reverb`，`PRIME GO` / `GO+` 為 `Filter` · `Wash`，`PRIME 2` 僅 `Filter`；各 `Color FX：<按鍵>` 列同樣如此。選 `依濾波效果按鍵` 時每個 Sweep FX 按鍵播放自己的風格：`Color FX：Filter` / `Noise` / `Echo` / `Wash` / `Reverb` 鍵可選 `關`（預設，該按鍵維持原廠）或 6 種風格之一（例如 `Filter` → `Filter`、`Echo` → `Dub Echo`、`Wash` → `Space`）；`全域 Color FX 風格` 變灰並顯示 `關`，但保留已存的風格，切回其他觸發按鍵即恢復。彈窗中先點選一個 Sweep FX 按鍵，再選它的風格；選中按鈕改用深色文字以確保對比度。每個通道依自己目前的按鍵播放，通道 1 用 `Filter`、通道 2 用 `Dub Echo` 可同時生效；旋鈕轉動中切換按鍵會交叉淡變、無爆音。儲存為 `color_fx_slot=per_sweep` 與 `pioneer_fx_filter=` … `pioneer_fx_reverb=`；選其他觸發按鍵時行為與以往完全一致。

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

| 對比項 | 官方原廠 / 舊版 | `EngineX OS 5.4.0.3`（SC5000 實測） | 實際效果 |
| :--- | :--- | :--- | :--- |
| **刷機後內建儲存佔用** | 舊版殘留約 `243 MB` | **核心與介面 `17.2 MB`**（含檔案系統驅動共 `45.6 MB`） | 騰出約 `200 MB` 內建儲存 |
| **閒置可用記憶體（總 `2 GB`）** | `~680 – 780 MB` | **`1,042 MB` 可用**（背景服務合計 `29.2 MB`） | 多留出 `~260 MB` 可用記憶體 |
| **Rekordbox 隨身碟讀取耗時** | 首次約 `8 分鐘`，重插 `15–24 秒` | **首次插碟 `< 2 秒`**，再次插碟 **`0.03 秒`** | 插入 Rekordbox 隨身碟即可播放 |
| **Hook 常駐記憶體（`mlockall` BSS）** | `56.8 MiB`（舊版 EngineX armhf） | **`41.5 MiB`**（armhf） | 淨省約 `15.3 MiB` 實體記憶體；採納官方 5.4.0 32-tap Kaiser Sinc 重取樣 |
| **有線網路孔速度** | 限制在 `100 Mbps` | **`1 Gbps`** 全雙工（Wi-Fi 約 `9–10 MB/s`） | 有線網路傳歌更快 |

---

<a id="install"></a>

## 如何安裝與升級

### 1. 命令列安裝器 `EngineX-Installer`（全系 16 款——原廠二代機首次必用一次）

- [Windows 10/11 x64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-windows-amd64.zip)
- [macOS Apple Silicon](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-arm64.zip)
- [macOS Intel](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-macos-amd64.zip)
- [Linux x86_64](https://github.com/Cd1s/EngineX-OS/releases/latest/download/EngineX-Installer-5.4.0.3-linux-amd64.tar.gz)

解壓後於終端機執行 `Install-EngineX.bat`（Windows）、`Install-EngineX.command`（macOS）或 `./install-enginex.sh`（Linux）。安裝器自動探索區域網路內或處於 USB 韌體更新模式的播放機，校驗 `SHA256SUMS.txt.sig` 簽章並原生刷入 `*-Update.img`，無需安裝 Python、fastboot、libusb 或 WSL（Windows 按提示自動綁定微軟簽章 WinUSB 驅動；Linux USB 存取可能需要 `sudo`）。
**注意**：原廠二代機請先用 Engine DJ 官方更新工具升級至官方 Engine OS 5.4.0 或更新版本（在 `設定 → 關於 / 更新` 查看版本號：安裝器要求原廠 `5.4.0+` 並於舊原廠系統上直接停止，二代機開機啟動亦會執行 5.4.0 BuildID 安全校驗），拔下隨身碟與 SD 卡，並在播放機正常執行時備份資料——二代機首次透過 USB 解鎖會清空內建儲存（若已開啟 root SSH，走區域網路安裝會保留）。`PRIME 4 G2` 與 `SYSTEM ONE` 在 USB 寫入完成後需按電源鍵關機再開機。刷寫過程中切勿斷電或拔線。

### 2. 一代機——隨身碟直接刷入（`*-Update.img`）

下載對應機型的 `*-Update.img`，不改名複製到 FAT32 或 exFAT 隨身碟根目錄，插入播放機後開啟 **設定 → 關於 / 更新 → 韌體更新模式 → 選項 → USB/SD**：

- **Denon DJ SC5000 Prime**：[`SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000-5.4.0.3-EngineX-OS-Denon-SC5000-Prime-JP07-Update.img)
- **Denon DJ SC5000M Prime**：[`SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC5000M-5.4.0.3-EngineX-OS-Denon-SC5000M-Prime-JP08-Update.img)
- **Denon DJ SC6000 Prime**：[`SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000-5.4.0.3-EngineX-OS-Denon-SC6000-Prime-JP13-Update.img)
- **Denon DJ SC6000M Prime**：[`SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SC6000M-5.4.0.3-EngineX-OS-Denon-SC6000M-Prime-JP14-Update.img)
- **Denon DJ PRIME 4**：[`PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4-5.4.0.3-EngineX-OS-Denon-PRIME-4-JC11-Update.img)
- **Denon DJ PRIME 2**：[`PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME2-5.4.0.3-EngineX-OS-Denon-PRIME-2-JC16-Update.img)
- **Denon DJ PRIME GO**：[`PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGO-5.4.0.3-EngineX-OS-Denon-PRIME-GO-JP11-Update.img)
- **Numark Mixstream Pro**：[`MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPRO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-NH08-Update.img)

### 3. 二代機——統一 `*-Update.img` 與螢幕線上升級（OTA）

原廠二代機先升級至官方 Engine OS `5.4.0+` 並用 `EngineX-Installer` 解鎖一次後，即可將下方 `*-Update.img` 放入 FAT32/exFAT 隨身碟升級，或在連網後點 **設定 → 關於 / 更新 → 更新** 線上升級。已在執行 EngineX `5.3.0.x` 的二代機直接點螢幕 **設定 → 關於 / 更新 → 更新** 即可——`5.4.0.3` 會自動下載、SHA-256 校驗並一併刷入官方 Engine OS `5.4.0` 底座（無需接電腦，不丟資料；隨身碟放有官方 `<PREFIX>-5.4.0-Update.img` 亦可離線完成）。自 `5.4.0.1` 起已徹底退役 legacy `*-Data-Bundle.tar.gz`（#215），Release 精簡為 20 個統一工件（`16` 個 `*-Update.img` + `4` 個 `EngineX-Installer`）：

- **Denon DJ SC LIVE 4**：[`SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE4-5.4.0.3-EngineX-OS-Denon-SC-LIVE-4-JP21-Update.img)
- **Denon DJ SC LIVE 2**：[`SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SCLIVE2-5.4.0.3-EngineX-OS-Denon-SC-LIVE-2-JP20-Update.img)
- **Denon DJ PRIME 4+**：[`PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4PLUS-5.4.0.3-EngineX-OS-Denon-PRIME-4-Plus-JC11S-Update.img)
- **Denon DJ PRIME GO+**：[`PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIMEGOPLUS-5.4.0.3-EngineX-OS-Denon-PRIME-GO-Plus-JP11S-Update.img)
- **Numark Mixstream Pro+**：[`MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROPLUS-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Plus-NH08S-Update.img)
- **Numark Mixstream Pro Go**：[`MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/MIXSTREAMPROGO-5.4.0.3-EngineX-OS-Numark-Mixstream-Pro-Go-NH10-Update.img)
- **Denon DJ PRIME 4 G2**：[`PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/PRIME4G2-5.4.0.3-EngineX-OS-Denon-PRIME-4-G2-JP24-Update.img)
- **Rane SYSTEM ONE**：[`SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img`](https://github.com/Cd1s/EngineX-OS/releases/latest/download/SYSTEMONE-5.4.0.3-EngineX-OS-Rane-SYSTEM-ONE-RMZ2-Update.img)

### 4. 恢復官方韌體與選配電腦端服務

- **恢復官方 Engine OS 5.4.0**：先讓播放機啟動一次 `5.4.0.3` 並連入與電腦相同的區域網路，執行 `Restore-Official-Firmware.bat` / `.command` / `.sh`（`enginex-installer --restore-stock`）。第一代機型先確認清理快取，拔除含更新檔案的儲存裝置，進入電腦更新模式（SC5000/SC6000 按住 `MEDIA EJECT + SOURCE + LAYER` 開機；其他第一代機型依[官方更新說明](https://support.enginedj.com/support/solutions/articles/69000797882)操作），保持供電與 USB 連線直到官方 `5.4.0` 刷入完成；若第一代機型已停在原廠 Logo，請先刷入 EngineX 啟動一次再恢復。第二代機型可在 `:8080` 主控台點 `解除安裝恢復原廠` 或區域網路執行 `enginex-installer --uninstall`（保留曲庫與設定）。
- **電腦端 Stems 與自建後端（兩種模式）**：
  - **模式 A — 一體式伺服器**：在 `Debian 12`、`Debian 13` 或 `Ubuntu 24.04`（`amd64`/`arm64`，`systemd`）原始碼目錄執行 `sudo bash deploy/one-click-backend.sh`（預設 `--stems auto`：備有 NVIDIA GPU 或至少 `8 GB` 記憶體時自動選用 `htdemucs`，較小的主機退回 `hpss`，r2 播放機會略過僅 `hpss` 的後端並改用區域網路電腦或本機分軌，#238；加 `--stems demucs` 可強制啟用 `htdemucs`），同一台主機同時執行登入中繼、選配 Apple Music 輔助服務與 Stems 渲染器；只要播放機能連上中繼位址，外出演出也能使用。以 `enginex-installer --setup-backend` 或 `:8080` 綁定一次即可（預設開啟 Quick Tunnel，或加 `--public https://relay.example.com` 接既有 HTTPS 反向代理）。
  - **模式 B — 拆分部署（輕量中繼 + 家用電腦 Stems）**：小主機只跑登入中繼與選配 Apple Music 輔助服務：`sudo bash deploy/one-click-backend.sh --stems none`（此模式下中繼主控台的 Stems 卡片顯示 `離線 / 未連線` 屬正常設計；之後不帶 `--stems none` 重跑一鍵腳本即可恢復伺服器 Stems，無需重下模型或重設權杖）；同時於同區域網路電腦（預裝 Python 3）解壓安裝器並執行 `stems/run-home-worker.command`（macOS 雙擊）、`./stems/run-home-worker.sh`（macOS/Linux）或 `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`（Windows），打碟期間保持視窗開啟，播放機免填 IP 與密碼自動探索（僅服務同區域網路播放機）。Apple Silicon macOS 支援以 `--engine auto|torch|mlx` 選擇引擎，Windows 支援 `-Engine auto|torch`。
  - **播放機 Stems 處理**：安裝後預設使用 `官方引擎`。支援的 64 位元機型使用 Engine 簽名的官方處理器，32 位元機型因沒有官方機載處理器而依 `自動`（伺服器 → 區域網路電腦 → 本機分軌）執行。所有機型都可在 `設定 → 服務 → Stems 分軌方式` 或 `:8080` WebUI 切換為 `自動`、`區域網路電腦`、`伺服器` 或 `本機分軌`。桌面 worker 在 Apple Silicon 上支援 `--engine auto|torch|mlx`，Windows 支援 `-Engine auto|torch`。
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
<sub>GPL-3.0-or-later · EngineX OS 是獨立的開源專案，與 inMusic Brands、Denon DJ、Numark 或 Rane 無關。本儲存庫不散佈任何受版權保護的原廠韌體二進位檔案。</sub>
</div>

官方 Engine DJ Stems 可由使用者自行安裝 Engine DJ Desktop 後帶入，並透過 Switch Mode 即時切換。詳見 [tools/stems/README.md](tools/stems/README.md) 與 [deploy/stems/README.md](deploy/stems/README.md)。EngineX 不打包或下載專有 Stems 檔案。
