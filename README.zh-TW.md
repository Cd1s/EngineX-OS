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
- **Rekordbox 隨身碟直讀與 Pro DJ Link**：直讀 rekordbox 5/6/7 隨身碟（`FAT32`、`exFAT`、`NTFS` 與 Mac `HFS+` 讀寫；不支援 `APFS`），插碟即顯示 `Device Library` 歌單並在播放期間於背景完成 `OneLibrary` 匯入，封面原位直讀不拷貝，支援 Hot Cue / Memory Cue / Loop 自動寫回、`曲目資訊` 編輯 `Genre` / `Label` / `Comment`、`三個資料夾` 各資料夾頂端顯示 `Stems` 列，以及 `設定檔 → 曲庫 → rekordbox 曲庫檢視`（`三個資料夾` / `合併曲庫` / `Device Library` / `OneLibrary`）。`設定 → 服務 → Pro DJ Link` 支援與 CDJ 及電腦 rekordbox 7（`Export` 開 `LINK`）互聯、依需求載入拍線與 Cue、分享 USB/SD、交接 `MASTER` 並在影子軌或一體機 `線路輸入` 通道顯示波形。
- **聯機視圖、波形與四語介面**：`版面 → ENGINEX 視圖預設 → 顯示聯機碟機`（`關 / 開`）控制獨立播放機是否顯示聯機波形（開啟後透過 `版面 → 演出配置 → 波形` 的 `2 條波形` / `4 條波形` 免重啟於雙碟機配對與 4 軌間切換，配 `顯示一體機` / `共享碟軌`），4 軌一體機使用 `聯機視圖`（`原廠 / 線路輸入`）。提供 `視圖 1`–`視圖 5`、`介面縮放`、`熱標拍數倒數`、`雙欄瀏覽`（顯示 `曲風`，或目前排序的 `年份`/`新增日期`/`備註`）、`節拍跳躍打擊墊`（獨立播放機 `Shift + LOOP`，預設關閉）、`Denon` / `RGB` / `3-Band` 波形（`設定檔 → 顯示 → 波形樣式`）與四語切換（`設定 → 裝置 → 語言`）。
- **音訊、拔碟保護與 Web 主控台**：內建 `設定檔 → 安全 → 儲存裝置拔除保護`（`強制退出` 或熱拔時繼續使用 `/data/inMusicTempFiles` 快取播完 150 MiB 內本機曲目）、`0dB 防破音軟限幅`、`自動增益`、一代獨立播放機 `Hi-Fi 高頻補償輸出`、`推桿回音`、`PRIME 4 G2` `反轉交叉推桿`（`設定 → 混音器`）、`PRIME 4` `(PX)` 效果、通道 `FILTER` `先鋒風格效果 (Color FX)`、雙擊效果 `Frequency` 歸零 `All Bands`、`SC LIVE 2/4` 螢幕效果路由目標徽章、`先鋒效果延遲模式 (PX)`、`智慧同步`、21 項 DSP 保護、1 Gbps 網口與 `:8080` 主控台（Wi-Fi 傳歌、遺失重新定位、Icecast WAV / Shoutcast AAC `直播推流`、`音訊欠載（xrun）` 與含 `minimal-club-mode` 的 Mod 中心）。

---

## 5.3.0.5 r2 更新內容（基於 5.3.0.5 底包）

`EngineX OS 5.3.0.5 r2`（標籤 `v5.3.0.5-r2`，版本號維持 `5.3.0.5`）於 `v5.3.0.5-r1`（原生 `EngineX-Installer` 與 `SHA256SUMS.txt.sig` 驗章、`Restore-Official-Firmware`、可寫 `HFS+`、CDJ-3000 / rekordbox 7 Link、Gigabit 網口、藍牙喇叭輸出、西班牙語、`複製設定`、Mixstream / `(PX)` 效果與 Mod 中心）之上歸類整理為以下四份清單：

### 1. 修復的原廠 Engine OS 5.3.0 缺陷

