# Go Flight Simulator v2.0.0 - Desert World Edition

## Overview

Transform the flight simulator into an infinite procedural desert exploration game inspired by Dune/Arrakis, featuring airship physics, collectibles, and a vast alien landscape.

---

## Key Features v2.0.0

### 1. Infinite Procedural Desert World
- Chunk-based terrain generation
- Seamless infinite landscape
- Yellowish sand dunes and red rock formations
- Sparse buildings as landmarks
- Performance-optimized chunk loading/unloading

### 2. Airship Physics
- Slow, deliberate turn rates (like a massive airship)
- Vertical ascent/descent controls (no pitch angles)
- Momentum and inertia
- Smooth banking during turns
- Height-based speed limitations

### 3. Collectible Navigation System
- Red square pickups scattered across the desert
- Automatic waypoint generation after collection
- Compass/arrow pointing to next destination
- Distance indicator
- Collection counter and journey statistics

### 4. Desert Visual Theme
- **Sand Color**: Warm yellowish-tan (#D4A574)
- **Rock Color**: Dark reddish-brown (#8B4513, #A0522D)
- **Sky Color**: Hard cyan blue (#00B4D8)
- **Buildings**: Weathered structures on rock formations
- Texture placeholders for future artwork

### 5. Dual Sun System
- Two suns in the sky (larger and smaller)
- Permanent daylight setting
- Alien world atmosphere
- Simple sphere rendering for suns

---

## Technical Architecture Changes

### New Files Structure
```
GO-Flight/
├── main.go           # Updated game loop
├── airship.go        # New airship physics (replaces plane.go)
├── world.go          # Chunk-based procedural generation
├── input.go          # Updated controls
├── collectibles.go   # Pickup system and navigation
├── terrain.go        # Terrain generation algorithms
├── rendering.go      # Visual rendering and skybox
└── config.go         # Color and configuration constants
```

---

## Implementation Plan

### Phase 1: Airship Physics System

**File: `airship.go`**

```go
package main

import "math"

type Airship struct {
    // Position
    X, Y, Z float64

    // Orientation
    Yaw   float64  // Horizontal rotation
    Roll  float64  // Banking angle during turns

    // Movement
    Velocity   float64
    VerticalVelocity float64

    // Airship characteristics
    MaxSpeed        float64
    TurnRate        float64  // Slow turn rate
    RollRate        float64  // Banking speed
    AscentRate      float64  // Vertical climb speed
    DescentRate     float64  // Vertical descend speed

    // Altitude constraints
    MinAltitude float64
    MaxAltitude float64

    // Momentum
    ForwardMomentum  float64
    VerticalMomentum float64
}

func NewAirship() *Airship {
    return &Airship{
        X:              0.0,
        Y:              50.0,  // Start at medium altitude
        Z:              0.0,
        Yaw:            0.0,
        Roll:           0.0,
        Velocity:       15.0,
        MaxSpeed:       30.0,
        TurnRate:       0.3,   // Very slow turns
        RollRate:       1.0,
        AscentRate:     8.0,
        DescentRate:    8.0,
        MinAltitude:    5.0,
        MaxAltitude:    200.0,
        ForwardMomentum: 15.0,
    }
}

func (a *Airship) Update(deltaTime float64) {
    // Apply forward momentum
    forwardX := math.Sin(a.Yaw) * a.ForwardMomentum
    forwardZ := math.Cos(a.Yaw) * a.ForwardMomentum

    a.X += forwardX * deltaTime
    a.Z += forwardZ * deltaTime

    // Apply vertical momentum
    a.Y += a.VerticalMomentum * deltaTime

    // Clamp altitude
    if a.Y < a.MinAltitude {
        a.Y = a.MinAltitude
        a.VerticalMomentum = 0
    }
    if a.Y > a.MaxAltitude {
        a.Y = a.MaxAltitude
        a.VerticalMomentum = 0
    }

    // Decay roll when not turning
    a.Roll *= 0.95

    // Smooth momentum changes
    a.ForwardMomentum += (a.Velocity - a.ForwardMomentum) * 0.05
}

func (a *Airship) Turn(direction float64, deltaTime float64) {
    // direction: -1 for left, +1 for right
    a.Yaw += direction * a.TurnRate * deltaTime

    // Bank the airship during turn
    targetRoll := direction * 0.3  // Max 0.3 radians bank
    a.Roll += (targetRoll - a.Roll) * a.RollRate * deltaTime
}

func (a *Airship) ChangeAltitude(direction float64, deltaTime float64) {
    // direction: +1 for ascent, -1 for descent
    if direction > 0 {
        a.VerticalMomentum += a.AscentRate * deltaTime
    } else if direction < 0 {
        a.VerticalMomentum -= a.DescentRate * deltaTime
    } else {
        // Natural descent when no input
        a.VerticalMomentum *= 0.98
    }

    // Clamp vertical speed
    if a.VerticalMomentum > a.AscentRate {
        a.VerticalMomentum = a.AscentRate
    }
    if a.VerticalMomentum < -a.DescentRate {
        a.VerticalMomentum = -a.DescentRate
    }
}

func (a *Airship) ChangeSpeed(delta float64, deltaTime float64) {
    a.Velocity += delta * 10.0 * deltaTime

    if a.Velocity > a.MaxSpeed {
        a.Velocity = a.MaxSpeed
    }
    if a.Velocity < 5.0 {
        a.Velocity = 5.0
    }
}
```

### Phase 2: Infinite Terrain System

**File: `terrain.go`**

```go
package main

import (
    "math"
    "math/rand"
)

type TerrainType int

const (
    TerrainSand TerrainType = iota
    TerrainRock
)

type TerrainChunk struct {
    ChunkX, ChunkZ int
    Objects        []TerrainObject
    Generated      bool
}

type TerrainObject struct {
    X, Y, Z    float64
    SizeX, SizeY, SizeZ float64
    Type       TerrainType
    IsBuilding bool
}

const (
    ChunkSize = 100.0
    RenderDistance = 3  // Chunks in each direction
)

func generateChunk(chunkX, chunkZ int) *TerrainChunk {
    chunk := &TerrainChunk{
        ChunkX:    chunkX,
        ChunkZ:    chunkZ,
        Objects:   make([]TerrainObject, 0),
        Generated: true,
    }

    // Seed based on chunk coordinates for consistency
    seed := int64(chunkX*1000 + chunkZ)
    rng := rand.New(rand.NewSource(seed))

    baseX := float64(chunkX) * ChunkSize
    baseZ := float64(chunkZ) * ChunkSize

    // Generate rock formations (20% chance per chunk)
    if rng.Float64() < 0.2 {
        numRocks := rng.Intn(3) + 1
        for i := 0; i < numRocks; i++ {
            rock := TerrainObject{
                X:     baseX + rng.Float64()*ChunkSize,
                Y:     rng.Float64()*8.0 + 3.0,
                Z:     baseZ + rng.Float64()*ChunkSize,
                SizeX: rng.Float64()*15.0 + 10.0,
                SizeY: rng.Float64()*20.0 + 10.0,
                SizeZ: rng.Float64()*15.0 + 10.0,
                Type:  TerrainRock,
            }
            chunk.Objects = append(chunk.Objects, rock)

            // Chance to add building on rock (10%)
            if rng.Float64() < 0.1 {
                building := TerrainObject{
                    X:          rock.X + (rng.Float64()-0.5)*5.0,
                    Y:          rock.Y + rock.SizeY/2 + 5.0,
                    Z:          rock.Z + (rng.Float64()-0.5)*5.0,
                    SizeX:      rng.Float64()*6.0 + 4.0,
                    SizeY:      rng.Float64()*8.0 + 6.0,
                    SizeZ:      rng.Float64()*6.0 + 4.0,
                    Type:       TerrainRock,
                    IsBuilding: true,
                }
                chunk.Objects = append(chunk.Objects, building)
            }
        }
    }

    // Generate sand dunes (small height variations)
    numDunes := rng.Intn(5) + 2
    for i := 0; i < numDunes; i++ {
        dune := TerrainObject{
            X:     baseX + rng.Float64()*ChunkSize,
            Y:     0.5,
            Z:     baseZ + rng.Float64()*ChunkSize,
            SizeX: rng.Float64()*20.0 + 15.0,
            SizeY: rng.Float64()*2.0 + 1.0,
            SizeZ: rng.Float64()*20.0 + 15.0,
            Type:  TerrainSand,
        }
        chunk.Objects = append(chunk.Objects, dune)
    }

    return chunk
}

func getChunkKey(chunkX, chunkZ int) int64 {
    return int64(chunkX)*100000 + int64(chunkZ)
}

func worldToChunk(worldX, worldZ float64) (int, int) {
    chunkX := int(math.Floor(worldX / ChunkSize))
    chunkZ := int(math.Floor(worldZ / ChunkSize))
    return chunkX, chunkZ
}
```

### Phase 3: Collectibles and Navigation

**File: `collectibles.go`**

```go
package main

import (
    "math"
    "math/rand"
)

type Collectible struct {
    X, Y, Z    float64
    Size       float64
    Active     bool
    ChunkX     int
    ChunkZ     int
}

type NavigationSystem struct {
    CurrentTarget *Collectible
    Collectibles  map[int64]*Collectible
    CollectedCount int
    TotalDistance  float64
}

func NewNavigationSystem() *NavigationSystem {
    nav := &NavigationSystem{
        Collectibles:   make(map[int64]*Collectible),
        CollectedCount: 0,
        TotalDistance:  0,
    }

    // Generate first collectible
    nav.generateNewCollectible(0, 0)

    return nav
}

func (n *NavigationSystem) generateNewCollectible(fromChunkX, fromChunkZ int) {
    // Generate collectible 3-6 chunks away
    distance := rand.Intn(4) + 3
    angle := rand.Float64() * 2 * math.Pi

    targetChunkX := fromChunkX + int(float64(distance)*math.Cos(angle))
    targetChunkZ := fromChunkZ + int(float64(distance)*math.Sin(angle))

    // Random position within target chunk
    baseX := float64(targetChunkX) * ChunkSize
    baseZ := float64(targetChunkZ) * ChunkSize

    collectible := &Collectible{
        X:      baseX + rand.Float64()*ChunkSize,
        Y:      15.0 + rand.Float64()*30.0,  // Floating in air
        Z:      baseZ + rand.Float64()*ChunkSize,
        Size:   3.0,
        Active: true,
        ChunkX: targetChunkX,
        ChunkZ: targetChunkZ,
    }

    key := getChunkKey(targetChunkX, targetChunkZ)
    n.Collectibles[key] = collectible
    n.CurrentTarget = collectible
}

func (n *NavigationSystem) checkCollection(airship *Airship) bool {
    if n.CurrentTarget == nil || !n.CurrentTarget.Active {
        return false
    }

    dx := airship.X - n.CurrentTarget.X
    dy := airship.Y - n.CurrentTarget.Y
    dz := airship.Z - n.CurrentTarget.Z
    distance := math.Sqrt(dx*dx + dy*dy + dz*dz)

    if distance < 5.0 {
        // Collected!
        n.CurrentTarget.Active = false
        n.CollectedCount++
        n.TotalDistance += distance

        // Generate next collectible
        chunkX, chunkZ := worldToChunk(airship.X, airship.Z)
        n.generateNewCollectible(chunkX, chunkZ)

        return true
    }

    return false
}

func (n *NavigationSystem) getDirectionToTarget(airship *Airship) (angle float64, distance float64) {
    if n.CurrentTarget == nil {
        return 0, 0
    }

    dx := n.CurrentTarget.X - airship.X
    dz := n.CurrentTarget.Z - airship.Z

    distance = math.Sqrt(dx*dx + dz*dz)
    angle = math.Atan2(dx, dz)

    return angle, distance
}
```

### Phase 4: Visual Configuration

**File: `config.go`**

```go
package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Desert Color Palette
var (
    ColorSand      = rl.Color{R: 212, G: 165, B: 116, A: 255} // Warm sand
    ColorRock      = rl.Color{R: 139, G: 69, B: 19, A: 255}   // Dark red-brown rock
    ColorRockLight = rl.Color{R: 160, G: 82, B: 45, A: 255}   // Lighter rock
    ColorSky       = rl.Color{R: 0, G: 180, B: 216, A: 255}   // Hard cyan blue
    ColorBuilding  = rl.Color{R: 120, G: 100, B: 80, A: 255}  // Weathered tan
    ColorPickup    = rl.Color{R: 220, G: 20, B: 20, A: 255}   // Bright red
    ColorCompass   = rl.Color{R: 255, G: 255, B: 0, A: 255}   // Yellow arrow

    // Sun colors
    ColorSun1 = rl.Color{R: 255, G: 240, B: 200, A: 255} // Warm white
    ColorSun2 = rl.Color{R: 255, G: 200, B: 150, A: 255} // Orange tint
)

const (
    Sun1Size = 8.0
    Sun2Size = 5.0
    Sun1Distance = 500.0
    Sun2Distance = 600.0
)
```

### Phase 5: Updated Input Controls

**File: `input.go` (updated)**

```go
package main

import rl "github.com/gen2brain/raylib-go/raylib"

func HandleAirshipInput(airship *Airship, deltaTime float64) {
    // Horizontal turning (A/D)
    if rl.IsKeyDown(rl.KeyA) {
        airship.Turn(-1.0, deltaTime)
    } else if rl.IsKeyDown(rl.KeyD) {
        airship.Turn(1.0, deltaTime)
    }

    // Altitude control (Q/E)
    if rl.IsKeyDown(rl.KeyQ) {
        airship.ChangeAltitude(1.0, deltaTime)  // Ascend
    } else if rl.IsKeyDown(rl.KeyE) {
        airship.ChangeAltitude(-1.0, deltaTime) // Descend
    } else {
        airship.ChangeAltitude(0.0, deltaTime)  // Stabilize
    }

    // Speed control (W/S)
    if rl.IsKeyDown(rl.KeyW) {
        airship.ChangeSpeed(1.0, deltaTime)
    }
    if rl.IsKeyDown(rl.KeyS) {
        airship.ChangeSpeed(-1.0, deltaTime)
    }

    // Reset (R key)
    if rl.IsKeyPressed(rl.KeyR) {
        airship.X = 0.0
        airship.Y = 50.0
        airship.Z = 0.0
        airship.Yaw = 0.0
        airship.Roll = 0.0
        airship.Velocity = 15.0
    }
}
```

### Phase 6: Rendering System

**File: `rendering.go`**

```go
package main

import (
    "math"
    rl "github.com/gen2brain/raylib-go/raylib"
)

func drawSkybox(airship *Airship) {
    // Draw cyan sky background (already set with ClearBackground)

    // Calculate sun positions relative to airship
    // Sun 1 (larger, primary)
    sun1X := airship.X + Sun1Distance * math.Cos(0.5)
    sun1Y := 150.0
    sun1Z := airship.Z + Sun1Distance * math.Sin(0.5)

    rl.DrawSphere(
        rl.Vector3{X: float32(sun1X), Y: float32(sun1Y), Z: float32(sun1Z)},
        float32(Sun1Size),
        ColorSun1,
    )

    // Sun 2 (smaller, secondary)
    sun2X := airship.X + Sun2Distance * math.Cos(2.0)
    sun2Y := 120.0
    sun2Z := airship.Z + Sun2Distance * math.Sin(2.0)

    rl.DrawSphere(
        rl.Vector3{X: float32(sun2X), Y: float32(sun2Y), Z: float32(sun2Z)},
        float32(Sun2Size),
        ColorSun2,
    )
}

func drawTerrain(chunk *TerrainChunk) {
    for _, obj := range chunk.Objects {
        var color rl.Color

        if obj.IsBuilding {
            color = ColorBuilding
        } else if obj.Type == TerrainRock {
            color = ColorRock
        } else {
            color = ColorSand
        }

        rl.DrawCube(
            rl.Vector3{X: float32(obj.X), Y: float32(obj.Y), Z: float32(obj.Z)},
            float32(obj.SizeX),
            float32(obj.SizeY),
            float32(obj.SizeZ),
            color,
        )

        // Draw wireframe for buildings
        if obj.IsBuilding {
            rl.DrawCubeWires(
                rl.Vector3{X: float32(obj.X), Y: float32(obj.Y), Z: float32(obj.Z)},
                float32(obj.SizeX),
                float32(obj.SizeY),
                float32(obj.SizeZ),
                rl.Black,
            )
        }
    }
}

func drawCollectible(collectible *Collectible) {
    if !collectible.Active {
        return
    }

    // Pulsating effect
    time := rl.GetTime()
    scale := 1.0 + 0.2*math.Sin(float64(time)*3.0)

    rl.DrawCube(
        rl.Vector3{X: float32(collectible.X), Y: float32(collectible.Y), Z: float32(collectible.Z)},
        float32(collectible.Size*scale),
        float32(collectible.Size*scale),
        float32(collectible.Size*scale),
        ColorPickup,
    )

    // Draw rotating wireframe
    rotation := float32(time * 50.0)
    rl.DrawCubeWiresV(
        rl.Vector3{X: float32(collectible.X), Y: float32(collectible.Y), Z: float32(collectible.Z)},
        rl.Vector3{X: float32(collectible.Size * scale * 1.2), Y: float32(collectible.Size * scale * 1.2), Z: float32(collectible.Size * scale * 1.2)},
        rl.Black,
    )
}

func drawNavigationHUD(airship *Airship, nav *NavigationSystem) {
    if nav.CurrentTarget == nil {
        return
    }

    angle, distance := nav.getDirectionToTarget(airship)

    // Calculate relative angle
    relativeAngle := angle - airship.Yaw

    // Normalize to -PI to PI
    for relativeAngle > math.Pi {
        relativeAngle -= 2 * math.Pi
    }
    for relativeAngle < -math.Pi {
        relativeAngle += 2 * math.Pi
    }

    // Draw compass arrow at top center of screen
    centerX := int32(ScreenWidth / 2)
    centerY := int32(50)
    arrowLength := int32(30)

    // Calculate arrow endpoint
    endX := centerX + int32(float64(arrowLength)*math.Sin(relativeAngle))
    endY := centerY - int32(float64(arrowLength)*math.Cos(relativeAngle))

    rl.DrawCircle(centerX, centerY, 35, rl.Fade(rl.Black, 0.3))
    rl.DrawCircle(centerX, centerY, 32, rl.Fade(ColorSand, 0.5))
    rl.DrawLine(centerX, centerY, endX, endY, ColorCompass)

    // Draw arrow tip
    tipSize := float64(8)
    angle1 := relativeAngle + math.Pi - 0.4
    angle2 := relativeAngle + math.Pi + 0.4

    tip1X := endX + int32(tipSize*math.Sin(angle1))
    tip1Y := endY - int32(tipSize*math.Cos(angle1))
    tip2X := endX + int32(tipSize*math.Sin(angle2))
    tip2Y := endY - int32(tipSize*math.Cos(angle2))

    rl.DrawLine(endX, endY, tip1X, tip1Y, ColorCompass)
    rl.DrawLine(endX, endY, tip2X, tip2Y, ColorCompass)

    // Distance text
    rl.DrawText("TARGET", centerX-30, centerY+45, 12, rl.White)
    rl.DrawText(fmt.Sprintf("%.0fm", distance), centerX-25, centerY+60, 14, ColorCompass)
}
```

### Phase 7: Updated Main Loop

**File: `main.go` (updated)**

```go
package main

import (
    "fmt"
    rl "github.com/gen2brain/raylib-go/raylib"
)

const (
    ScreenWidth  = 1280
    ScreenHeight = 720
    TargetFPS    = 60
)

func main() {
    rl.InitWindow(ScreenWidth, ScreenHeight, "Go Flight Simulator v2.0 - Desert World")
    defer rl.CloseWindow()

    rl.SetTargetFPS(TargetFPS)
    rl.DisableCursor()

    // Create game objects
    airship := NewAirship()
    navigation := NewNavigationSystem()
    chunks := make(map[int64]*TerrainChunk)

    // Initialize camera
    camera := rl.Camera3D{}
    camera.Fovy = 75.0
    camera.Projection = rl.CameraPerspective

    // Main game loop
    for !rl.WindowShouldClose() {
        deltaTime := float64(rl.GetFrameTime())

        // Handle input
        HandleAirshipInput(airship, deltaTime)

        // Update airship
        airship.Update(deltaTime)

        // Check collectible collection
        navigation.checkCollection(airship)

        // Update chunks
        updateChunks(airship, chunks)

        // Update camera
        updateAirshipCamera(&camera, airship)

        // Draw
        rl.BeginDrawing()
        rl.ClearBackground(ColorSky)

        rl.BeginMode3D(camera)

        // Draw skybox elements
        drawSkybox(airship)

        // Draw terrain
        for _, chunk := range chunks {
            drawTerrain(chunk)
        }

        // Draw ground plane
        drawGroundPlane(airship)

        // Draw collectible
        if navigation.CurrentTarget != nil {
            drawCollectible(navigation.CurrentTarget)
        }

        rl.EndMode3D()

        // Draw HUD
        drawAirshipHUD(airship, navigation)
        drawNavigationHUD(airship, navigation)

        rl.EndDrawing()
    }
}

func updateChunks(airship *Airship, chunks map[int64]*TerrainChunk) {
    currentChunkX, currentChunkZ := worldToChunk(airship.X, airship.Z)

    // Generate chunks around player
    for x := currentChunkX - RenderDistance; x <= currentChunkX + RenderDistance; x++ {
        for z := currentChunkZ - RenderDistance; z <= currentChunkZ + RenderDistance; z++ {
            key := getChunkKey(x, z)
            if _, exists := chunks[key]; !exists {
                chunks[key] = generateChunk(x, z)
            }
        }
    }

    // Remove distant chunks
    for key, chunk := range chunks {
        dx := chunk.ChunkX - currentChunkX
        dz := chunk.ChunkZ - currentChunkZ

        if abs(dx) > RenderDistance+1 || abs(dz) > RenderDistance+1 {
            delete(chunks, key)
        }
    }
}

func drawGroundPlane(airship *Airship) {
    // Infinite tiling ground effect
    gridSize := float64(ChunkSize * (RenderDistance*2 + 1))

    rl.DrawCube(
        rl.Vector3{X: float32(airship.X), Y: -0.5, Z: float32(airship.Z)},
        float32(gridSize),
        1.0,
        float32(gridSize),
        ColorSand,
    )
}

func updateAirshipCamera(camera *rl.Camera3D, airship *Airship) {
    // Camera behind and above airship
    offsetDistance := 25.0
    offsetHeight := 10.0

    camX := airship.X - offsetDistance*sin(airship.Yaw)
    camY := airship.Y + offsetHeight
    camZ := airship.Z - offsetDistance*cos(airship.Yaw)

    camera.Position = rl.Vector3{
        X: float32(camX),
        Y: float32(camY),
        Z: float32(camZ),
    }

    // Look at airship
    camera.Target = rl.Vector3{
        X: float32(airship.X),
        Y: float32(airship.Y),
        Z: float32(airship.Z),
    }

    camera.Up = rl.Vector3{X: 0.0, Y: 1.0, Z: 0.0}
}

func drawAirshipHUD(airship *Airship, nav *NavigationSystem) {
    y := int32(10)

    // Flight data
    rl.DrawText(fmt.Sprintf("Altitude: %.0fm", airship.Y), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Speed: %.1f", airship.Velocity), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Heading: %.0f°", radToDeg(airship.Yaw)), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Vertical: %.1f", airship.VerticalMomentum), 10, y, 20, rl.White)

    // Journey statistics
    y += 40
    rl.DrawText(fmt.Sprintf("Collected: %d", nav.CollectedCount), 10, y, 18, ColorPickup)

    // Controls
    y = int32(ScreenHeight - 140)
    rl.DrawText("Controls:", 10, y, 16, rl.LightGray)
    y += 20
    rl.DrawText("W/S: Speed", 10, y, 14, rl.LightGray)
    y += 18
    rl.DrawText("A/D: Turn", 10, y, 14, rl.LightGray)
    y += 18
    rl.DrawText("Q/E: Altitude", 10, y, 14, rl.LightGray)
    y += 18
    rl.DrawText("R: Reset", 10, y, 14, rl.LightGray)
}

// Helper functions
func sin(rad float64) float64 {
    return math.Sin(rad)
}

func cos(rad float64) float64 {
    return math.Cos(rad)
}

func radToDeg(rad float64) float64 {
    return rad * 180.0 / 3.14159265359
}

func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}
```

---

## Building v2.0.0

```powershell
# Clean previous build
del flight-sim.exe

# Build new version
go build -o flight-sim.exe

# Run
.\flight-sim.exe
```

---

## New Controls (v2.0.0)

| Key | Action |
|-----|--------|
| W/S | Increase/Decrease forward speed |
| A/D | Turn left/right (slow airship turn) |
| Q/E | Ascend/Descend (vertical movement) |
| R | Reset position |
| ESC | Exit |

---

## Features Summary

✅ Infinite procedural desert world
✅ Chunk-based terrain generation
✅ Airship physics with slow turning
✅ Vertical ascent/descent controls
✅ Red collectible pickups
✅ Navigation compass pointing to next target
✅ Distance indicator
✅ Collection counter
✅ Desert color theme (yellow sand, red rocks)
✅ Cyan blue sky
✅ Dual sun system
✅ Sparse buildings on rock formations
✅ Smooth camera follow system

---

## Future Enhancements

- Texture loading system for custom artwork
- Wind effects and sandstorms
- More building variety
- Save/load journey progress
- Day/night cycle with dual suns
- Resource management (fuel, supplies)
- Map system
- Photo mode
