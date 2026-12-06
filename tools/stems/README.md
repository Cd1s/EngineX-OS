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
