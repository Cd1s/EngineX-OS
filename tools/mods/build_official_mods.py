#!/usr/bin/env python3
"""Build reproducible, source-included official Mod archives (stdlib + Go).

Run (on a build host with Go, never on a deck): python3 tools/mods/build_official_mods.py
Check without writing: python3 tools/mods/build_official_mods.py --check
The decks have no Python (#208): each Mod ships QML, a busybox start.sh and one
static helper binary per architecture (linux/arm GOARM=7 for gen-1 and gen-2
armhf, linux/arm64 for AZ04), built here with CGO_ENABLED=0 -trimpath from
docs/mods/src. The Go sources ship in the package too. No network or device access.
"""

import argparse
import gzip
import hashlib
import io
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[2]
DEST = ROOT / "docs/mods"
SRC = DEST / "src"
DATE = "2026-12-16"
LEGACY_COMMENT_DATE = "2026-11-08"


def tri(s, t, e):
    return dict(s=s, t=t, e=e)


def comment(author, body, number, fragment="", date=LEGACY_COMMENT_DATE):
    return dict(author=author, body=body, date=date, issueNumber=number,
                url=f"https://github.com/Cd1s/EngineX-OS/issues/{number}{fragment}")


MODS = [
    dict(id="tailscale-remote", version="1.104.5", category="network", issueNumber=130,
         author="EngineX Official", tags=["Tailscale", "Headscale", "SSH", "SFTP"],
         name=tri("Tailscale 远程访问", "Tailscale 遠端存取", "Tailscale Remote Access"),
         summary=tri("用户态 Tailscale / Headscale 状态卡片与诊断助手。", "使用者態 Tailscale / Headscale 狀態卡片與診斷助手。", "Userspace Tailscale / Headscale status card and diagnostic helper."),
         description=tri("检测现有客户端并显示连接状态；使用系统远程访问页面按需下载、校验与登录。此包不内置二进制，也不自动开启远程访问。", "偵測既有用戶端並顯示連線狀態；使用系統遠端存取頁面按需下載、校驗與登入。此套件不內建二進位檔，也不自動開啟遠端存取。", "Detects the installed client and displays connectivity. Use the system Remote access page to download, verify and sign in. No binary is bundled and remote access is never enabled automatically."),
         upstreamReleaseUrl="https://github.com/Cd1s/EngineX-OS/releases/download/tailscale-v1.104.5/",
         initialComments=[comment("Cd1s", "The client is a trimmed Tailscale v1.104.5 build", 130, "#issuecomment-6707656533", "2026-11-07")]),
    dict(id="dmx-studio", version="1.2.0", category="lighting", issueNumber=134,
         issueNumbers=[134, 137, 209], author="EngineX Official & @TribalDE & @Djpd66",
         tags=["DMX512", "FTDI", "uDMX", "Art-Net", "sACN", "BPM", "EFX", "MIDI"],
         name=tri("DMX 独立灯光工作站", "DMX 獨立燈光工作站", "DMX Studio"),
         summary=tri("多域灯光输出、自动节拍/乐句 EFX、烟雾控制、MIDI 时钟与 512 通道监视器。", "多域燈光輸出、自動節拍/樂句 EFX、煙霧控制、MIDI 時鐘與 512 通道監視器。", "Multi-universe lighting, beat/phrase-synced EFX, smoke controls, MIDI clock and 512-channel monitor."),
         description=tri("独立静态 helper（armhf + arm64，无需 Python），提供 FTDI/OpenDMX、uDMX 16c0:05dc、Art-Net/sACN 多域输出。无需加载碟机面板即可自动从 stream-sync 读取 MASTER 碟机真实节拍相位（内存时钟，绝不写入 show.json；无播放轨时平滑回退手动 BPM），支持 Circle/8-Figure/Pan-Tilt Sweep、可选乐句切场（phraseBeats）与 24 PPQN ALSA MIDI Clock 输出。需显式启动 helper；实机灯具与 MIDI 外设待实机验证，通用灯库须按灯具手册核对。", "獨立靜態 helper（armhf + arm64，無須 Python），提供 FTDI/OpenDMX、uDMX 16c0:05dc、Art-Net/sACN 多域輸出。無須載入播放機面板即可自動從 stream-sync 讀取 MASTER 播放機真實節拍相位（記憶體時鐘，絕不寫入 show.json；無播放軌時平滑退回手動 BPM），支援 Circle/8-Figure/Pan-Tilt Sweep、可選樂句切場（phraseBeats）與 24 PPQN ALSA MIDI Clock 輸出。須明確啟動 helper；實機燈具與 MIDI 外設待實機驗證，通用燈庫須依燈具手冊核對。", "Standalone static helper (armhf + arm64, no Python needed) for FTDI/OpenDMX, uDMX 16c0:05dc and multi-universe Art-Net/sACN. Reads the MASTER deck's live beat phase directly from stream-sync without requiring a deck panel (in-memory clock, never writes show.json; smooth manual BPM fallback), supporting Circle/8-Figure/Pan-Tilt Sweep, optional phrase scenes (phraseBeats) and 24 PPQN ALSA MIDI clock out. Start the helper explicitly. Fixture output, beat-synced shows and MIDI clock need real hardware validation; check generic profiles against the fixture manual."),
         initialComments=[comment("RattyDAVE", "Some sort of interface to control DMX lights.", 134), comment("Djpd66", 'A momentary "Smoke Flash" button (active only while held down)', 134, "#issuecomment-6711005897", "2026-11-07")]),
    dict(id="jog-logo-studio", version="1.2.0", category="ui", issueNumber=137,
         author="EngineX Official & @Djpd66", tags=["Jog Display", "600x600", "PNG", "Logo"],
         name=tri("转盘台标工作室", "轉盤台標工作室", "Jog Logo Studio"),
         summary=tri("裁切 600×600 logo.png，并同步到所选媒体盘。", "裁切 600×600 logo.png，並同步至所選媒體碟。", "Crop a 600×600 logo.png and synchronize selected media drives."),
         description=tri("中心裁切图片，预览、备份并写入媒体盘 Engine Library/logo.png；提供多盘同步和启用/停用。需要已安装的 ffmpeg。加载媒体配置后显示，只有带转盘屏的机型适用；尚未验证所有机型。", "中心裁切圖片，預覽、備份並寫入媒體碟 Engine Library/logo.png；提供多碟同步和啟用/停用。需要已安裝的 ffmpeg。載入媒體設定後顯示，僅有轉盤螢幕的機型適用；尚未驗證所有機型。", "Center-crops images, previews, backs up and writes Engine Library/logo.png on selected media drives, with multi-drive sync and enable/disable. Requires an existing ffmpeg. Reload the media profile to display. Only models with a jog display benefit; all-model hardware validation is pending."),
         initialComments=[comment("Djpd66", "set custom logos on the jog wheel displays", 137)]),
    dict(id="sampler-pad-studio", version="1.2.0", category="audio", issueNumber=137,
         issueNumbers=[120, 137], author="EngineX Official & @tribalwalker-sketch & @Djpd66",
         tags=["Sampler", "8 Pads", "Loop", "WAV"],
         name=tri("八格采样打击垫管理器", "八格取樣打擊墊管理器", "Sampler Pad Studio"),
         summary=tri("八格音源管理、重命名、清空与 Loop 切片导出。", "八格音源管理、重新命名、清空與 Loop 切片匯出。", "Eight-slot sample management, rename, clear and loop-slice export."),
         description=tri("可视化管理独立八格采样库，导入 WAV、重命名、清空并按采样点精确切片；其他格式使用已安装的 ffmpeg。导出后在原生浏览器加载到打击垫。固件暂未暴露原生打击垫直接绑定接口，本 Mod 不声称自动绑定或播放。", "視覺化管理獨立八格取樣庫，匯入 WAV、重新命名、清空並依取樣點精確切片；其他格式使用已安裝的 ffmpeg。匯出後在原生瀏覽器載入至打擊墊。韌體尚未公開原生打擊墊直接綁定介面，本 Mod 不宣稱自動綁定或播放。", "Manage an independent eight-slot sample bank: import WAV, rename, clear and slice precisely by sample offsets; other formats use an existing ffmpeg. Load exported files into the native pads through the browser. Firmware has no exposed direct native-pad binding API; this Mod does not claim automatic binding or playback."),
         initialComments=[comment("tribalwalker-sketch", "One control - a Control Center row, or a long-press on an empty sampler pad", 120), comment("Djpd66", "dedicated UI tab for managing the sampler", 137)]),
    dict(id="minimal-club-mode", version="1.2.2", category="system", issueNumber=136,
         author="EngineX Official", tags=["Club", "USB", "SD", "Pro DJ Link", "Offline"],
         name=tri("纯粹俱乐部演出模式", "純粹俱樂部演出模式", "Minimal Club Mode"),
         summary=tri("暂停可选后台服务，优先本地 USB/SD 与 Pro DJ Link 演出。", "暫停選用背景服務，優先本機 USB/SD 與 Pro DJ Link 演出。", "Pause optional background services for local USB/SD and Pro DJ Link performance."),
         description=tri("记录并暂停下载、deemix、stems、广播后台服务，退出时只恢复之前运行的服务。保留 Engine、音频、Rekordbox 桥和 Pro DJ Link；不修改音频调度，不承诺未经测量的 100% 算力或绝对稳定性。显式启用且可恢复，不永久 mask 服务。", "記錄並暫停下載、deemix、stems、廣播背景服務，退出時僅恢復原先執行中的服務。保留 Engine、音訊、Rekordbox 橋與 Pro DJ Link；不修改音訊排程，不承諾未經量測的 100% 算力或絕對穩定性。明確啟用且可還原，不永久 mask 服務。", "Records and pauses optional download, deemix, stems and broadcasting services, restoring only those previously running. Preserves Engine, audio, Rekordbox bridge and Pro DJ Link. Does not change audio scheduling or promise an unmeasured 100% CPU budget or absolute stability. Explicit, reversible activation; no permanent service masks."),
         initialComments=[comment("u/krimsamp (quoted in issue #136)", "Can we have a stripped down version", 136)],
         # The built-in Performance mode replaced this Mod (fe3050c7c). Only its catalogue entry says so; the
         # package and its mod.json stay the 1.2.2 that decks already run, so a rebuild must not change them.
         registry_override=dict(
             supersededBy="built-in Performance mode (Settings -> Device)",
             tags=["Club", "USB", "SD", "Pro DJ Link", "Offline", "Superseded"],
             name=tri("纯粹俱乐部演出模式（已由内置性能模式替代）", "純粹俱樂部演出模式（已由內建效能模式取代）", "Minimal Club Mode (Superseded)"),
             summary=tri("已由内置「设置 → 设备 → 性能模式」（标准 / 俱乐部 / 精简 / 极速）替代；旧版暂停状态会自动迁移到俱乐部模式。",
                         "已由內建「設定 → 裝置 → 效能模式」（標準 / 俱樂部 / 精簡 / 極速）取代；舊版暫停狀態會自動遷移至俱樂部模式。",
                         "Superseded by built-in Settings -> Device -> Performance mode (Standard / Club / Minimal / Ultra); saved pause state migrates automatically to Club.")),
         ),
    dict(id="midi-controller-mapper", version="1.2.0", category="midi", issueNumber=137,
         author="EngineX Official", tags=["MIDI", "CDJ-400", "4-Deck", "Jog", "Soft Takeover"],
         name=tri("通用 MIDI 控制器映射器", "通用 MIDI 控制器映射器", "Generic MIDI Controller Mapper"),
         summary=tri("将外部 USB MIDI 控制器（首发 Pioneer CDJ-400）映射到内部 Deck 3/4。", "將外部 USB MIDI 控制器（首發 Pioneer CDJ-400）映射至內部 Deck 3/4。", "Map external USB MIDI controllers (Pioneer CDJ-400 first) to internal Deck 3/4."),
         description=tri("低优先级 (nice 19) ALSA Sequencer helper 与按需 60 Hz QML 桥接（未启用时零轮询），将外部 USB MIDI 控制器直接映射到四轨模式下的内部 Deck 3/4，无需切换硬件 Layer。含 CDJ-400 连续速度转盘积分器 (64=停止)、带 ▲▼ 指示的变速推子软接管、热拔插与 MIDI 风暴自动停用保护。CDJ-400 标准 USB MIDI 模式不接收外部 Note/CC LED 回传，状态与 ▲▼ 指示显示在屏幕上。需实机验证。", "低優先級 (nice 19) ALSA Sequencer helper 與按需 60 Hz QML 橋接（未啟用時零輪詢），將外部 USB MIDI 控制器直接映射至四軌模式下的內部 Deck 3/4，無須切換硬體 Layer。含 CDJ-400 連續速度轉盤積分器 (64=停止)、帶 ▲▼ 指示的變速推桿軟接管、熱拔插與 MIDI 風暴自動停用保護。CDJ-400 標準 USB MIDI 模式不接收外部 Note/CC LED 回傳，狀態與 ▲▼ 指示顯示於螢幕上。須實機驗證。", "Low-priority (nice 19) ALSA Sequencer helper and on-demand 60 Hz QML bridge (zero polling when disabled) mapping external USB MIDI controllers directly to internal Deck 3/4 in 4-deck mode without switching hardware layers. Includes CDJ-400 continuous velocity jog time-integration (64=stop), tempo slider soft takeover with ▲▼ indicators, and hot-unplug/storm auto-disable. CDJ-400 in standard USB MIDI mode does not accept external MIDI Note/CC LED feedback; status and ▲▼ indicators are shown on screen. Hardware validation pending."),
         initialComments=[comment("Djpd66", "connect a USB MIDI controller (Pioneer CDJ-400) to control Deck 3/4", 137, "", "2026-11-10")],
         ),
    dict(id="sampler-sequencer", version="1.0.0", category="sampler", issueNumber=293,
         author="EngineX Official", tags=["Sampler", "Sequencer", "8-Step", "Clock"],
         name=tri("8 步采样步进音序器", "8 步取樣步進音序器", "8-Step Sampler Sequencer"),
         summary=tri("8×8 采样步进音序器，支持 1/4·1/8·1/16 分频、摇摆与 MASTER 跟随。", "8×8 取樣步進音序器，支援 1/4·1/8·1/16 分頻、搖擺與 MASTER 跟隨。", "8×8 step sequencer for built-in sampler slots with 1/4·1/8·1/16 division, swing, and MASTER clock follow."),
         description=tri("基于公开 /Engine/Sampler<N>/Triggered 与 Loaded/Playing 状态的 8 步×8 槽采样步进音序器。支持 Play/Stop、1/4·1/8·1/16 步进分频、摇摆、跟随 MASTER 碟机节拍（/v1/enginex/clock）与手动 BPM 回退，并将音序样式持久化在 Mod 自有状态目录中。不触碰音频线程。", "基於公開 /Engine/Sampler<N>/Triggered 與 Loaded/Playing 狀態的 8 步×8 槽取樣步進音序器。支援 Play/Stop、1/4·1/8·1/16 步進分頻、搖擺、跟隨 MASTER 播放機節拍（/v1/enginex/clock）與手動 BPM 回退，並將音序樣式持久化於 Mod 自有狀態目錄中。不觸碰音訊執行緒。", "8-step × 8-slot pattern sequencer using public /Engine/Sampler<N>/Triggered, Loaded, and Playing state. Supports Play/Stop, 1/4·1/8·1/16 division, swing, MASTER deck tempo following (/v1/enginex/clock) plus manual BPM fallback, and persists the pattern in the Mod's own state directory without touching the audio thread."),
         initialComments=[],
         ),
    dict(id="cpu-ram-monitor", version="1.0.0", category="system", issueNumber=296,
         author="EngineX Official", tags=["CPU", "RAM", "Monitor", "Status Bar"],
         name=tri("CPU 与内存负载显示", "CPU 與記憶體負載顯示", "CPU & RAM Load"),
         summary=tri("在顶部状态栏时间旁实时显示 CPU 与内存占用。", "於頂部狀態列時間旁即時顯示 CPU 與記憶體佔用。", "Display live CPU and RAM load in the top status bar next to the clock."),
         description=tri("通过状态栏 TimeIndicator.qml 叠加层与轻量级 loopback Go helper（读取 /proc/stat 与 /proc/meminfo），在顶部时间旁每 2 秒刷新显示 CPU 与内存占用百分比。未启用或 helper 未运行时自动隐藏，不影响原生时钟显示。", "透過狀態列 TimeIndicator.qml 疊加層與輕量級 loopback Go helper（讀取 /proc/stat 與 /proc/meminfo），於頂部時間旁每 2 秒重新整理顯示 CPU 與記憶體佔用百分比。未啟用或 helper 未執行時自動隱藏，不影響原生時鐘顯示。", "Overlays TimeIndicator.qml in the top status bar and pairs it with a lightweight loopback Go helper reading /proc/stat and /proc/meminfo to display live CPU and RAM usage next to the clock every 2 seconds. Automatically hides the load readout if the helper is not running."),
         initialComments=[comment("Djpd66", "display CPU and RAM load at the top, next to the time", 296, "", "2026-11-17")],
         ),
    dict(id="usb-4ch-mixer", version="1.2.0", category="audio", issueNumber=381,
         author="EngineX Official", tags=["USB Audio", "DJM-450", "8ch", "24-bit", "Dual Layer"],
         name=tri("USB 四轨混音输出 (DJM-450)", "USB 四軌混音輸出 (DJM-450)", "USB 4-Channel Mixer (DJM-450)"),
         summary=tri("自动识别 DJM-450 插在左机或右机，导出双 SC5000 四层独立立体声（8 声道 48 kHz 24-bit PCM）并附独立 EXQM 节拍元数据通道。", "自動辨識 DJM-450 插在左機或右機，匯出雙 SC5000 四層獨立立體聲（8 聲道 48 kHz 24-bit PCM）並附獨立 EXQM 節拍中繼資料通道。", "Auto-detects DJM-450 on either Left or Right SC5000 and exports dual-deck 4-layer audio as an 8-channel 48 kHz S24_3LE stream to DJM-450 rear USB-B, with a separate EXQM beat metadata control path."),
         description=tri("面向 MixerX-450（Pioneer DJM-450 USB 4-track 模式 102）的可选官方静态 Go helper（armhf + arm64，无需外部工具）：默认 Auto 模式自动检测 DJM-450 插在左机还是右机并自动协商对端局域网音频，始终保持 Left A (CH1)、Right A (CH2)、Left B (CH3/AUX)、Right B (CH4/MIC) 固定 8 声道 48 kHz packed 24-bit（S24_3LE）顺序输出；也支持手动指定 Host/Sender、外接 USB 采集卡（零网线 PCM）及单机模式；内置 4 组不同频率（440/554/659/880 Hz）测试音与独立 EXQM v1 节拍元数据通道（250 ms 过期 / 500 ms 自动解除武装，不触碰 PCM 音频线程）。", "面向 MixerX-450（Pioneer DJM-450 USB 4-track 模式 102）的可選官方靜態 Go helper（armhf + arm64，無須外部工具）：預設 Auto 模式自動偵測 DJM-450 插在左機還是右機並自動協商對端區網音訊，始終維持 Left A (CH1)、Right A (CH2)、Left B (CH3/AUX)、Right B (CH4/MIC) 固定 8 聲道 48 kHz packed 24-bit（S24_3LE）順序輸出；亦支援手動指定 Host/Sender、外接 USB 擷取卡（零網線 PCM）及單機模式；內建 4 組不同頻率（440/554/659/880 Hz）測試音與獨立 EXQM v1 節拍中繼資料通道（250 ms 過期 / 500 ms 自動解除武裝，不觸碰 PCM 音訊執行緒）。", "Optional official static Go helper (armhf + arm64, zero external binaries) for MixerX-450 (Pioneer DJM-450 USB 4-track mode 102): Auto mode detects whether DJM-450 rear USB-B is plugged into the Left or Right SC5000 and negotiates the peer audio sender over LAN while preserving exact Left A (CH1), Right A (CH2), Left B (CH3/AUX), Right B (CH4/MIC) 8-channel 48 kHz packed 24-bit (S24_3LE) order. Also supports explicit Left/Right Host, external USB capture (zero LAN PCM), single-deck mode, 4 distinct test tones (440/554/659/880 Hz), and an isolated EXQM v1 beat metadata control path (250 ms stale / 500 ms auto-disarm)."),
         initialComments=[],
         ),
    dict(id="dual-os-switch", version="1.0.0", category="system", issueNumber=482,
         standalone_go="dual-os-helper",
         author="EngineX Official & @Djpd66", tags=["Dual OS", "Switch", "Control Center", "Boot Choice"],
         name=tri("双系统切换", "雙系統切換", "Dual OS Switch"),
         summary=tri("在 Engine OS 与用户自行安装于 /data/enginex/rkb 的第三方运行时之间一键切换并安全返回。", "於 Engine OS 與使用者自行安裝於 /data/enginex/rkb 的第三方執行時期之間一鍵切換並安全返回。", "Switch between Engine OS and a user-installed alternate runtime under /data/enginex/rkb with guaranteed return."),
         description=tri("官方独立静态 Go helper（armhf + arm64，无需 Python）与 QML 叠加层：在控制中心和 Web Console 中一键切换到用户自行安装于 /data/enginex/rkb/ 的兼容运行时，并支持可选开机选择（默认直接进入 Engine OS、开机询问 10 秒自动继续或仅本次启动自动切换）。严格校验 root 属主、非符号链接与权限，由 systemd 托管启动并在退出或崩溃时自动恢复 Engine OS。本 Mod 不包含任何第三方固件、二进制、密钥或解密代码。", "官方獨立靜態 Go helper（armhf + arm64，無須 Python）與 QML 疊加層：於控制中心與 Web Console 中一鍵切換至使用者自行安裝於 /data/enginex/rkb/ 的相容執行時期，並支援選用開機選擇（預設直接進入 Engine OS、開機詢問 10 秒自動繼續或僅本次啟動自動切換）。嚴格校驗 root 屬主、非符號連結與權限，由 systemd 託管啟動並於退出或當機時自動恢復 Engine OS。本 Mod 不包含任何第三方韌體、二進位檔、金鑰或解密程式碼。", "Official standalone static Go helper (armhf + arm64, zero Python) and QML overlay to switch from Control Center or the Web Console to a user-installed alternate runtime under /data/enginex/rkb/, with optional boot choice (Engine OS default, once-per-boot 10 s prompt, or crash-loop-guarded auto-switch). Validates root ownership, non-symlink paths, and permissions before handing off to systemd with automatic return to Engine OS on exit or crash. Ships no third-party firmware, binaries, keys, or decryption code."),
         initialComments=[comment("Djpd66", "Switch between Engine OS and an alternate runtime without reflashing", 482, "", "2026-12-16")],
         ),
    dict(id="keyboard-russian", version="1.0.0", category="keyboard", issueNumber=331,
         keyboard_locale="ru_RU", author="EngineX Official", tags=["Keyboard", "Russian", "On-screen"],
         name=tri("俄语键盘", "俄語鍵盤", "Russian Keyboard"),
         summary=tri("为屏幕键盘添加俄语布局。", "為螢幕鍵盤新增俄語佈局。", "Adds the Russian on-screen keyboard layout."),
         description=tri("官方 Mod：启用后在屏幕键盘布局中加入俄语；停用后恢复仅英文的默认布局。", "官方 Mod：啟用後在螢幕鍵盤佈局中加入俄語；停用後恢復僅英文的預設佈局。", "Official Mod adding Russian to the on-screen keyboard. Disabling it restores the English-only default."),
         initialComments=[]),
    dict(id="keyboard-hebrew", version="1.0.0", category="keyboard", issueNumber=331,
         keyboard_locale="he_IL", author="EngineX Official", tags=["Keyboard", "Hebrew", "On-screen", "OFL"],
         name=tri("希伯来语键盘", "希伯來語鍵盤", "Hebrew Keyboard"),
         summary=tri("为屏幕键盘添加希伯来语布局与字体。", "為螢幕鍵盤新增希伯來語佈局與字型。", "Adds the Hebrew on-screen keyboard layout and font."),
         description=tri("官方 Mod：附带 SIL Open Font License 字体，确保所有支持的碟机显示希伯来字母；停用后恢复仅英文的默认布局。", "官方 Mod：附帶 SIL Open Font License 字型，確保所有支援的播放器顯示希伯來字母；停用後恢復僅英文的預設佈局。", "Official Mod with an SIL Open Font License font so Hebrew glyphs render on supported decks. Disabling it restores the English-only default."),
         initialComments=[]),
    dict(id="web-browser", version="1.0.0", category="browser",
         standalone_go="enginex-mod-helper",
         author="DJPD66 - Piotr D.", tags=["Browser", "Control Center", "Tabs", "Bookmarks", "Keyboard", "Chromium"],
         name=tri("网页浏览器", "網頁瀏覽器", "Web Browser"),
         summary=tri("控制中心网页浏览器：1–2 个标签页、书签、会话恢复、可收起屏幕键盘与进程控制。", "控制中心網頁瀏覽器：1–2 個分頁、書籤、工作階段還原、可收合螢幕鍵盤與行程控制。", "Control Center web browser: 1–2 tabs, bookmarks, session restore, hideable on-screen keyboard and process control."),
         description=tri("官方 Mod：在控制中心新增 Browser 磁贴。打开全屏 QML 浏览器覆盖层，运行时不停止 Engine 音频线程；支持 1–2 个标签页、地址栏、前进/后退/刷新、书签、跨重启/断电的会话保存、可收起屏幕键盘（含波兰语字母）、最小化/关闭/重启以及通道 1–4 选择（默认通道 1）。内置零下载阅读器模式；另可按需从 Debian trixie 下载并校验 Chromium headless shell 150（2026 年 12 月，约 97 MB）以获得现代网页兼容性。Chromium 运行时解压到 Mod 状态目录并以非 root 身份运行；页面音频默认静音，避免影响 DJ 混音；将音频路由到 Engine 混音器通道需要核心 browser-in hook 功能。需 EngineX OS 5.4.0+ 的标准性能模式。本 Mod 覆盖 Sampler Volume 条目（保留原采样器音量步进），不触碰 Day Mode，因此与 dual-os-switch 相互独立，可同时启用。无网络时安装会在下载前停止并提示离线。", "官方 Mod：在控制中心新增 Browser 磁貼。開啟全螢幕 QML 瀏覽器覆蓋層，執行時不停止 Engine 音訊執行緒；支援 1–2 個分頁、網址列、前進/後退/重新整理、書籤、跨重啟/斷電的工作階段保存、可收合螢幕鍵盤（含波蘭語字母）、最小化/關閉/重啟以及通道 1–4 選擇（預設通道 1）。內建零下載閱讀器模式；另可按需從 Debian trixie 下載並校驗 Chromium headless shell 150（2026 年 12 月，約 97 MB）以獲得現代網頁相容性。Chromium 執行時期解壓縮到 Mod 狀態目錄並以非 root 身分執行；頁面音訊預設靜音，避免影響 DJ 混音；將音訊路由到 Engine 混音器通道需要核心 browser-in hook 功能。需 EngineX OS 5.4.0+ 的標準效能模式。本 Mod 覆蓋 Sampler Volume 項目（保留原取樣器音量步進），不觸碰 Day Mode，因此與 dual-os-switch 相互獨立，可同時啟用。無網路時安裝會在下載前停止並提示離線。", "Official Mod adding a Browser tile to Control Center. Opens a full-screen QML browser overlay without stopping Engine or its audio threads; supports 1–2 tabs, address bar, back/forward/reload, bookmarks, session persistence across reboots and power loss, a hideable on-screen keyboard with Polish letters, minimize/close/restart, and channel 1–4 selection (default 1). Ships a zero-download reader fallback and can install a SHA-256-verified Chromium headless shell 150 from Debian trixie (December 2026, about 97 MB) on demand for modern web compatibility. The Chromium runtime is extracted under Mod state and runs unprivileged; page audio is muted by default so it cannot disturb the DJ mix; routing browser audio into an Engine mixer channel needs the core browser-in hook feature. Requires EngineX OS 5.4.0+ Standard Performance Mode. The Browser tile overlays the Sampler Volume entry (keeping the original sampler-volume stepper) and does not touch Day Mode, so it is independent of dual-os-switch and both can be enabled together. With no internet, install stops before downloading and reports an offline state."),
         initialComments=[]),
    dict(id="youtube-player", version="1.0.0", category="video",
         standalone_go="enginex-mod-helper",
         author="DJPD66 - Piotr D.", tags=["YouTube", "Video", "Player", "Control Center", "Audio"],
         name=tri("YouTube 播放器", "YouTube 播放器", "YouTube Player"),
         summary=tri("独立的 YouTube 播放器：144p/240p/360p、搜索、播放列表/收藏/历史、可移动窗口和音频路由设置。", "獨立的 YouTube 播放器：144p/240p/360p、搜尋、播放清單/收藏/歷史、可移動視窗與音訊路由設定。", "Separate YouTube player: 144p/240p/360p quality cap, search, playlists/favorites/history, movable window and audio routing settings."),
         description=tri("官方 YouTube 模块：在控制中心新增独立磁贴（保留原蓝牙音量磁贴），使用 Chromium headless 引擎并限制视频质量到 144p/240p/360p，支持搜索、播放列表、收藏、最近记录、窗口最小化/最大化/移动/缩放/关闭，以及与其它媒体模块共用的音频路由设置（耳机/分裂/混音器通道 1–4）。播放期间固定在 CPU3、nice/ionice 并受内存看门狗保护，页面音频默认静音，不能拖垮演出。", "官方 YouTube 模組：在控制中心新增獨立磁貼（保留原藍牙音量磁貼），使用 Chromium headless 引擎並限制影片品質到 144p/240p/360p，支援搜尋、播放清單、收藏、最近記錄、視窗最小化/最大化/移動/縮放/關閉，以及與其他媒體模組共用的音訊路由設定（耳機/分裂/混音器通道 1–4）。播放期間固定在 CPU3、nice/ionice 並受記憶體看門狗保護，頁面音訊預設靜音，不能拖垮演出。", "Official YouTube Mod: adds a separate Control Center tile alongside the preserved Bluetooth Device Volume tile using the Chromium headless engine with video capped at 144p/240p/360p, search, playlists, favorites, recent history, window minimize/maximize/move/resize/close, and shared audio routing settings (headphones/slip/mixer channels 1–4). Runs pinned to CPU3, nice/ionice with a RAM watchdog; page audio is muted by default so it cannot disturb a DJ set."),
         initialComments=[]),
    dict(id="netflix-player", version="1.0.0", category="video",
         standalone_go="enginex-mod-helper",
         author="DJPD66 - Piotr D.", tags=["Netflix", "Video", "Player", "Control Center", "Audio", "DRM"],
         name=tri("Netflix 播放器", "Netflix 播放器", "Netflix Player"),
         summary=tri("独立的 Netflix 安全窗口外壳：窗口控制与音频路由设置；Netflix 播放需要 Widevine DRM。", "獨立的 Netflix 安全視窗外殼：視窗控制與音訊路由設定；Netflix 播放需要 Widevine DRM。", "Separate Netflix secure window shell: window controls and audio routing settings; Netflix playback requires Widevine DRM."),
         description=tri("官方 Netflix 模块：在控制中心新增独立磁贴（保留原 Fader Echo 磁贴），提供安全的嵌入窗口、最小化/最大化/移动/缩放/关闭以及共用的音频路由设置（耳机/分裂/混音器通道 1–4）。Netflix 播放需要专有 Widevine DRM，本开源模块不包含该组件；在没有 Widevine 运行时的情况下会显示说明而不会解密内容。", "官方 Netflix 模組：在控制中心新增獨立磁貼（保留原 Fader Echo 磁貼），提供安全的嵌入視窗、最小化/最大化/移動/縮放/關閉以及共用的音訊路由設定（耳機/分裂/混音器通道 1–4）。Netflix 播放需要專有 Widevine DRM，本開源模組不包含該元件；在沒有 Widevine 執行時的情況下會顯示說明而不會解密內容。", "Official Netflix Mod: adds a separate Control Center tile alongside the preserved Fader Echo tile with a secure embedded window, minimize/maximize/move/resize/close and shared audio routing settings (headphones/slip/mixer channels 1–4). Netflix playback requires proprietary Widevine DRM which this open-source Mod does not include; without a Widevine runtime it explains the requirement instead of decrypting content."),
         initialComments=[]),
    # Community Mod: the author's mod.json and QML are packaged unchanged (no helper, no script).
    dict(id="settings-polish", version="1.1.0", category="ui", issueNumber=219, community=True,
         compatibility="EngineX OS 5.4.0.3",
         author="JaviLabarumDJ", tags=["Settings", "Layout", "QML", "Style"],
         name=tri("设置界面美化", "設定介面美化", "Settings Polish"),
         summary=tri("更清爽的设置与布局页面：分段式选项、对齐的标题、圆角按钮。", "更清爽的設定與版面頁面：分段式選項、對齊的標題、圓角按鈕。", "Cleaner Settings and Layout screens: segmented options, aligned headlines, rounded buttons."),
         description=tri("纯 QML 社区 Mod：列表选项变为分段式控件（选中项以当前主题色描边），分区标题与各行对齐，入口按钮与旋转框加减按钮改为圆角。仅改变外观，完整保留 EngineX OS 5.4.0.3 的自适应选项宽度、长列表 SpinBox 折叠与换行堆叠规则，选择与数值行为完全一致；停用或卸载后还原原厂文件。需 Engine OS 5.4.0+。", "純 QML 社群 Mod：清單選項變為分段式控制項（選中項以目前主題色描邊），分區標題與各列對齊，入口按鈕與旋轉框加減按鈕改為圓角。僅改變外觀，完整保留 EngineX OS 5.4.0.3 的自適應選項寬度、長清單 SpinBox 摺疊與換行堆疊規則，選擇與數值行為完全一致；停用或解除安裝後還原原廠檔案。需 Engine OS 5.4.0+。", "Declarative-QML community Mod: list options become a segmented control (the chosen one outlined in the active colour), section headlines line up with the rows, and entry and SpinBox buttons are rounded. Visual only: preserves EngineX OS 5.4.0.3's measured option widths, SpinBox fallback for long/crowded lists, stacked rows, and exact selection behaviour; stock files come back when disabled or removed. Requires Engine OS 5.4.0+."),
         initialComments=[],
         ),
    dict(id="prime4-steady-leds", version="0.1.0", category="interface", issueNumber=414, community=True,
         compatibility="Engine OS 5.3.0", supportedBoards=["jc11"],
         author="Sebluu", tags=["PRIME 4", "JC11", "LED", "QML", "Experimental"],
         name=tri("PRIME 4 常亮 LED", "PRIME 4 恆亮 LED", "PRIME 4 Steady LEDs"),
         summary=tri("实验性初代 PRIME 4 / JC11 Mod：DJ-FX/Sweep-FX LED 常亮，PLAY 仅播放时点亮。", "實驗性初代 PRIME 4 / JC11 Mod：DJ-FX/Sweep-FX LED 恆亮，PLAY 僅播放時點亮。", "Experimental original PRIME 4 / JC11 Mod: steady DJ-FX/Sweep-FX LEDs; PLAY on only while playing."),
         description=tri("纯 QML 社区 Mod（实验性，仅限初代 PRIME 4 / JC11 与 Engine OS 5.3.0）：覆盖 PlayCue.qml、DJFxActivate.qml 与 SweepFxSelect.qml，使 DJ-FX ON 与 Sweep-FX 选择 LED 保持常亮，并使 PLAY LED 在暂停、曲终或空槽时熄灭。启用或停用后需重启 Engine UI 生效；停用或卸载后还原原厂文件。", "純 QML 社群 Mod（實驗性，僅限初代 PRIME 4 / JC11 與 Engine OS 5.3.0）：覆蓋 PlayCue.qml、DJFxActivate.qml 與 SweepFxSelect.qml，使 DJ-FX ON 與 Sweep-FX 選擇 LED 保持恆亮，並使 PLAY LED 在暫停、曲終或空槽時熄滅。啟用或停用後需重啟 Engine UI 生效；停用或解除安裝後還原原廠檔案。", "Declarative-QML community Mod (experimental, original PRIME 4 / JC11 and Engine OS 5.3.0 only): overlays PlayCue.qml, DJFxActivate.qml and SweepFxSelect.qml so DJ-FX ON and Sweep-FX selection LEDs stay steady and PLAY stays off while paused, ended or empty. Engine UI restart required after enable/disable; stock files come back when disabled or removed."),
         initialComments=[],
         ),
    dict(id="splash-manager", version="1.0.3", category="ui", issueNumber=170, community=True,
         compatibility="EngineX OS 5.4.0.3",
         standalone_go="splash-server", license="MIT",
         author="DJ MR. BROWN (@Frequenzbetrieb)",
         tags=["Splash", "Boot Screen", "PNG", "Web UI", "16:9", "Portrait"],
         name=tri("开机画面管理器", "開機畫面管理器", "Splash Manager"),
         summary=tri("在局域网 :8081 上传并管理所有语言包与屏幕比例的 Engine 启动画面。", "於區網 :8081 上傳並管理所有語言包與螢幕比例的 Engine 啟動畫面。", "Upload and manage custom Engine startup splash screens on LAN :8081 across all language packs and screen geometries."),
         description=tri("独立静态 Go 社区 Mod（#170，原作者 DJ MR. BROWN，MIT 协议；armhf + arm64，无需 Python）：在 :8081 提供暗色拖拽网页界面上传自定义 PNG（限 4 MiB / 4096×4096，逐块校验 CRC），动态发现所有语言包并覆盖 16:10、16:9 与竖屏三种 SplashScreen 变体；记录原厂文件是否存在以便停用/卸载时彻底还原与清理，固件更新后自动备份新版原厂图并重新应用；正常关机/重启（SIGTERM）保留自定义画面，仅在显式停用/卸载或点击恢复默认时还原。", "獨立靜態 Go 社群 Mod（#170，原作者 DJ MR. BROWN，MIT 授權；armhf + arm64，無須 Python）：於 :8081 提供暗色拖曳網頁介面上傳自訂 PNG（限 4 MiB / 4096×4096，逐塊校驗 CRC），動態探索所有語言包並覆蓋 16:10、16:9 與直螢幕三種 SplashScreen 變體；記錄原廠檔案是否存在以便停用/卸載時徹底還原與清理，韌體更新後自動備份新版原廠圖並重新套用；正常關機/重啟（SIGTERM）保留自訂畫面，僅於明確停用/卸載或點擊恢復預設時還原。", "Standalone static Go community Mod (#170, originally by DJ MR. BROWN, MIT license; armhf + arm64, no Python needed): serves a dark drag-and-drop Web UI on :8081 to upload a custom PNG (4 MiB / 4096×4096 limit with per-chunk CRC validation), dynamically discovers all language packs and updates 16:10, 16:9, and portrait SplashScreen variants; tracks whether stock variants existed so disable/uninstall restores or removes them cleanly, survives EngineX OS firmware updates by backing up updated stock files and re-applying custom.png, and preserves the custom splash across normal deck reboots (SIGTERM), restoring only on explicit stop/disable/uninstall or Restore Default."),
         initialComments=[comment("Frequenzbetrieb", "Splash Manager for EngineX OS (#170)", 170, "", "2026-12-08")],
         ),
]

