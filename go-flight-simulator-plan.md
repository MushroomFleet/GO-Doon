# Go Flight Simulator - Complete Implementation Guide

A step-by-step plan to build a 3D flight simulator in Go using colored solid cubes with WASD movement and Q/E pitch controls.

---

## Overview

This flight simulator will feature:
- 3D environment with colored cubes
- First-person camera perspective
- WASD controls for movement and turning
- Q/E controls for pitch (nose up/down)
- Simple physics simulation
- Ground plane and obstacles

---

## Prerequisites

### Required Tools
1. Go 1.20 or higher
2. C compiler (GCC on Linux/Mac, MinGW on Windows)
3. Git

### Library Choice: raylib-go
We'll use `raylib-go` because it provides:
- Simple 3D rendering API
- Built-in camera management
- Cross-platform support
- No complex dependencies

---

## Step 1: Project Setup

### 1.1 Create Project Directory
```bash
mkdir go-flight-sim
cd go-flight-sim
go mod init flight-sim
```

### 1.2 Install raylib-go
```bash
go get github.com/gen2brain/raylib-go/raylib
```

### 1.3 Project Structure
```
go-flight-sim/
├── main.go           # Entry point and game loop
├── plane.go          # Plane state and physics
├── world.go          # World objects (cubes, terrain)
├── input.go          # Input handling
└── go.mod
```

---

## Step 2: Define the Plane State

### File: `plane.go`

```go
package main

import "math"

// Plane represents the aircraft's position, orientation, and physics
type Plane struct {
    // Position in 3D space
    X, Y, Z float64
    
    // Orientation (in radians)
    Pitch float64 // Rotation around X-axis (Q/E controls)
    Yaw   float64 // Rotation around Y-axis (A/D controls)
    Roll  float64 // Rotation around Z-axis (future use)
    
    // Movement
    Velocity float64 // Current speed
    Thrust   float64 // Engine power
    
    // Limits
    MaxVelocity float64
    MinVelocity float64
}

// NewPlane creates a new plane with default values
func NewPlane() *Plane {
    return &Plane{
        X:           0.0,
        Y:           15.0, // Start above ground
        Z:           0.0,
        Pitch:       0.0,
        Yaw:         0.0,
        Roll:        0.0,
        Velocity:    0.5,
        Thrust:      0.5,
        MaxVelocity: 2.0,
        MinVelocity: 0.1,
    }
}

// Update applies physics and updates plane position
func (p *Plane) Update(deltaTime float64) {
    // Calculate movement direction based on yaw and pitch
    forwardX := math.Sin(p.Yaw) * math.Cos(p.Pitch)
    forwardY := -math.Sin(p.Pitch) // Negative for correct up/down
    forwardZ := math.Cos(p.Yaw) * math.Cos(p.Pitch)
    
    // Update position based on velocity and direction
    p.X += forwardX * p.Velocity * deltaTime
    p.Y += forwardY * p.Velocity * deltaTime
    p.Z += forwardZ * p.Velocity * deltaTime
    
    // Apply gravity (simplified)
    gravityEffect := 0.5 * deltaTime
    p.Y -= gravityEffect
    
    // Ground collision
    if p.Y < 1.0 {
        p.Y = 1.0
        p.Velocity *= 0.5 // Lose speed on ground impact
    }
    
    // Update velocity based on thrust
    targetVelocity := p.Thrust * p.MaxVelocity
    velocityChange := (targetVelocity - p.Velocity) * 0.1
    p.Velocity += velocityChange * deltaTime
    
    // Clamp velocity
    if p.Velocity > p.MaxVelocity {
        p.Velocity = p.MaxVelocity
    }
    if p.Velocity < p.MinVelocity {
        p.Velocity = p.MinVelocity
    }
}
```

---

## Step 3: Input Handling

### File: `input.go`

```go
package main

import (
    rl "github.com/gen2brain/raylib-go/raylib"
    "math"
)

const (
    // Control sensitivity
    PitchSpeed  = 1.5  // Radians per second
    YawSpeed    = 1.5  // Radians per second
    ThrustSpeed = 0.5  // Thrust change per second
)

// HandleInput processes keyboard input and updates plane state
func HandleInput(plane *Plane, deltaTime float64) {
    // Pitch controls (Q/E)
    if rl.IsKeyDown(rl.KeyQ) {
        plane.Pitch += PitchSpeed * deltaTime
    }
    if rl.IsKeyDown(rl.KeyE) {
        plane.Pitch -= PitchSpeed * deltaTime
    }
    
    // Clamp pitch to prevent complete flips
    maxPitch := math.Pi / 2.5 // About 72 degrees
    if plane.Pitch > maxPitch {
        plane.Pitch = maxPitch
    }
    if plane.Pitch < -maxPitch {
        plane.Pitch = -maxPitch
    }
    
    // Yaw controls (A/D)
    if rl.IsKeyDown(rl.KeyA) {
        plane.Yaw -= YawSpeed * deltaTime
    }
    if rl.IsKeyDown(rl.KeyD) {
        plane.Yaw += YawSpeed * deltaTime
    }
    
    // Thrust controls (W/S)
    if rl.IsKeyDown(rl.KeyW) {
        plane.Thrust += ThrustSpeed * deltaTime
        if plane.Thrust > 1.0 {
            plane.Thrust = 1.0
        }
    }
    if rl.IsKeyDown(rl.KeyS) {
        plane.Thrust -= ThrustSpeed * deltaTime
        if plane.Thrust < 0.0 {
            plane.Thrust = 0.0
        }
    }
    
    // Emergency reset (R key)
    if rl.IsKeyPressed(rl.KeyR) {
        plane.X = 0.0
        plane.Y = 15.0
        plane.Z = 0.0
        plane.Pitch = 0.0
        plane.Yaw = 0.0
        plane.Velocity = 0.5
        plane.Thrust = 0.5
    }
}
```

