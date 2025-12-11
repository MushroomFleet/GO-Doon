# GO-Doon - Desert World Exploration

A 3D desert exploration game built in Go using raylib-go, inspired by Dune/Arrakis. Navigate an infinite procedural desert world as a silver airship, collecting packages and making deliveries across vast distances. This project demonstrates how to build a complete 3D game from scratch using Go and AI assistance from Claude Code with Sonnet 4.5.

![Flight Simulator Demo](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue)
![Version](https://img.shields.io/badge/version-2.5.0-green)

## Features

- **Infinite Procedural World**: Desert landscape with chunk-based terrain generation
- **Airship Physics**: Slow turn rates, vertical ascent/descent, momentum-based movement
- **Navigation System**: Automatic waypoint generation with compass HUD
- **Package Collection**: Collect red packages spawned above buildings and rock formations
- **Delivery Missions**: Fly 6000+ units to deliver 10 packages at black sphere locations
- **Scoring System**: 10 points per collection, 200 points per delivery
- **Minimap Radar**: Top-down view with fog of war showing explored areas
- **Alien World**: Dual suns in a cloudless cyan sky for permanent daylight
- **Desert Theme**: Warm sand, red-brown rock formations, weathered buildings
- **Visual Effects**: Ambient lighting, planar shadows, bloom-like glow on collectibles
- **Anti-aliasing**: MSAA 4x for smooth edges
- **Real-time HUD**: Altitude, speed, heading, vertical momentum, score, package count

## Screenshots

The game features:
- Infinite procedural desert landscape with warm sand
- Clustered red-brown rock formations with weathered tan buildings
- Silver sphere airship (player)
- Bright red collectible packages with glow effects
- Black delivery sphere locations
- Dual suns creating alien atmosphere
- Minimap radar with fog of war
- Navigation compass pointing to objectives

## Prerequisites

Before you begin, you'll need to install the following tools on your Windows system:

### 1. Go Programming Language

**Install Go 1.20 or higher:**

1. Visit the official Go download page: https://go.dev/dl/
2. Download the Windows installer (`.msi` file) - recommended version 1.25.5 or later
3. Run the installer and follow the installation wizard
4. Choose the default installation path: `C:\Program Files\Go`
5. The installer will automatically add Go to your system PATH

**Verify Installation:**
```powershell
go version
```

You should see output like: `go version go1.25.5 windows/amd64`

> **Note:** If the `go` command is not recognized, you may need to restart your terminal or PowerShell window after installation.

### 2. C Compiler (MinGW or TDM-GCC)

Raylib-go requires a C compiler for building. Choose one of these options:

#### Option A: TDM-GCC (Recommended - Easier Installation)

1. Visit: https://jmeubank.github.io/tdm-gcc/download/
2. Download the latest TDM-GCC installer (e.g., `tdm64-gcc-10.3.0-2.exe`)
3. Run the installer
4. Choose "Create" for a new installation
5. Select "MinGW-w64/TDM64 (32-bit and 64-bit)"
6. **Important:** Check the box "Add to PATH" during installation
7. Complete the installation

#### Option B: MinGW-w64

1. Visit: https://www.mingw-w64.org/downloads/
2. Download the installer
3. During installation, select:
   - Architecture: `x86_64`
   - Threads: `posix`
   - Exception: `seh`
4. Add MinGW to your system PATH manually:
   - Right-click "This PC" → Properties → Advanced system settings
   - Click "Environment Variables"
   - Under "System variables", find "Path" and click Edit
   - Add: `C:\mingw-w64\x86_64-***\mingw64\bin` (adjust path to your installation)

**Verify Installation:**
```powershell
gcc --version
```

You should see the GCC version information.

> **Note:** After installing the C compiler, restart your terminal or IDE to ensure PATH updates take effect.

### 3. Raylib DLL

The raylib-go library requires the `raylib.dll` file to run on Windows.

**Download raylib.dll:**

1. Visit the official raylib releases: https://github.com/raysan5/raylib/releases
2. Find the latest release (5.5 or higher)
3. Download the Windows build: `raylib-*-Win64-msvc16.zip` or similar
4. Extract the ZIP file
5. Locate `raylib.dll` inside the extracted folder (usually in `lib/` directory)
6. Copy `raylib.dll` to your project directory (same folder as your executable)

> **Important:** The `raylib.dll` must be in the same directory as `flight-sim.exe` for the program to run.

### 4. Claude Code (Optional - For AI-Assisted Development)

This project was built using Claude Code with the Sonnet 4.5 model.

**Install Claude Code:**
1. Visit: https://claude.ai/claude-code
2. Download and install Claude Code for your platform
3. Follow the setup instructions

## Building from Source

### Quick Start

1. **Clone the repository:**
   ```powershell
   git clone https://github.com/MushroomFleet/GO-Doon.git
   cd GO-Doon
   ```

2. **Install dependencies:**
   ```powershell
   go get github.com/gen2brain/raylib-go/raylib
   ```

3. **Build the project:**
   ```powershell
   go build -o flight-sim.exe
   ```

4. **Download and place raylib.dll** in the same directory as `flight-sim.exe` (see Prerequisites section above)

5. **Run the game:**
   ```powershell
   .\flight-sim.exe
   ```

### Build with Claude Code

If you're using Claude Code with Sonnet 4.5:

1. Open Claude Code and navigate to the project directory
2. Claude can help with setup: "Build the GO-Doon project"
3. Download and place `raylib.dll` in the project directory
4. Run: `.\flight-sim.exe`

## Project Structure

```
GO-Doon/
├── main.go                      # Game loop, camera, HUD rendering
├── airship.go                   # Airship physics and movement
├── input.go                     # Keyboard controls
├── terrain.go                   # Chunk-based world generation
├── collectibles.go              # Package collection and delivery system
├── rendering.go                 # 3D rendering and visual effects
├── config.go                    # Color palette and constants
├── go.mod                       # Go module dependencies
├── go.sum                       # Dependency checksums
├── flight-sim.exe              # Compiled executable
├── raylib.dll                  # Required raylib library
└── README.md                   # This file
```

## Controls

| Key | Action |
|-----|--------|
| **W** | Increase thrust (speed up) |
| **S** | Decrease thrust (slow down) |
| **A** | Turn left (yaw left) |
| **D** | Turn right (yaw right) |
| **Q** | Ascend (gain altitude) |
| **E** | Descend (lose altitude) |
| **R** | Reset to starting position |
| **ESC** | Exit game |

## How to Play

### Objective
Explore the infinite desert world, collect packages, and complete delivery missions to build your score.

### Gameplay Loop

1. **Collection Phase**
   - Navigate to red glowing packages using the yellow compass HUD
   - Packages spawn above buildings and rock formations
   - Fly close to packages (within 10 units) to collect them
   - Each collection awards 10 points and increases package count

2. **Delivery Phase** (triggered at 10 packages)
   - A black sphere appears ~6000 units away in a random direction
   - Navigate using the compass (shows "DELIVERY" label)
   - Land near the sphere (must be below 15m altitude and within 20 units)
   - Successful delivery awards 200 points and resets package count
   - New collection phase begins

3. **Navigation**
   - **Compass HUD**: Yellow arrow at top center shows direction to objective
   - **Minimap**: Top-right radar shows explored terrain with fog of war
   - **Silver dot**: Your position with white heading indicator
   - **Yellow circle**: Current delivery target
   - **Red circle**: Current collectible target

4. **World Exploration**
   - World generates in 100x100 unit chunks
   - Rock formations appear in tight clusters (10% of chunks)
   - Buildings spawn on top of rock formations (2-4 per rock)
   - Sand dunes provide subtle terrain variation

### Flight Tips

- **Speed Control**: Airship can reach 0 velocity (full stop) or max 30 units/sec
- **Turning**: Slow turn rate (0.45 rad/sec) requires planning ahead
- **Altitude**: Use Q/E for controlled ascent/descent at 8 units/sec
- **Momentum**: Airship has inertia - changes take time to take effect
- **Visibility**: Silver sphere player model helps gauge position relative to terrain
- **Minimap**: Use radar to find previously visited rock clusters

## Troubleshooting

### Issue: `go: command not found`

**Cause:** Go is not installed or not in your system PATH.

**Solution:**
1. Verify Go is installed: Check `C:\Program Files\Go\bin\go.exe` exists
2. Restart your terminal/PowerShell
3. If still not working, manually run: `"C:\Program Files\Go\bin\go.exe" version`
4. Add Go to PATH permanently:
   - Open System Properties → Environment Variables
   - Add `C:\Program Files\Go\bin` to your PATH variable

### Issue: `gcc not found` or compilation errors

**Cause:** C compiler is not installed or not in PATH.

**Solution:**
1. Install TDM-GCC or MinGW-w64 (see Prerequisites)
2. Ensure you checked "Add to PATH" during installation
3. Restart your terminal
4. Verify: `gcc --version`

### Issue: `cannot load library raylib.dll`

**Cause:** The `raylib.dll` file is missing or not in the correct location.

**Solution:**
1. Download `raylib.dll` from https://github.com/raysan5/raylib/releases
2. Place it in the same directory as `flight-sim.exe`
3. Verify both files are in the same folder:
   ```powershell
   dir flight-sim.exe
   dir raylib.dll
   ```

### Issue: `undefined: rl.Sin` or `undefined: rl.Cos`

**Cause:** Using incorrect raylib functions for trigonometry.

**Solution:** This has been fixed in the current version. We use Go's `math.Sin()` and `math.Cos()` functions instead. If you see this error, ensure you're using the latest source from this repository.

### Issue: Performance problems or low FPS

**Solution:**
1. Close other GPU-intensive applications
2. Update graphics drivers
3. Reduce render distance in `terrain.go`:
   - Change `RenderDistance = 3` to `RenderDistance = 2`
4. Lower target FPS in `main.go`:
   - Change `TargetFPS = 60` to `TargetFPS = 30`

### Issue: Packages not collecting

**Cause:** Not flying close enough to package.

**Solution:**
1. Collection radius is 10 units - fly directly through the package
2. Use the silver sphere (player model) to gauge your position
3. Packages glow with red bloom effect when nearby

### Issue: Delivery not completing

**Cause:** Not meeting landing conditions.

**Solution:**
1. Must be within 20 units of black sphere
2. Must descend below 15m altitude (use E key)
3. Compass shows distance - get to ~0m and descend

## Technical Details

### World Generation

- **Chunk System**: 100x100 unit chunks generate on-demand around player
- **Render Distance**: 3 chunks in each direction (7x7 chunk grid)
- **Seed-based**: Chunks use `int64(chunkX*1000 + chunkZ)` for consistent generation
- **Rock Clusters**: 10% chance per chunk, 3-7 rocks per cluster, 60 unit spacing
- **Buildings**: 2-4 buildings per rock, clustered at same height on rock surface
- **Spawn Points**: Valid collectible locations stored in each chunk

### Airship Physics

The airship uses simplified physics:
- **Turn Rate**: 0.45 radians/sec (50% faster than v2.0.0)
- **Max Speed**: 30 units/sec
- **Ascent/Descent**: 8 units/sec
- **Vertical Momentum**: Gradual acceleration/deceleration
- **Drag**: No air resistance for simplified controls
- **Ground Collision**: Prevents descending below Y=5.0

### Navigation System

Mission state machine:
- **MissionCollect**: Search for packages (normal mode)
- **MissionDeliver**: Transport 10 packages to delivery location

Collectible spawning:
- Searches all loaded chunks for spawn points (no distance restriction)
- Selects random spawn point above buildings/rocks
- Fallback to random position if no spawn points found

Delivery generation:
- Spawns 5500-6500 units away from player
- Random angle for varied exploration
- Black sphere at ground level (Y=0.0, size 15.0)

### Visual Effects

**Ambient Lighting:**
- Buildings: 0.9x color multiplier (slight darkening)
- Rocks: 0.85x color multiplier (darker for contrast)
- Sand: 1.0x color multiplier (full brightness)

**Shadows:**
- Planar shadow under rocks and buildings
- 1.2x size multiplier for soft edge
- 30% opacity black (rl.Fade)

**Bloom Effect:**
- 3-layer glow on collectibles
- Scale increases with each layer (1.2x, 1.4x, 1.6x)
- Opacity decreases per layer (0.15, 0.075, 0.05)

**Anti-aliasing:**
- MSAA 4x enabled with rl.FlagMsaa4xHint

### Camera System

Third-person follow camera:
- **Offset Distance**: 25 units behind airship
- **Offset Height**: 10 units above airship
- **Look Target**: Center of airship
- **Up Vector**: Y-axis (0, 1, 0) for horizon stability
- **FOV**: 75 degrees

## Built With Claude Code

This project was developed using:
- **Claude Code**: AI-powered coding assistant
- **Sonnet 4.5**: Claude's most capable model (claude-sonnet-4-5-20250929)
- **Go 1.25.5**: Modern, fast, compiled programming language
- **raylib-go v0.55.1**: Go bindings for the raylib game library
- **raylib 5.5**: Simple and easy-to-use game programming library

### Development Process with Claude Code

1. **v1.0.0 Planning**: Initial flight simulator concept with basic physics
2. **v2.0.0 Redesign**: Complete transformation to desert world exploration
3. **v2.1.0 Fixes**: Collection mechanics and scale improvements
4. **v2.2.0 Features**: Delivery missions, scoring, player model
5. **v2.4.0 Enhancements**: Minimap, spawn system, visual effects
6. **v2.5.0 Polish**: Building clustering fixes, unlimited range spawning

**Key Benefits of Using Claude Code:**
- Rapid iteration from concept to working code
- Automatic dependency management
- Consistent code structure across multiple files
- Built-in troubleshooting and error resolution
- Complete documentation generation

## Version History

### v2.5.0 (Current Release)
- Fixed building clustering on rock surfaces (all at same height)
- Removed distance restrictions on collectible spawning
- Improved spawn point selection to search all loaded chunks
- Enhanced rock formation spacing (300% increase to 60 units)
- Increased delivery distance to 5500-6500 units
- All buildings now properly touch rock surfaces

### v2.4.0
- Added minimap radar with fog of war
- Implemented spawn point system for precise collectible placement
- Reduced collectible size by 50% (now 2.5 units)
- Changed player model to silver sphere (increased 50% larger, 6.0 units)
- Increased turn speed by 50% (0.45 rad/sec)
- Added ambient lighting with color multipliers
- Implemented planar shadows under rocks and buildings
- Added 3-layer bloom effect on collectibles
- Enabled MSAA 4x anti-aliasing

### v2.2.0
- Added visible silver airship model for better positioning
- Implemented building clustering on rock formations
- Added delivery mission system (triggered at 10 packages)
- Created scoring system (10 pts collection, 200 pts delivery)
- Made rock formations appear in tight clusters with sparse distribution
- Black sphere delivery locations spawn ~3000 units away

### v2.1.0
- Fixed package collection mechanics (increased radius to 10.0)
- Scaled down rocks 2x and buildings 4x for better proportions
- Allowed airship to stop completely (zero thrust minimum)
- Increased collectible size to 5.0 for better visibility
- Raised spawn altitude to 30-70m above ground

### v2.0.0 - Major Redesign
- Complete transformation from flight sim to desert exploration
- Implemented infinite procedural chunk-based world generation
- Replaced plane physics with airship physics (slow turns, vertical movement)
- Added collectible package system with automatic waypoints
- Created desert visual theme (sand, rocks, buildings)
- Implemented dual sun system for alien world atmosphere
- Added navigation compass HUD
- Changed color palette to warm desert tones

### v1.0.0 (Initial Release - Deprecated)
- Basic flight physics with pitch controls
- WASD movement with Q/E pitch
- First-person camera
- Colorful cube world
- Ground collision detection

## Future Enhancements

Potential features for future versions:

### Gameplay
- **Wind System**: Dynamic wind affecting airship movement
- **Fuel Management**: Limited thrust requiring refueling stations
- **Day/Night Cycle**: Rotating suns creating dramatic lighting changes
- **Sandstorms**: Weather hazards reducing visibility
- **Multiplayer**: Cooperative package delivery or racing modes
- **Cargo Capacity**: Weight affecting speed and maneuverability

### World
- **Biomes**: Different desert types (rocky, sandy, canyon)
- **Landmarks**: Unique procedural structures for navigation
- **Caves**: Underground exploration areas
- **Oases**: Rare green zones with water
- **Ancient Ruins**: Story elements and collectibles

### Visuals
- **Particle Effects**: Sand kicked up by airship
- **Better Shadows**: Directional shadows from dual suns
- **Heat Haze**: Distance distortion effect
- **Improved Models**: Textured 3D models for airship and buildings
- **Skybox Texture**: Gradient sky with cloud textures

### Technical
- **Save System**: Persistent world and score data
- **Settings Menu**: Configurable graphics and controls
- **Gamepad Support**: Controller input
- **Audio**: Engine sounds, wind, ambient desert atmosphere
- **Level of Detail**: Distance-based model complexity

## Contributing

Contributions are welcome! To contribute:

1. Fork the repository at https://github.com/MushroomFleet/GO-Doon
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Test thoroughly (build and run on Windows)
5. Submit a pull request with clear description

### Code Style
- Follow existing Go conventions
- Keep physics constants in config.go
- Document major changes in commit messages
- Test with multiple world seeds for procedural generation

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- **raylib** by Ramon Santamaria for the excellent game library
- **raylib-go** by gen2brain for Go bindings
- **Anthropic** for Claude Code and Sonnet 4.5
- **Go Team** for the Go programming language
- **Frank Herbert** for the Dune inspiration

## Download

### Pre-built Binary

Download the latest release from the [Releases](https://github.com/MushroomFleet/GO-Doon/releases) section:
- `flight-sim.exe` - Windows executable
- Don't forget to download `raylib.dll` separately (see Prerequisites)

### Source Code

Clone or download the full source code:
```bash
git clone https://github.com/MushroomFleet/GO-Doon.git
cd GO-Doon
```

## Support

If you encounter issues:
1. Check the [Troubleshooting](#troubleshooting) section
2. Review the technical details for implementation info
3. Open an issue on GitHub at https://github.com/MushroomFleet/GO-Doon/issues
   - Include your Go version: `go version`
   - Include your GCC version: `gcc --version`
   - Provide error messages or screenshots
   - Describe steps to reproduce the problem

## 📚 Citation

### Academic Citation

If you use this codebase in your research or project, please cite:

```bibtex
@software{go_doon,
  title = {GO-Doon: Desert World Exploration in Go},
  author = {Drift Johnson},
  year = {2025},
  url = {https://github.com/MushroomFleet/GO-Doon},
  version = {2.5.0}
}
```

### Donate:

[![Ko-Fi](https://cdn.ko-fi.com/cdn/kofi3.png?v=3)](https://ko-fi.com/driftjohnson)

---

**The spice must flow! Explore the infinite desert.**

Built with Go, raylib, and AI assistance from Claude Code (Sonnet 4.5)