# Preserve the reviewed upstream archive exactly, including the author's checksum.
THEME = dict(
    id="xdj-az-ui-theme", version="3.0.0", category="ui", issueNumber=457,
    author="dinjay732-source", official=False, license="MIT", runtimeStatus="declarative-qml",
    name=tri("XDJ-AZ 界面主题", "XDJ-AZ 介面主題", "XDJ-AZ UI theme"),
    summary=tri("快速载入、歌单分层浏览与蓝色波形。", "快速載入、歌單分層瀏覽與藍色波形。",
                "Quick load, nested playlist browsing and blue waveforms."),
    description=tri("作者标明支持 EngineX OS 5.4.0.3+。尚未在真机验证。",
                    "作者標明支援 EngineX OS 5.4.0.3+。尚未在真機驗證。",
                    "The author lists EngineX OS 5.4.0.3+. Hardware validation is pending."),
    models="PRIME 4 G2 · PRIME 4 · PRIME 4+", supportedBoards=["jp24", "jc11s", "jc11"],
    compatibility="EngineX OS 5.4.0.3+", hardwareValidation="not-tested",
    sourceUrl="https://github.com/Cd1s/EngineX-OS/issues/457",
    downloadUrl="mods/packages/xdj-az-ui-theme-3.0.0.tar.gz", size=142835,
    sha256="daeb3d70ac73252640cddc634d69dbe22e9f27e0d6803a37d54641ded5f7c53f")