- **Mac 同步曲目變紅無法載入（#322、#336）**：正規化 NFD/NFC 重音與非拉丁字元並解析結尾空白與 FAT 8.3 路徑，避免原廠依位元組精確比對導致曲目變紅。
- **曲庫鏈斷裂、空庫覆寫與 `hm.db` 問題（#336）**：修復 `PlaylistEntity` 斷鏈/孤立/重複列與 `sqlite_sequence` 落後、以安全快照復原誤刪 0 歌單的曲庫、隔離損壞的 `hm.db`、清理歷史軟刪除墓碑、復原 Desktop 5.0.0 剝離的 `isPersisted=0` 歌單、雙碟同 UUID 重設時同步遷移 `OverviewData` 縮圖，以及讓本機完整的 Dropbox 離線曲目免連網載入。
- **波形黑畫面、久用卡頓與音訊穩定性（#309、#336）**：修復縮放波形偶發永久黑畫面、2–3 小時後 `BreadcrumbStackView` 代理洩漏與大圖同步解碼造成的掉幀卡頓、FLAC 假同步頭靜音、Sync 自動循環跨界漂移、TIDAL 重新整理波動觸發全體登出、Engine 5.0 封面遷移卡頓、USB 錄音 4 秒緩衝不足（擴至 24 秒）、主輸出 `NaN`/`Inf` 爆音靜音與 ALSA `-EBADFD` 恢復、Wi-Fi `pwr_save=1` 斷線、Instant Double 對 `TrackLength=0` 誤報音質不符、`隱藏歌名/歌手` 誤關實體 Stems 鍵，以及嵌入式機型重開機遺失搜尋篩選勾選。
- **重疊退出彈窗、Link 失聯、切層卡頓與 Temp / Core Dump 修復**：修復連續退出時 `EjectDialog` 隱藏 `"Failed to eject"` 提示、對端重開機後自動重註冊 `JsonRetriever` Link 狀態、消除 4 軌/2 軌分割切層每次重建 299–497 個 QML 物件、`儲存裝置拔除保護` 令 `強制退出` 保留已快取曲目並移除暫存拷貝每 2 MiB 的 `fdatasync`、存在 `/data/coredumps.enabled` 時允許匯出 core dump。

### 2. 修復的 EngineX 自身問題

- **恢復原廠音源與二代 64 位元 Mode C `/data` 擴容（#323、#244、#291、#353、#355）**：保留原廠 `Apple Music`/`Amazon Music`/`Dropbox` 並區分 `Apple Music (EngineX)`；修復首次修改設定重啟誤觸發回退並於滿碟時退回 `/run/enginex/guard`；開機與更新前將 `PRIME 4 G2` / `SYSTEM ONE` 的 `64 MiB` `/data` 線上擴至 ~20.8 GiB，並加入滿碟寫設定兜底與安全的 macOS USB 重試。
- **rekordbox 原位封面、HFS+ 退出與暫存清理（#253、#301、#328）**：直接原地讀取 `PIONEER/Artwork` 封面（不複製檔案）；播放期間背景依閒置優先序繼續匯入且不再將可寫 HFS+ 假卸載；5 秒逾時清除遭中止任務鎖；取消依需求載入時同步清空三層並發映射；退出在同步或透過本機閘道寫回時不再觸發 `systemctl stop` 重開資料庫；異常熱拔 256 GB+ HFS+ 通過一次唯讀檢查後以 8 位元組標潔；清除熱拔殘留的空 `/media/<label>` 資料夾；將唯讀期間 `/data` 新增 Cue 於下次可寫插碟時寫回；`stream-sync` 5 分鐘清理不再誤刪正載入或 15 分鐘內使用的本機暫存曲目。
- **影子軌、Instant Double、電動轉盤 `Stop Time` 與區域網路 Stems（#346、#329、#197）**：4 軌與 2 軌 Instant Double 略過靜音影子副本（按住 `SYNC` 或雙擊 `LOAD`/瀏覽旋鈕自動切至對端磁碟並於之後恢復原瀏覽來源，無需先點 Source，雙碟機略過空 3/4 槽位耗時 `1.3–1.7 秒`）；`SC5000M` / `SC6000M` 開啟 `顯示聯機碟機`（4 軌與雙碟機配對）時實體 `Stop Time` 轉盤煞車同步生效（#329）；串流產生漸進式 RGB 概覽波形並依標題與指紋快取雙向填充影子副本；影子軌支援原地更新拍線（#346）、同步顯示啟用與結束態 Loop 區域/長度，並以速度差外推平滑移動 `PhaseMeter` 指針；區域網路 Stems 代理移出本機 CPU3 `SCHED_IDLE` 限制，並於電腦端斷線或卡住時無縫切回本機自首個缺失幀繼續完成。
- **介面互動、TIDAL 與硬體細節（#316、#325、#326、#332、#337、#344）**：設定開關原子快照單擊生效；`雙欄瀏覽` 於所有排序下顯示 `曲風`（依 `年份`/`新增日期`/`備註` 排序時顯示該項）；串流 404 無封面列不再重複請求；4 墊機型 `STEMS` 按鍵及 `SC LIVE 2`（固定 Bank 1、忽略 `BANK`）符合原廠行為；真 TIDAL 帳號隱藏無效 Stems 左滑與 `"Download failed"` 並對上游錯誤回傳 502；清單預覽僅於繪製波形區觸發（#337）；`:8080` 登入顯示可讀錯誤（#344）；`打擊墊亮度` 硬體 ~0.5 秒生效（#325）；Wi-Fi/藍牙記住關閉狀態（#326）；關 `智慧同步` 保留手動變速範圍（#316）；`minimal-club-mode` 1.2.2 重啟重暫停；脫敏日誌保留 NTP 前日誌；逾時清除離線幽靈 Link 裝置。

