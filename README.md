# 🎮 CS2 Better Auto Director

<div align="center">

```
╔══════════════════════════════════════════════════════════════╗
║        CS2 Better Auto Director                              ║
║                                                              ║
║  Intelligent automatic spectating                            ║
║  Automatically switches to exciting player encounters        ║
╚══════════════════════════════════════════════════════════════╝
```

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://go.dev)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-blue?style=flat&logo=windows)](https://github.com)
[![License](https://img.shields.io/badge/License-Free-green?style=flat)](LICENSE)

</div>

---

## ⚡ Quick Start (3 Steps)

### 1. Installation

**Windows Installer (recommended):**
1. [Download CS2BetterAutoDirector-Setup.exe](https://github.com/zGLados/cs2-better-autodirector/releases/latest)
2. Run and follow instructions (copies configs automatically)

**Or Portable:**
- Just download `cs2-better-autodirector.exe` and run (no installation)
- Copy configs manually to `Steam\...\csgo\cfg\`

### 2. Prepare CS2 (once per session)

1. Start CS2 and join a match as a **spectator**
2. Open console (`) and enter:
   ```
   exec spectator_bindings
   ```
3. Done! ✅

### 3. Start Program

**Start GUI:**
```cmd
cs2-better-autodirector.exe
```
→ The dashboard opens:

![Dashboard before starting](docs/images/dashboard-stopped.png)

**In the dashboard:**
1. Click **▶ Start**
2. Switch back to CS2 (Alt+Tab) and keep it in the foreground – the camera now switches automatically to the exciting scenes

While it runs, the dashboard shows the state, the player on camera (🎥 in the scoreboard), statistics, the top encounters and a live log:

![Dashboard while the auto director is running](docs/images/dashboard.png)

Click **⏹ STOP** to take over the camera yourself, **▶ Start** to hand it back.

**Or CLI mode (no GUI):**
```cmd
cs2-better-autodirector.exe -nogui
```

**Note:** The toggle for the spectator keys (F9 by default) is already configured in the bindings.

### 4. Optional: Camera Mode and Settings

Click **⚙️ Settings** to change the camera mode and the priority values. Settings apply right after **💾 Save Settings** and can be exported and imported as JSON.

![Settings page with the camera mode on top](docs/images/settings.png)

- **⚔️ Encounters (recommended)** – the default: follows the most exciting fight, kills and damage.
- **🔮 Kill prediction (experimental)** – a model trained on real demos picks the player most likely to get the next kill. The scoreboard then shows each player's chance of a kill in the next 3 seconds:

![Dashboard in kill-prediction mode with kill chances](docs/images/dashboard-prediction.png)

### 5. Updates

The installed version is shown next to the title. On start the app asks GitHub once whether a newer release exists; if so, a notice appears:

![Update notice in the dashboard](docs/images/update-banner.png)

- **⬇ Install update** (installer version): downloads the new installer, checks its size and SHA-256 checksum, installs it silently into the same folder and starts the app again. Your settings stay.
- **⬇ Download** (portable exe): opens the release page to download the new exe.
- **📄 Release notes**: what is new.

The check sends nothing but the request for the latest release (no personal data) and can be switched off in **⚙️ Settings → 🔔 Updates**:

![Updates section in the settings](docs/images/settings-updates.png)

---

## 📂 Project Structure

```
cs2-better-autodirector/
├── gui/                            # Wails application (Go + Frontend)
│   ├── main.go                     # Entry point (GUI + CLI mode)
│   ├── director/                   # Camera decision logic (also used by tools/replay)
│   ├── frontend/                   # Dashboard UI (HTML/CSS/JS)
│   └── build/bin/                  # Compiled executable
├── config/                         # CS2 config files (GSI & bindings)
├── scripts/                        # Build & installer automation
├── tools/replay/                   # Offline demo replay: measure the camera on real demos
├── docs/                           # Documentation (BUILD.md, CAMERA_PRIORITY.md)
└── logs/                           # Runtime logs (auto-created)
```

See [docs/BUILD.md](docs/BUILD.md) for detailed project structure and build instructions.

---

## ✨ Features

🎯 **Intelligent Encounter Prediction**
- Automatically detects when players from different teams are approaching each other
- Advanced priority system: distance (most important!), equipment value, kills, HP
- **Current player bonus:** Camera stays with players in active fights (+100 priority)
- Smart distance thresholds: Focuses on 0-2000 units (where kills actually happen)

⚡ **Smart Switching**
- Automatically switches to the most exciting encounters
- Prioritizes close-range fights (< 300 units = +150 priority!)
- **Camera stability:** Stays with current player if they're in action
- **Dead player detection:** Immediately switches away when spectated player dies
- **Aim awareness:** Uses the aim direction from GSI – players looking at each other are a likely duel, players looking away are probably behind a wall
- **Kill follow:** After any gun kill the camera follows the killer if enemies are still nearby
- **No ping-pong:** Stays at least 4 s on a player; a new encounter must clearly beat the current one (even more when going back)
- **Phase-aware switching:**
  - 🔄 **Freezetime/Warmup**: 5 seconds max per player with team alternation for dynamic viewing
  - ⏸️ **Timeout**: 10 seconds max per player
  - 🎮 **Live rounds**: 15 seconds max (25s during active encounters)
  - ⚡ **Clutch situations** (≤4 players): 1 second rate limit for faster action
- Rate limiting: Adaptive (2s in freezetime, 1s in clutch, 2s normal)

📊 **Sophisticated Priority Algorithm**
- Distance-based (150 to 20 points based on range)
- Equipment value consideration
- Skill level tracking (kills × 3.0 multiplier)  
- Health status awareness
- Defuser bonus for bomb situations
- 👉 **[Full priority system documentation](docs/CAMERA_PRIORITY.md)**

🎯 **Advanced Event Detection**
- **Sniper System:**
  - Sniper duel detection (+100 bonus, +30 for AWP duels)
  - AWP kill tracking (+200 bonus, immediate switch)
  - Scout kill tracking (+150 bonus)
  - Smart switching (respects ongoing sniper action)
- **Damage Detection:**
  - Real-time HP tracking
  - Identifies damage dealers (20+ HP loss)
  - Smart filtering (excludes grenades, molotovs)
  - Immediate switch to shooter (+40 bonus for 5s)
- **Upset Victory:**
  - Detects underdog wins (+100 bonus)
  - Immediate switch to winner

🔮 **Experimental: Kill-Prediction Camera** (Settings → Camera Mode, or `-predict`)
- A small model trained on real demos estimates for every player the chance of a kill in the next 3 seconds; the camera goes to the most likely player
- Off by default – the encounter logic above stays the default until the model is measured on more demos
- Switch it on in **⚙️ Settings → 🎥 Camera Mode**; the flag `-predict` forces it on for one run
- Measure and retrain it with [tools/replay](tools/replay/README.md)

🎨 **Modern GUI Dashboard**
- Live status display (current player, uptime, switches)
- Real-time player table (HP, armor, K/D, weapons, money)
- Top encounters rankings with priorities
- Live event log stream
- Statistics dashboard (sniper kills, upset victories, damage detections, killers followed)
- Camera mode switch (encounters / experimental kill prediction) in the settings
- Player on camera highlighted in the scoreboard; kill chances in prediction mode
- Dark gaming-style theme
- Built with Wails (native cross-platform application)

 **CLI Mode Available**
- Run with `-nogui` flag for terminal mode
- Same functionality without graphical interface
- Perfect for servers or headless setups

🚀 **Standalone EXE**
- No installation required
- Single .exe file (~12 MB)
- Dual-mode: GUI (default) or CLI (-nogui)

---

## 🔧 Installation

### Method 1: Windows Installer (Recommended)

**[Download from GitHub Releases](https://github.com/zGLados/cs2-better-autodirector/releases/latest)**

Run `CS2BetterAutoDirector-Setup.exe` for:
- ✅ One-click installation with CS2 auto-detection
- ✅ Automatic config copy to CS2 folder
- ✅ Start Menu shortcuts
- ✅ Choose: User-only (no admin) or System-wide (admin)

See [docs/BUILD.md](docs/BUILD.md) for silent installation, command-line options, and building the installer locally.

### Method 2: Portable EXE (Windows)

**[Download from GitHub Releases](https://github.com/zGLados/cs2-better-autodirector/releases/latest)**

Download `cs2-better-autodirector.exe` and run directly (no installation needed). Perfect for USB sticks or systems where you can't install software.

### Method 3: Linux Package

**[Download from GitHub Releases](https://github.com/zGLados/cs2-better-autodirector/releases/latest)**

Download `CS2BetterAutoDirector-Linux-x64.tar.gz` and extract:

```bash
tar -xzf CS2BetterAutoDirector-Linux-x64.tar.gz
cd cs2-better-autodirector-linux
./install.sh
```

Or run directly without installation:
```bash
./cs2-better-autodirector          # GUI mode
./cs2-better-autodirector -nogui   # CLI mode
```

**Requirements:** GTK3, WebKit2GTK (usually pre-installed on most distros)

### Method 4: Build from Source

**Windows:**
```cmd
cd gui
wails build -skipbindings
```

**Linux:**
```bash
cd gui
wails build -skipbindings
```

Requires: [Go 1.24+](https://go.dev/dl/), [Node.js 20+](https://nodejs.org/), [Wails CLI](https://wails.io)

See [docs/BUILD.md](docs/BUILD.md) for detailed build instructions and dependencies.

---

## 🎮 Usage

### 1. Install GSI Config

Copy the file `config/gamestate_integration_autodirector.cfg` to:
```
C:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive\game\csgo\cfg\
```

Or use `setup.ps1` from the scripts folder to automatically copy it.

### 2. Setup Spectator Keybinds ⚠️ IMPORTANT

Copy `config/spectator_bindings.cfg` to the same folder as above, then in CS2 console:
```
exec spectator_bindings
bind F9 spec_mode_toggle
```

**Why is this needed?**
- Auto Director uses keys 1-0 to switch between players
- Keys 1-0 are normally used for weapons, so we use a toggle system
- Press **F9** to switch between normal mode (weapons) and spectator mode (player slots)

**Usage:**
1. Join a match as spectator
2. Run in console: `exec spectator_bindings` (only needed once per CS2 session)
3. Bind toggle key: `bind F9 spec_mode_toggle` (you can use any key instead of F9)
4. Press **F9** to enable spectator mode → Keys 1-0 now select players
5. When done spectating, press **F9** again → Keys 1-0 back to weapons

**To verify bindings work:**
1. Press F9 to enable spectator mode (console shows: "SPECTATOR MODE ON")
2. Manually press keys 1-9, 0 on your keyboard
3. If the camera switches to different players → bindings work ✅
4. If nothing happens → re-run `exec spectator_bindings` ❌

### 3. Start the Program

**🎨 GUI Mode (Default - Recommended):**
```cmd
cs2-better-autodirector.exe
```
Opens a beautiful dashboard window with:
- Live status & statistics
- Real-time player table
- Top encounters rankings
- Event log stream
- Start/Stop controls

**💻 CLI Mode (Terminal/Headless):**
```cmd
cs2-better-autodirector.exe -nogui       # CLI mode
cs2-better-autodirector.exe -nogui -v    # CLI mode with verbose logging
cs2-better-autodirector.exe -predict     # Experimental: kill-prediction camera in live rounds
```
Runs in terminal without GUI - same functionality as before.

**Logging:**
- **GUI mode**: Logs shown in dashboard + written to `logs/autodirector_[timestamp].log`
- **CLI normal mode**: Essential info only, detailed logs in files
- **CLI verbose mode (-v)**: All logs in console + files

### 4. Start CS & Spectate

1. Launch CS2
2. Enter **Spectator mode** (GOTV, demo, or as spectator on a server)
3. The program takes over automatically!

**Important:** The CS window must be in the foreground!

---

## 📊 How It Works

### Game State Integration (GSI)
CS automatically sends game data to `http://localhost:8000`:
- Player positions (3D coordinates)
- Health, armor, equipment
- Team affiliation
- Kills, deaths
- Round status

### Intelligent Analysis

**1. Distance Check**: Are players close enough?
   - < 500 Units: Immediate danger
   - < 1500 Units: Likely encounter
   - < 3000 Units: Potential encounter

**2. Priority Calculation**:
   - 🔴 **Very close** (< 500): +100 points
   - 🟡 **Close** (< 1500): +50 points
   - 🟢 **Medium** (< 3000): +10 points
   - 💰 **Equipment value**: +0-50 points
   - 🎯 **Kills**: +3 points per kill
   - ❤️ **Low HP**: +15-30 points
   - 🛠️ **Defuser**: +20 points

**3. Phase-Aware Behavior**:
   - 🔄 **Freezetime/Warmup**: Max 5 seconds per player, alternates between CT/T teams
   - ⏸️ **Timeout**: Max 10 seconds per player for variety
   - 🎮 **Live rounds**: Smart encounter tracking with extended viewing (15-25s)
   - ⚡ **Clutch mode**: Faster switching when ≤4 players alive

**4. Auto-Switch**: Switches to the player with the highest action priority

---

## 🔍 Debug Output & Logging

The program has **two output destinations** with smart behavior:

### 📺 Console Output

**Normal Mode (Default)** - Clean & Focused
```cmd
cs2-better-autodirector.exe
# or
.\scripts\run.bat
```

**Shows only important events:**
- ✅ Starting/stopping messages
- ✅ Data reception confirmations  
- ✅ Player switches (`➡️  Switching to: ...`)
- ✅ Encounters detected (`⚔️  ENCOUNTER: ...`)
- ✅ Critical errors or warnings

**Example console output:**
```
📋 Normal Mode
  → Console: Shows IMPORTANT events only
  → File:    Shows ALL detailed logs
  → Log file: logs/autodirector_2026-02-15_14-30-45.log
=====================================
[INFO] Starting CS2 Better Auto Director...
[INFO] GSI Server started on port 8000
[INFO] Data received: 10 players
⚔️  ENCOUNTER: Player1 (CT) vs Player2 (T) | Distance: 450 units | Priority: 125.5
➡️  Switching to: Player1 (Slot 3)
```

---

**Verbose Mode (`-v` flag)** - Everything Visible
```cmd
cs2-better-autodirector.exe -v
# or
.\scripts\run.bat -v
```

**Shows ALL events in console:**
- ✅ All GSI data reception
- ✅ Round phase changes
- ✅ Player position updates
- ✅ Encounter detection details
- ✅ Priority calculations
- ✅ Rate limiting info
- ✅ Debug messages

**Example verbose output:**
```
📊 Verbose Mode Enabled
  → Console: Shows ALL logs
  → File:    Shows ALL logs
=====================================
[GSI] Round Phase: live
[MAIN] Analyzing game state (phase: live)...
[ANALYZER] Found 10 alive players
[ANALYZER] ✓ Player Player1 position: X=1234.5 Y=567.8 Z=90.1
[ANALYZER] Detected 2 potential encounters
[ANALYZER] 🎯 Clutch situation (3 players alive) - sticky time limit disabled
⚔️  ENCOUNTER: Player1 (CT) vs Player2 (T) | Distance: 450 units | Priority: 125.5
[ANALYZER] → Switching to Player1 (score: 125.5 vs 98.3)
[CONTROLLER] Updating player slots for 10 players:
[CONTROLLER]   Slot 1: Player1 (CT) - HP:100 Eq:$4750 K:3
➡️  Switching to: Player1 (Slot 3)
[CONTROLLER] Pressing key '3' (hold method)...
[CONTROLLER] ✓ Key sequence completed (3x repetition)
```

---

### 📄 Log File Output

**⚡ IMPORTANT: Log files ALWAYS contain ALL details, regardless of console mode!**

```
Location: logs/autodirector_[timestamp].log
Content:  Complete detailed logs (same as verbose mode)
```

**This means:**
- 🎯 **Run without `-v`** = Clean console, detailed log file ✅ **RECOMMENDED**
- 🔍 **Run with `-v`** = Detailed console + detailed log file (for active debugging)

**Use the log file to:**
- Diagnose why switches didn't happen
- See position data and distance calculations
- Understand priority decisions
- Debug encounter detection
- Review complete game state history

---

## ⚙️ Configuration

### Adjust Switching Intervals

In [player_analyzer.go](player_analyzer.go):
```go
// Phase-specific switching timers
case "warmup", "freezetime":
    maxTimeOnPlayer = 5.0              // 5 seconds max in buy phase
    switchInterval = 2 * time.Second   // 2 second rate limit for better pacing
case "timeout":
    maxTimeOnPlayer = 10.0             // 10 seconds max during timeout
    switchInterval = 2 * time.Second
default:  // Live rounds
    maxTimeOnPlayer = 15.0             // 15 seconds max (25s during fights)
    switchInterval = 2 * time.Second   // Normal rate limit
```

### Adjust Encounter Distances

In [player_analyzer.go](player_analyzer.go#L126-L136):
```go
if distance < 500 {
    priority += 100  // Immediate encounter
} else if distance < 1000 {
    priority += 70
} // ...
```

### Update Frequency

In [main.go](main.go#L52):
```go
updateInterval := 500 * time.Millisecond  // Game state analysis frequency
```

After making changes, simply recompile with `scripts\build.bat`.

---

## 🐛 Troubleshooting

### "No data received"
- ✅ Check if `config/gamestate_integration_autodirector.cfg` is in the CS cfg folder
- ✅ Restart CS after copying the config file
- ✅ Check if port 8000 is free

### **"Switches not working" or "Switches only sometimes work"** ⚠️ IMPORTANT
This is the **most common issue**. The switches are being triggered but not reaching CS2.

**Diagnostic Step (Debug Mode):**
If the program doesn't start or behaves unexpectedly, use the **Debug Mode**:
1. Open your Start Menu.
2. Search for **"CS2 Better Auto Director (Debug Mode)"**.
3. This will launch the app with verbose logging and a console window. If the app crashes, a window will pop up showing the exact error. Logs are located in the app folder or `%APPDATA%`.

**Required conditions:**
1. ✅ **CS2 window MUST be in FOREGROUND** (active/focused window)
   - Switches use keyboard simulation - only works on the active window
   - If you Alt+Tab away, switches won't work
   - Keep CS in focus while auto-director is running

2. ✅ **Run as Administrator** (recommended)
   - Right-click `cs2-better-autodirector.exe` → "Run as Administrator"
   - This improves keyboard input reliability

3. ✅ **Verify spectator keybinds work** (CRITICAL!)
   - Make sure you ran `exec spectator_bindings` in CS2 console
   - Make sure you pressed **F9** to enable spectator mode (console shows "SPECTATOR MODE ON")
   - In spectator mode, manually press keys 1, 2, 3, etc.
   - The camera should switch to different players
   - If manual keys don't work → **spectator mode not enabled or keybinds broken**
   - Solution: Re-run `exec spectator_bindings` and press F9
   - Remember: After each CS2 restart, you need to run `exec spectator_bindings` again

4. ✅ **Check verbose logs**

**Diagnostic steps:**
```cmd
# Run with verbose logging to see when switches are attempted
cs2-better-autodirector.exe -v
# Run with very verbose logging for raw data dumps
cs2-better-autodirector.exe -vv
```

Look for these messages:
- `[INFO] ➡️  Switching to: PlayerName (Slot X)` - Switch was triggered
- `[CONTROLLER] ✓ Key sequence completed` - Keyboard simulation finished

**If switches work sometimes but not always:**
- This means CS loses focus intermittently
- Keep CS window in foreground consistently
- Don't click on other windows while program is running
- Consider using a second monitor to view logs

### "Distance: 0 units" or "No encounters detected"
- ✅ You must be in **GOTV/Demo playback mode**
- ✅ Won't work in live spectator mode (position data not sent)
- ✅ Run with `-v` flag to see position data: `run.bat -v`
  - If positions are all 0, GSI might not be sending position data
  - Make sure you're not in free camera mode

### Build error
- ✅ Install Node.js if building GUI version
- ✅ Run `wails doctor` to check dependencies
- ✅ After Go/Node installation: Open a **new terminal**
- ✅ The build script will guide you to download requirements

### "robotgo error" or "GCC not found"
1. Install [TDM-GCC](https://jmeubank.github.io/tdm-gcc/download/)
2. Install with default settings
3. Open a new terminal and run build again

---

## ❓ FAQ

### What's the difference between GUI and CLI mode?

**🎨 GUI Mode (Default):**
- Opens a window with live dashboard
- Shows real-time player stats, encounters, logs
- Start/Stop controls in the interface
- Best for: Observing, monitoring, learning how system works
- **Run:** `cs2-better-autodirector.exe`

**💻 CLI Mode (`-nogui`):**
- Runs in terminal without window
- Same functionality, just no visual interface
- Best for: Servers, headless setups, low resource usage
- **Run:** `cs2-better-autodirector.exe -nogui`

**Both modes:**
- ✅ Same switching logic and AI
- ✅ Same configuration files
- ✅ Same port (3000)
- ✅ Same features (sniper detection, damage tracking, etc.)

### Can I use the old CLI version?

Yes! Just run with `-nogui` flag:
```cmd
cs2-better-autodirector.exe -nogui
cs2-better-autodirector.exe -nogui -v    # with verbose logging
```

This gives you the classic terminal-only experience.

### Does the GUI affect performance?

No. The GUI updates independently and doesn't affect the switching logic or speed. The AutoDirector runs in a separate background thread.

### How do I start the GUI automatically with CS2?

Create a shortcut to `cs2-better-autodirector.exe` and add it to your Windows startup folder, or use Task Scheduler to launch it automatically.

### Can I run multiple instances?

No, only one instance can use port 3000 at a time. If you need multiple instances, you would need to modify the port in the code.

### Do I need to rebuild the old CLI version?

No! The new `cs2-better-autodirector.exe` includes both GUI and CLI. Just use the `-nogui` flag for CLI mode.

---

## 🎹 Key Bindings

The program uses the standard CS spectator keys:
- **1-9, 0**: Switches to player 1-10

Make sure these keys are not bound differently in CS!

---

## 🔧 Technical Details

- **Language**: Go 1.24+
- **Dependencies**:
  - `github.com/go-vgo/robotgo` - Keyboard simulation
  - Standard library for HTTP/JSON
- **Size**: ~8-15 MB (compiled with `-ldflags="-s -w"`)
- **Performance**: < 1% CPU usage

---

## � Documentation

For detailed documentation, feature guides, and troubleshooting:

👉 **[Documentation Hub (docs/README.md)](docs/README.md)**

### Quick Links

- **[Build Instructions](docs/BUILD.md)** - Compile from source
- **[Camera Priority System](docs/CAMERA_PRIORITY.md)** - Understanding the algorithm

---

## �📄 License

Free to use for personal and commercial purposes.

---

## 🤝 Contributing

Forks and pull requests are welcome!

---

<div align="center">

**Enjoy intelligent spectating! 🎮**

Made with ❤️ for the CS Community

</div>