def json_bytes(value):
    return (json.dumps(value, ensure_ascii=False, indent=2) + "\n").encode()


def with_registry_override(entry, override):
    """The catalogue entry with a Mod's registry_override applied: overridden keys keep their place, new keys
    (supersededBy) follow "version"."""
    out = {}
    for key, value in entry.items():
        out[key] = override.get(key, value)
        if key == "version":
            out.update({k: v for k, v in override.items() if k not in entry})
    return out


HELPERS = {"armv7": dict(GOARCH="arm", GOARM="7"), "arm64": dict(GOARCH="arm64")}

# Archives whose Go programs were built with a newer Go than the build hosts' pinned toolchain (Go 1.27.1).
# Rebuilding them here would downgrade their Go runtime, so the builder keeps exactly these committed bytes:
# a build leaves them as they are and --check accepts them only with this sha256, and only when every file
# other than the Go programs in bin/ equals what the committed sources build today. Any other archive for
# them fails. Drop an entry when the hosts' Go is at least the version named, and rebuild.
PINNED_ARCHIVES = {
    "dual-os-switch-1.0.0.tar.gz": (
        "b57df81a412f2a74561868870ac2005e1ac21db930dbc136ed8f7bff40f1f70b",
        "dual-os-helper built with go1.27.3 (2026-12-16), newer than the build hosts' Go 1.27.1"),
    "splash-manager-1.0.3.tar.gz": (
        "9924c0ba0744b028c277d6bd94d93135bf0ed9e3c784c7ce0c4e0579d2450060",
        "splash-server built with go1.27.3 (2026-12-08), newer than the build hosts' Go 1.27.1"),
}