---

## Step 4: Create the World

### File: `world.go`

```go
package main

import (
    rl "github.com/gen2brain/raylib-go/raylib"
)

// Cube represents a colored cube in the world
type Cube struct {
    X, Y, Z float64
    Size    float64
    Color   rl.Color
}

// World contains all the objects in the scene
type World struct {
    Cubes  []Cube
    Ground Cube
}

// NewWorld creates a world with various colored cubes
func NewWorld() *World {
    world := &World{
        Cubes: make([]Cube, 0),
    }
    
    // Create ground plane (large flat cube)
    world.Ground = Cube{
        X:     0.0,
        Y:     -0.5,
        Z:     0.0,
        Size:  200.0,
        Color: rl.Color{R: 34, G: 139, B: 34, A: 255}, // Forest green
    }
    
    // Create a grid of colored obstacle cubes
    colors := []rl.Color{
        rl.Red,
        rl.Blue,
        rl.Yellow,
        rl.Purple,
        rl.Orange,
        rl.Pink,
        rl.Gold,
        rl.SkyBlue,
    }
    
    cubeIndex := 0
    for x := -50.0; x <= 50.0; x += 20.0 {
        for z := -50.0; z <= 50.0; z += 20.0 {
            if x == 0.0 && z == 0.0 {
                continue // Skip center (starting position)
            }
            
            world.Cubes = append(world.Cubes, Cube{
                X:     x,
                Y:     2.5,
                Z:     z,
                Size:  5.0,
                Color: colors[cubeIndex%len(colors)],
            })
            cubeIndex++
        }
    }
    
    // Add some tall tower cubes
    for i := 0; i < 5; i++ {
        world.Cubes = append(world.Cubes, Cube{
            X:     30.0 + float64(i)*10.0,
            Y:     10.0,
            Z:     -30.0,
            Size:  3.0,
            Color: rl.Magenta,
        })
    }
    
    return world
}

// Draw renders all world objects
func (w *World) Draw() {
    // Draw ground
    rl.DrawCube(
        rl.Vector3{X: float32(w.Ground.X), Y: float32(w.Ground.Y), Z: float32(w.Ground.Z)},
        float32(w.Ground.Size),
        1.0, // Height (thin)
        float32(w.Ground.Size),
        w.Ground.Color,
    )
    
    // Draw all obstacle cubes
    for _, cube := range w.Cubes {
        rl.DrawCube(
            rl.Vector3{X: float32(cube.X), Y: float32(cube.Y), Z: float32(cube.Z)},
            float32(cube.Size),
            float32(cube.Size),
            float32(cube.Size),
            cube.Color,
        )
        
        // Draw wire frame for better visibility
        rl.DrawCubeWires(
            rl.Vector3{X: float32(cube.X), Y: float32(cube.Y), Z: float32(cube.Z)},
            float32(cube.Size),
            float32(cube.Size),
            float32(cube.Size),
            rl.Black,
        )
    }
}
```

---

## Step 5: Main Game Loop

### File: `main.go`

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
    // Initialize window
    rl.InitWindow(ScreenWidth, ScreenHeight, "Go Flight Simulator")
    defer rl.CloseWindow()
    
    rl.SetTargetFPS(TargetFPS)
    rl.DisableCursor() // Hide cursor for immersive experience
    
    // Create game objects
    plane := NewPlane()
    world := NewWorld()
    
    // Initialize camera
    camera := rl.Camera3D{}
    camera.Fovy = 75.0
    camera.Projection = rl.CameraPerspective
    
    // Main game loop
    for !rl.WindowShouldClose() {
        deltaTime := rl.GetFrameTime()
        
        // Handle input
        HandleInput(plane, float64(deltaTime))
        
        // Update physics
        plane.Update(float64(deltaTime))
        
        // Update camera to follow plane
        updateCamera(&camera, plane)
        
        // Draw
        rl.BeginDrawing()
        rl.ClearBackground(rl.SkyBlue)
        
        // 3D rendering
        rl.BeginMode3D(camera)
        world.Draw()
        rl.EndMode3D()
        
        // Draw HUD (2D overlay)
        drawHUD(plane)
        
        rl.EndDrawing()
    }
}