### 3. r2 新增功能與準確選單路徑

- **`設定檔 → 安全 → 儲存裝置拔除保護`**（預設開，與 `:8080` 主控台 `碟機 → 曲庫、網路與系統 → 儲存裝置拔除保護` 同步）：保護 `/data` 保留 `min(256 MiB, /data ÷ 4)` 餘量，允許於點選 `強制退出` 或熱拔隨身碟/SD 卡後繼續自 `/data/inMusicTempFiles` 播完已完整快取的 150 MiB 以內本機曲目。
- **`版面 → ENGINEX 視圖預設 → 顯示聯機碟機`**（獨立播放機）：以單一 `關 / 開` 開關取代舊 3 項聯機選擇器；開啟後於原廠 `版面 → 演出配置 → 波形` 切換 `2 條波形` / `4 條波形` 即可免重啟於雙碟機配對與 4 軌間切換（自動遷移舊設定），搭配 `顯示一體機`、`共享碟軌` 與一體機 `聯機視圖 → 線路輸入`（#329）。
- **`設定 → 服務 → 雲端 → WebDAV`（`WebDAV 伺服器`）與 `NAS`（`NAS 伺服器`）（#335）**：獨立開關與多伺服器管理（掃碼或 `手動輸入`，同步 `:8080` `音樂 → 網路來源`），每台伺服器獨立列於 `來源`，並可於 `設定 → 裝置 → 從另一台裝置複製登入資訊` / `復原複製的登入資訊` 憑 `裝置代碼` 複製。
- **rekordbox 檢視、各資料夾頂端 `Stems` 列、寫回與標籤編輯（#314、#321、#327）**：`設定檔 → 曲庫 → rekordbox 曲庫檢視`；32 位元機型於 `三個資料夾` 的 `Merged Library`、`Device Library` 與 `OneLibrary` 頂端皆列出原生 `Stems` 列；Hot Cue / Memory Cue / Loop 靜默與退出寫回（附 `/.enginex-backup/` 備份及 `:8080` 手動寫回）；長按 `曲目資訊` 編輯 `Label`、`Comment` 與 `Genre`。
- **FX 歸零、效果路由徽章、Shoutcast AAC 推流、跳拍打擊墊、排序圖示、xrun 計數與 64 位元 Batch 1（#138、#235、#261、#276、#286、#305、#317、#345）**：一體機雙擊效果 `Frequency` 條復位 `All Bands`；`SC LIVE 2` / `SC LIVE 4` 效果欄左側顯示實體選路目標徽章（`1`–`4` / `Main` / `–`）；`:8080` `直播推流` 新增 `Shoutcast（AAC）` 模式（`128` / `192` 預設 / `320 kbps`，推至 `埠 + 1`，Shoutcast 2 使用者名稱填串流 ID 並更新曲名）；`版面 → ENGINEX 視圖預設 → 節拍跳躍打擊墊`（獨立播放機 `Shift + LOOP`）；串流歌單頂欄排序與列內平台真實圖示；`:8080` `音訊欠載（xrun）` 計數；`PRIME 4 G2` 與 `SYSTEM ONE` 開啟 `設定檔 → 播放 → 分軌 EQ 模式`、左滑串流拆原廠 Stems Pro、21 項 DSP 保護、`PRIME 4 G2` `設定 → 混音器 → 反轉交叉推桿` 及 `線路輸入` 聯機。