def pinned_archive(path, files):
    """The committed bytes of a PINNED_ARCHIVES entry, after checking its sha256 and that it holds exactly the
    files built from the committed sources, byte for byte apart from the Go programs in bin/."""
    sha, reason = PINNED_ARCHIVES[path.name]
    blob = path.read_bytes()
    assert hashlib.sha256(blob).hexdigest() == sha, f"{path.name}: not the pinned archive ({reason})"
    with tarfile.open(fileobj=io.BytesIO(blob), mode="r:gz") as tar:
        packed = {m.name: tar.extractfile(m).read() for m in tar.getmembers()}
    assert set(packed) == set(files), f"{path.name}: files differ from the committed sources ({reason})"
    for name, data in files.items():
        if name.startswith("bin/"):
            assert packed[name][:4] == b"\x7fELF", f"{path.name}: {name} is not an ELF binary"
        else:
            assert packed[name] == data, f"{path.name}: {name} differs from the committed source ({reason})"
    return blob


def build_helpers(out):
    """One static helper per architecture; -trimpath keeps builds reproducible for a given Go."""
    import os
    for arch, env in HELPERS.items():
        target = out / f"enginex-mod-helper-{arch}"
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=",
                        "-o", str(target), "./docs/mods/src/helper"], cwd=ROOT, check=True,
                       env=dict(os.environ, CGO_ENABLED="0", GOOS="linux", GOFLAGS="", **env))
    return {arch: (out / f"enginex-mod-helper-{arch}").read_bytes() for arch in HELPERS}