// updateCamera positions camera based on plane state
func updateCamera(camera *rl.Camera3D, plane *Plane) {
    // Camera position is at the plane
    camera.Position = rl.Vector3{
        X: float32(plane.X),
        Y: float32(plane.Y),
        Z: float32(plane.Z),
    }
    
    // Calculate look direction based on yaw and pitch
    lookDist := 10.0
    targetX := plane.X + lookDist*sin(plane.Yaw)*cos(plane.Pitch)
    targetY := plane.Y - lookDist*sin(plane.Pitch)
    targetZ := plane.Z + lookDist*cos(plane.Yaw)*cos(plane.Pitch)
    
    camera.Target = rl.Vector3{
        X: float32(targetX),
        Y: float32(targetY),
        Z: float32(targetZ),
    }
    
    // Up vector (simplified - doesn't account for roll)
    camera.Up = rl.Vector3{X: 0.0, Y: 1.0, Z: 0.0}
}

// drawHUD displays flight information
func drawHUD(plane *Plane) {
    // Display flight data
    y := int32(10)
    rl.DrawText(fmt.Sprintf("Altitude: %.1f", plane.Y), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Speed: %.2f", plane.Velocity), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Thrust: %.0f%%", plane.Thrust*100), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Pitch: %.1f°", radToDeg(plane.Pitch)), 10, y, 20, rl.White)
    y += 25
    rl.DrawText(fmt.Sprintf("Heading: %.1f°", radToDeg(plane.Yaw)), 10, y, 20, rl.White)
    
    // Controls help
    y = int32(ScreenHeight - 120)
    rl.DrawText("Controls:", 10, y, 16, rl.LightGray)
    y += 20
    rl.DrawText("W/S: Thrust Up/Down", 10, y, 14, rl.LightGray)
    y += 18
    rl.DrawText("A/D: Turn Left/Right", 10, y, 14, rl.LightGray)
    y += 18
    rl.DrawText("Q/E: Pitch Up/Down", 10, y, 14, rl.LightGray)
    y += 18
    rl.DrawText("R: Reset", 10, y, 14, rl.LightGray)
}

// Helper functions
func sin(rad float64) float64 {
    return float64(rl.Sin(float32(rad)))
}

func cos(rad float64) float64 {
    return float64(rl.Cos(float32(rad)))
}

func radToDeg(rad float64) float64 {
    return rad * 180.0 / 3.14159265359
}
```

---

## Step 6: Build and Run

### 6.1 Build the Project
```bash
go build -o flight-sim
```

### 6.2 Run the Simulator
```bash
./flight-sim
```

---

## Step 7: Controls Reference

| Key | Action |
|-----|--------|
| W | Increase thrust |
| S | Decrease thrust |
| A | Turn left (yaw) |
| D | Turn right (yaw) |
| Q | Pitch up (nose up) |
| E | Pitch down (nose down) |
| R | Reset to starting position |
| ESC | Exit simulator |

---

## Step 8: Enhancements (Optional)

### 8.1 Add Roll Control
Add roll mechanics for banking turns:

```go
// In input.go
if rl.IsKeyDown(rl.KeyZ) {
    plane.Roll -= RollSpeed * deltaTime
}
if rl.IsKeyDown(rl.KeyC) {
    plane.Roll += RollSpeed * deltaTime
}
```

### 8.2 Add Collision Detection
Check distance to cubes and trigger events:

```go
func (w *World) CheckCollisions(plane *Plane) bool {
    for _, cube := range w.Cubes {
        dx := plane.X - cube.X
        dy := plane.Y - cube.Y
        dz := plane.Z - cube.Z
        distance := math.Sqrt(dx*dx + dy*dy + dz*dz)
        
        if distance < cube.Size {
            return true // Collision!
        }
    }
    return false
}
```

### 8.3 Add Sound Effects
```go
// In main.go
rl.InitAudioDevice()
defer rl.CloseAudioDevice()

engineSound := rl.LoadSound("engine.wav")
rl.PlaySound(engineSound)
```

### 8.4 Add Skybox
Replace solid background with textured sky:

```go
skybox := rl.LoadTexture("skybox.png")
rl.DrawTexturePro(skybox, srcRect, destRect, origin, 0, rl.White)
```

---

## Troubleshooting

### Issue: "gcc not found"
**Solution**: Install a C compiler
- **Linux**: `sudo apt-get install build-essential`
- **Mac**: `xcode-select --install`
- **Windows**: Install MinGW-w64

### Issue: Raylib import errors
**Solution**: Verify raylib-go installation
```bash
go get -u github.com/gen2brain/raylib-go/raylib
go mod tidy
```

### Issue: Performance problems
**Solution**: Reduce number of cubes in world.go or lower target FPS

---

## Complete File Checklist

- [ ] `main.go` - Game loop and rendering
- [ ] `plane.go` - Plane physics and state
- [ ] `input.go` - Keyboard controls
- [ ] `world.go` - World objects and cubes
- [ ] `go.mod` - Dependencies
- [ ] Build successful
- [ ] Runs without errors
- [ ] All controls working

---

## Next Steps

1. Follow steps 1-6 to build the basic simulator
2. Test all controls thoroughly
3. Add enhancements from Step 8
4. Customize cube colors and positions
5. Add your own features (weather, obstacles, targets, etc.)

Happy flying! 🛩️