### 4. r2 提速項（嚴格區分實機與建置機複刻環境）

- **區域網路電腦 Stems（#197）**：**SC5000 實機 + Mac mini 實測** **6 分 33 秒（393 秒）曲目耗時 74.8 秒（約 5.3× 即時，16,916 個 AAC 封包由電腦編碼）**；**建置機碟機降速複刻環境（單核 18% ARM）實測** 5 分鐘曲目 **35.0–37.9 秒 vs. 101.5–103.0 秒（快 `2.7×–2.9×`）**，Go 代理速度自 **8.1× 提至 24.4× 即時（快 `3×`，GC 455–514 次降至 29–30 次）**。
- **rekordbox 隨身碟與 HFS+ 掛載（#253、#301、#321）**：**SC5000 實機實測** 雙曲庫 HFS+ 碟於 `rb-bridge` 啟動後 **545 ms** 掛出 24 首 6 歌單，原位直讀封面省卻 2,440 首 FAT32 碟 **~20 分鐘（2,267 張 @ 1.8 張/秒）** 的背景封面拷貝，6,000 首 OneLibrary 碟隨選載入 **1.5 秒**（總覽波形 **1.3 ms**），未異動磁碟寫回檢查自 **1.9 秒降至 125 ms**。**建置機碟機降速複刻環境實測**：異常熱拔 256 GB HFS+ 通過唯讀盤檢後 **6 ms** 標潔（**10.0 秒** 掛載可寫，避免 >17 秒逾時降唯讀）；2.4k / 6k 曲目未異動重插降至 **205–917 ms**（含封面碟 **7,810 → 1,027–1,110 ms**，背景拷貝作業 `0`）；6k 碟冷開機首曲載入 **424.2 → 336.2 ms (HFS+)** / **586.7 → 500.4 ms (FAT32)**；OneLibrary SQLCipher 增量寫回僅重加密 **0.4%–1.0%** 頁（**1,981–4,768 ms** vs. **2,517–5,449 ms**）。
- **退出延遲**：**SC5000 實機實測** 重疊退出後 HFS+ 立即卸載（此前 `target is busy` 連續 30 次/40 秒失敗）；**建置機掛載複刻環境實測** 已同步碟退出鉤子自 **585 ms（3 個子行程）降至 2–5 ms（0 子行程）**，需寫回 Cue 時透過本機閘道降至 **201–220 ms**（原 **583+ ms**）。
- **4 軌/2 軌切層、`PhaseMeter` 與資料庫/封面快取**：**建置機 Engine 沙盒實測** 切層重建 QML 物件自 **315–497 個降至 0–3 個**（18% CPU 下 4 波形切層 **785.5 → 135 ms，快 `5.8×`**），雙機孿生沙盒影子 `PhaseMeter` 指針中位延遲自 **831.1 → 55.0 ms（降 `15.1×`）**，清理 25k 軟刪列後 `hm.db` 掛載自 **73.20 → 3.77 ms（快 `19.4×`）**，10 列串流 404 無封面每 3 秒重新整理請求自 **160 次/分降至 0 次/分**，`打擊墊亮度` 自最多 **10 秒降至 ~0.5 秒**。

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