def build_standalone_go(out, mid, binary_name):
    for arch, env in HELPERS.items():
        target = out / f"{binary_name}-{arch}"
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=",
                        "-o", str(target), f"./docs/mods/src/{mid}"], cwd=ROOT, check=True,
                       env=dict(os.environ, CGO_ENABLED="0", GOOS="linux", GOFLAGS="", **env))
    return {arch: (out / f"{binary_name}-{arch}").read_bytes() for arch in HELPERS}


def go_sources(mid):
    files = {}
    for part in ("helper", "modkit", mid):
        for source in sorted((SRC / part).glob("*.go")):
            if not source.name.endswith("_test.go"):
                files[f"src/{part}/{source.name}"] = source.read_bytes()
    return files


EXTRA_QML = {
    "cpu-ram-monitor": {
        "TimeIndicator.qml": "Skins/Embedded/Views/StatusBar/Indicators/TimeIndicator.qml",
    },
}


def package_files(mod, helpers, standalone_bins):
    mid = mod["id"]
    if mod.get("keyboard_locale"):
        manifest = json.loads((SRC / mid / "mod.json").read_text())
        files = {"mod.json": json_bytes(manifest), "README.md": (SRC / mid / "README.md").read_bytes(), "LICENSE": (ROOT / "LICENSE").read_bytes()}
        for src in sorted((SRC / mid / "keyboard_layouts").rglob("*.qml")):
            rel = src.relative_to(SRC / mid).as_posix()
            files[rel] = src.read_bytes()
        if mid == "keyboard-hebrew":
            files["OFL.txt"] = (SRC / mid / "OFL.txt").read_bytes()
            font = SRC / mid / "keyboard_layouts" / "he_IL" / "NotoSansHebrew-Regular.ttf"
            files[font.relative_to(SRC / mid).as_posix()] = font.read_bytes()
        return files
    if mod.get("standalone_go"):
        bin_name = mod["standalone_go"]
        license_path = SRC / mid / "LICENSE"
        if not license_path.is_file():
            license_path = ROOT / "LICENSE"
        files = {
            "mod.json": (SRC / mid / "mod.json").read_bytes(),
            "README.md": (SRC / mid / "README.md").read_bytes(),
            "LICENSE": license_path.read_bytes(),
            "start.sh": (SRC / mid / "start.sh").read_bytes(),
        }
        maintaining_path = SRC / mid / "MAINTAINING.md"
        if maintaining_path.is_file():
            files["MAINTAINING.md"] = maintaining_path.read_bytes()
        for src_qml in json.loads(files["mod.json"]).get("qmlFiles", {}):
            files[src_qml] = (SRC / mid / src_qml).read_bytes()
        for arch, blob in standalone_bins[mid].items():
            files[f"bin/{bin_name}-{arch}"] = blob
        for source in sorted((SRC / mid).glob("*.go")):
            if not source.name.endswith("_test.go"):
                files[f"src/{mid}/{source.name}"] = source.read_bytes()
        return files
    if mod.get("community"):
        # The author's manifest and QML verbatim, plus our README; no helper, script or repo LICENSE.
        files = {"mod.json": (SRC / mid / "mod.json").read_bytes(), "README.md": (SRC / mid / "README.md").read_bytes()}
        for src_qml in json.loads(files["mod.json"])["qmlFiles"]:
            files[src_qml] = (SRC / mid / src_qml).read_bytes()
        return files
    qml_files = {"Panel.qml": f"EngineXMods/{mid}/Panel.qml"}
    qml_files.update(EXTRA_QML.get(mid, {}))
    manifest = {key: mod[key] for key in ("id", "version", "author", "category")}
    manifest.update(name=mod["name"]["e"], description=mod["description"]["e"], official=True,
                    homepage="https://enginexdj.com/#mods", license="GPL-3.0-or-later",
                    qmlFiles=qml_files,
                    script="tailscale-helper.sh" if mid == "tailscale-remote" else "start.sh")
    files = {"mod.json": json_bytes(manifest),
             "README.md": (SRC / mid / "README.md").read_bytes(),
             "LICENSE": (ROOT / "LICENSE").read_bytes()}
    for src_qml in qml_files:
        files[src_qml] = (SRC / mid / src_qml).read_bytes()
    if mid == "tailscale-remote":
        files["tailscale-helper.sh"] = (SRC / mid / "tailscale-helper.sh").read_bytes()
    else:
        for arch, blob in helpers.items():
            files[f"bin/enginex-mod-helper-{arch}"] = blob
        files.update(go_sources(mid))
        files["start.sh"] = (SRC / "start.sh").read_bytes().replace(b"@MOD_ID@", mid.encode())
    presets_dir = SRC / mid / "presets"
    if presets_dir.is_dir():
        for preset in sorted(presets_dir.glob("*.json")):
            files[f"presets/{preset.name}"] = preset.read_bytes()
    return files


