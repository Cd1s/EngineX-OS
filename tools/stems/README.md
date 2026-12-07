# EngineX Stems Computer Service / 电脑高音质分轨服务 / 電腦高音質分軌服務

## English

The deck defaults to `Official (Engine)` after installation. On supported 64-bit models it uses Engine’s signed processor. On 32-bit models it falls back to `Auto` (`Server` → `LAN Computer` → `On Deck`). You can switch every model in `Settings → Services → Stems Processing` or the `:8080` WebUI. Run this service on a Mac or PC on the same Wi-Fi / LAN as your deck for high-quality neural Stems (`htdemucs`, GPU/MPS/CPU). Your deck discovers it automatically (UDP 17891 / mDNS) with no IP or password setup, and falls back to on-deck separation when the computer is turned off. On Apple Silicon macOS, the worker supports PyTorch HTDemucs and the MLX HTDemucs port.

1. Install **Python 3** (`python3` on macOS/Linux, or from <https://www.python.org> on Windows).
2. In the extracted installer folder, start the service:
   - **macOS**: double-click `stems/run-home-worker.command` in Finder (or run `./stems/run-home-worker.sh` in a terminal)
     - PyTorch HTDemucs: `./stems/run-home-worker.sh --engine torch`
     - MLX HTDemucs: `./stems/run-home-worker.sh --engine mlx`
     - Automatic selection: `./stems/run-home-worker.sh --engine auto`
   - **Linux**: `./stems/run-home-worker.sh`
   - **Windows (PowerShell)**: `powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`
   - *(Optional lightweight spectral mode without PyTorch)*: pass `hpss` at the end of the command. It is basic quality, not a neural network. Decks on EngineX OS 5.3.0.5 or later do not use it: their own separator scored higher in our tests, so they separate the track themselves and say so on the Stems status line.
3. A GPU is recommended for `htdemucs` (NVIDIA CUDA or Apple Silicon); without one it runs on the CPU and takes longer. `--engine mlx` requires Apple Silicon macOS and the `demucs-mlx` and `mlx` packages.

---

## 简体中文

安装后碟机默认使用 `官方引擎`。支持的 64 位机型使用 Engine 签名处理器，32 位机型回退到 `自动`（服务器 → 局域网电脑 → 本机分轨）。所有机型都可在 `设置 → 服务 → Stems 分轨方式` 或 `:8080` WebUI 切换后端。在与碟机同一 Wi-Fi / 局域网的电脑上运行本服务，即可使用高音质神经网络分轨（默认自动安装并启用 `htdemucs`，支持显卡 / Apple MPS / CPU）。Apple Silicon macOS 桌面 worker 同时支持 PyTorch HTDemucs 与 MLX HTDemucs。碟机会通过局域网自动发现电脑（UDP 17891 / mDNS），无需输入 IP 或密码；关掉电脑后自动切回碟机本机基础分轨。

1. 在电脑上安装 **Python 3**（macOS / Linux 自带或安装 `python3`，Windows 可从 <https://www.python.org> 下载）。
2. 在解压后的安装器目录启动服务：
   - **macOS**：在访达双击 `stems/run-home-worker.command`（或在终端运行 `./stems/run-home-worker.sh`）
     - PyTorch HTDemucs：`./stems/run-home-worker.sh --engine torch`
     - MLX HTDemucs：`./stems/run-home-worker.sh --engine mlx`
     - 自动选择：`./stems/run-home-worker.sh --engine auto`
   - **Linux**：`./stems/run-home-worker.sh`
   - **Windows（PowerShell）**：`powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`
   - *（可选轻量频谱模式，免装 PyTorch）*：在命令末尾加 `hpss`。它是基础音质，不是神经网络。EngineX OS 5.3.0.5 及以后的碟机不会使用它：碟机自己的分离在我们的测试里得分更高，所以改由碟机本机分轨，并在 Stems 状态行写明。
3. `htdemucs` 建议使用显卡（NVIDIA CUDA 或 Apple Silicon）；没有显卡时用 CPU 运行，耗时更长。`--engine mlx` 需要 Apple Silicon macOS 以及 `demucs-mlx`、`mlx` 软件包。

---

## 繁體中文

安裝後播放機預設使用 `官方引擎`。支援的 64 位元機型使用 Engine 簽名處理器，32 位元機型退回 `自動`（伺服器 → 區域網路電腦 → 本機分軌）。所有機型都可在 `設定 → 服務 → Stems 分軌方式` 或 `:8080` WebUI 切換後端。在與播放機同一 Wi-Fi / 區域網路的電腦上執行本服務，即可使用高音質神經網路分軌（預設自動安裝並啟用 `htdemucs`，支援顯示卡 / Apple MPS / CPU）。Apple Silicon macOS 桌面 worker 同時支援 PyTorch HTDemucs 與 MLX HTDemucs。播放機會透過區域網路自動探索電腦（UDP 17891 / mDNS），無需輸入 IP 或密碼；關閉電腦後自動切回播放機本機基礎分軌。

1. 在電腦上安裝 **Python 3**（macOS / Linux 內建或安裝 `python3`，Windows 可自 <https://www.python.org> 下載）。
2. 在解壓後的安裝器目錄啟動服務：
   - **macOS**：在 Finder 雙擊 `stems/run-home-worker.command`（或在終端機執行 `./stems/run-home-worker.sh`）
     - PyTorch HTDemucs：`./stems/run-home-worker.sh --engine torch`
     - MLX HTDemucs：`./stems/run-home-worker.sh --engine mlx`
     - 自動選擇：`./stems/run-home-worker.sh --engine auto`
   - **Linux**：`./stems/run-home-worker.sh`
   - **Windows（PowerShell）**：`powershell -ExecutionPolicy Bypass -File .\stems\run-home-worker.ps1`
   - *（可選輕量頻譜模式，免裝 PyTorch）*：在指令末尾加上 `hpss`。它是基礎音質，不是神經網路。EngineX OS 5.3.0.5 及以後的播放機不會使用它：播放機自己的分離在我們的測試裡得分更高，所以改由播放機本機分軌，並在 Stems 狀態列寫明。
3. `htdemucs` 建議使用顯示卡（NVIDIA CUDA 或 Apple Silicon）；沒有顯示卡時以 CPU 執行，耗時更長。`--engine mlx` 需要 Apple Silicon macOS 以及 `demucs-mlx`、`mlx` 套件。

## Official Engine DJ Stems (bring your own)

EngineX OS can relay the official Engine DJ Desktop / Engine OS `stems-processor` in `engine` mode. EngineX never bundles, downloads, or distributes inMusic or zplane binaries or model weights. Install Engine DJ Desktop yourself from the official Engine DJ site, open its Stems settings, and let it obtain the Stems model. The processor is normally found at these local paths.

- macOS: `~/Library/Application Support/AIR Music Technology/EnginePrime/bin/stems-processor` or the adjacent `EnginePrime/stems-processor` path.
- Windows: `%LOCALAPPDATA%\AIR Music Technology\EnginePrime\bin\stems-processor.exe` or the adjacent `EnginePrime\stems-processor.exe` path.
- Linux server: copy your own executable and sibling libraries into `/opt/enginex-stems/engine-native/bin/`.

Run `./run-home-worker.sh engine --engine-stems-bin /path/to/stems-processor`, or use `./run-home-worker.sh --switch` and choose Official Engine DJ Stems. The macOS Finder launcher opens Switch Mode when double-clicked without arguments. Windows uses `-Backend engine -EngineStemsBin C:\path\stems-processor.exe -Switch`. A non-interactive invocation with no arguments remains `demucs` for compatibility.

`engine` keeps Engine's `preparing=initialising`, `session`, and init headers intact. Set `ENGINEX_ENGINE_STEMS_THREADS=0` to leave the official processor's thread setting untouched. Set `ENGINEX_STEMS_AAC=2` only when the local PyAV encoder is available.

### LAN and remote switching

On a LAN, the worker advertises `backend: engine` over UDP 17891 and mDNS. On a remote Linux server, use `sudo bash deploy/one-click-backend.sh --stems engine --engine-stems-bin /path/to/stems-processor` or `--engine-stems-sqsh /path/to/your-local.sqsh.signed`. The `.sqsh.signed` file must be supplied locally and contain an `AZSI` header with SquashFS at the 1024-byte offset. Switch back with `--stems demucs`, `--stems hpss`, or `--stems none`. The native Engine directory stays installed for a later switch back to `engine`.

On the deck, choose `Settings → Services → Stems Processing` or use the `:8080` WebUI. The choices are `Official (Engine)`, `Auto`, `LAN Computer`, `Server`, and `On Deck`.

## 官方 Engine DJ Stems（自带文件）

EngineX OS 支持在 `engine` 模式转发用户自己安装的 Engine DJ Desktop / Engine OS `stems-processor`。EngineX 不打包、下载或分发 inMusic、zplane 二进制文件或模型权重。请自行从官方 Engine DJ 网站安装 Engine DJ Desktop，在其中打开 Stems 设置并取得模型。桌面版通常位于上面列出的 macOS 与 Windows 本地路径。

运行 `./run-home-worker.sh engine --engine-stems-bin /path/to/stems-processor`，或运行 `./run-home-worker.sh --switch` 进入切换菜单。macOS Finder 双击启动器且不带参数时会进入菜单。Windows 使用 `-Backend engine -EngineStemsBin C:\path\stems-processor.exe -Switch`。不带参数的非交互运行仍默认为 `demucs`。

远程 Linux 使用 `sudo bash deploy/one-click-backend.sh --stems engine --engine-stems-bin /path/to/stems-processor` 或本地 `--engine-stems-sqsh /path/to/your-local.sqsh.signed`，也可以切回 `demucs`、`hpss` 或 `none`。碟机可在 `设置 → 服务 → Stems Processing` 或 `:8080` 网页控制台切换 `Official (Engine)`、`Auto`、`LAN Computer`、`Server` 与 `On Deck`。

## 官方 Engine DJ Stems（自備檔案）

EngineX OS 支援在 `engine` 模式轉發使用者自行安裝的 Engine DJ Desktop / Engine OS `stems-processor`。EngineX 不打包、下載或分發 inMusic、zplane 二進位檔或模型權重。請自行從官方 Engine DJ 網站安裝 Engine DJ Desktop，在其中開啟 Stems 設定並取得模型。桌面版通常位於上面列出的 macOS 與 Windows 本機路徑。

執行 `./run-home-worker.sh engine --engine-stems-bin /path/to/stems-processor`，或執行 `./run-home-worker.sh --switch` 進入切換選單。macOS Finder 雙擊啟動器且不帶參數時會進入選單。Windows 使用 `-Backend engine -EngineStemsBin C:\path\stems-processor.exe -Switch`。不帶參數的非互動執行仍預設為 `demucs`。

遠端 Linux 使用 `sudo bash deploy/one-click-backend.sh --stems engine --engine-stems-bin /path/to/stems-processor` 或本機 `--engine-stems-sqsh /path/to/your-local.sqsh.signed`，也可切回 `demucs`、`hpss` 或 `none`。碟機可在 `設定 → 服務 → Stems Processing` 或 `:8080` 網頁控制台切換 `Official (Engine)`、`Auto`、`LAN Computer`、`Server` 與 `On Deck`。