def archive(files):
    out = io.BytesIO()
    with gzip.GzipFile(fileobj=out, mode="wb", filename="", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.USTAR_FORMAT) as tar:
            for name, data in sorted(files.items()):
                entry = tarfile.TarInfo(name)
                entry.size = len(data)
                entry.mode = 0o755 if name.endswith(".sh") or name.startswith("bin/") else 0o644
                entry.mtime = 0
                tar.addfile(entry, io.BytesIO(data))
    return out.getvalue()


def validate(files):
    manifest = json.loads(files["mod.json"])
    assert re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}", manifest["id"])
    assert (manifest.get("qmlFiles") or manifest.get("script")) and ("script" not in manifest or manifest["script"] in files)
    for src, dst in manifest.get("qmlFiles", {}).items():
        assert not Path(dst).is_absolute() and ".." not in Path(dst).parts and dst.endswith(".qml")
        assert 0 < len(files[src]) <= 512 * 1024
        files[src].decode("utf-8")
    for src, dst in manifest.get("assets", {}).items():
        assert not Path(dst).is_absolute() and ".." not in Path(dst).parts
        assert dst.startswith("keyboard_layouts/")
        assert 0 < len(files[src]) <= 4 * 1024 * 1024
    for name, data in files.items():
        assert not Path(name).is_absolute() and ".." not in Path(name).parts
        # A Mac checkout leaves AppleDouble ._ files and .DS_Store next to the sources; the 1.0.0 keyboard
        # archives shipped ._main.qml and friends that way. They never go into a package.
        assert not any(part.startswith("._") or part in (".DS_Store", "__MACOSX") for part in Path(name).parts), \
            f"{name}: macOS metadata file, remove it from the sources"
        # The decks have no Python (#208): no package may ship or call it.
        assert not name.endswith((".py", ".pyc")), f"{name}: no Python on the deck"
        if name.endswith((".sh", ".qml")):
            assert b"python" not in data.lower(), f"{name} mentions python"
        if name.startswith("bin/"):
            assert data[:4] == b"\x7fELF", f"{name} is not an ELF binary"
        if name.endswith(".sh"):
            subprocess.run(["sh", "-n"], input=data, check=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="verify committed outputs without writing")
    parser.add_argument("--only", help="build or check only one mod id and update only its registry.json entry")
    args = parser.parse_args()
    selected = [mod for mod in MODS if not args.only or mod["id"] == args.only]
    assert selected, f"unknown mod id: {args.only}"
    need_shared_helper = any(
        not mod.get("community") and not mod.get("standalone_go")
        and not mod.get("keyboard_locale") and mod["id"] != "tailscale-remote"
        for mod in selected
    )
    registry = (
        json.loads((DEST / "registry.json").read_text()) if args.only
        else dict(version=1, updatedAt=DATE, mods=[])
    )
    registry["updatedAt"] = DATE
    with tempfile.TemporaryDirectory() as temp:
        helpers = build_helpers(Path(temp)) if need_shared_helper else {}
        standalone_bins = {mod["id"]: build_standalone_go(Path(temp), mod["id"], mod["standalone_go"])
                           for mod in selected if mod.get("standalone_go")}
    for mod in selected:
        files = package_files(mod, helpers, standalone_bins)
        validate(files)
        blob = archive(files)
        assert blob == archive(files), "archive must be deterministic"
        path = DEST / "packages" / f'{mod["id"]}-{mod["version"]}.tar.gz'
        if path.name in PINNED_ARCHIVES:
            blob = pinned_archive(path, files)
        if not args.check:
            for stale in (DEST / "packages").glob(f'{mod["id"]}-*.tar.gz'):
                if stale != path:
                    stale.unlink()
        if args.check:
            assert path.read_bytes() == blob, f"stale package: {path}"
        else:
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(blob)
        community = mod.get("community", False)
        has_standalone = bool(mod.get("standalone_go"))
        runtime_status = (
            "system-api-required" if mod["id"] == "tailscale-remote"
            else "declarative-qml" if mod.get("keyboard_locale")
            else "background-helper" if (not community or has_standalone)
            else "declarative-qml"
        )
        entry = dict({k: v for k, v in mod.items() if k not in ("community", "standalone_go", "license", "registry_override")},
                     official=not community, downloadUrl=f"mods/packages/{path.name}",
                     sha256=hashlib.sha256(blob).hexdigest(), size=len(blob),
                     models="PRIME 4 (JC11)" if mod["id"] == "prime4-steady-leds" else "All 16 Models",
                     hardwareValidation="not-tested", stars=0, downloads=0,
                     license=mod.get("license", "GPL-3.0-or-later" if not community else "Community"),
                     sourceUrl="https://github.com/Cd1s/EngineX-OS/tree/main/docs/mods/src" + (f"/{mod['id']}" if (community or has_standalone) else ""),
                     runtimeStatus=runtime_status,
                     **({} if (community and not has_standalone) or mod["id"] == "tailscale-remote" or mod.get("keyboard_locale") else dict(helperArch=["armv7", "arm64"], requiresPython=False)))
        if mod.get("registry_override"):
            entry = with_registry_override(entry, mod["registry_override"])
        if args.only:
            replaced = False
            for idx, existing in enumerate(registry["mods"]):
                if existing.get("id") == mod["id"]:
                    registry["mods"][idx] = entry
                    replaced = True
                    break
            if not replaced:
                registry["mods"].append(entry)
        else:
            registry["mods"].append(entry)
        print(f'{mod["id"]}: {len(files)} files, {len(blob)} bytes, sha256={entry["sha256"]}')
    if not args.only:
        theme = (DEST.parent / THEME["downloadUrl"]).read_bytes()
        assert hashlib.sha256(theme).hexdigest() == THEME["sha256"] and len(theme) == THEME["size"]
        registry["mods"].append(THEME)
    data = json_bytes(registry)
    if args.check:
        assert (DEST / "registry.json").read_bytes() == data, "stale registry"
    else:
        (DEST / "registry.json").write_bytes(data)
    print("PASS: deterministic archives, static helpers, shell syntax, no Python and registry integrity")


if __name__ == "__main__":
    main()
