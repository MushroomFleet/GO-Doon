package main

import (
	"fmt"
	"math"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	TargetFPS    = 60
)

func main() {
	// Enable MSAA for smoother edges (must be before InitWindow)
	rl.SetConfigFlags(rl.FlagMsaa4xHint)

	rl.InitWindow(ScreenWidth, ScreenHeight, "Go Flight Simulator v2.5 - Desert World")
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

	// Give navigation system access to chunks after initial generation
	// Generate initial chunks first
	updateChunks(airship, chunks)
	navigation.SetChunks(&chunks)

	// Main game loop
	for !rl.WindowShouldClose() {
		deltaTime := float64(rl.GetFrameTime())

		// Handle input
		HandleAirshipInput(airship, deltaTime)

		// Update airship
		airship.Update(deltaTime)

		// Check collectible collection and delivery
		navigation.CheckCollection(airship)
		navigation.CheckDelivery(airship)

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

		// Draw ground plane
		drawGroundPlane(airship)

		// Draw terrain
		for _, chunk := range chunks {
			drawTerrain(chunk)
		}

		// Draw airship model
		drawAirshipModel(airship)

		// Draw collectible or delivery location
		if navigation.CurrentMission == MissionCollect && navigation.CurrentTarget != nil {
			drawCollectible(navigation.CurrentTarget)
		} else if navigation.CurrentMission == MissionDeliver && navigation.DeliveryTarget != nil {
			drawDeliveryLocation(navigation.DeliveryTarget)
		}

		rl.EndMode3D()

		// Draw HUD
		drawAirshipHUD(airship, navigation)
		drawNavigationHUD(airship, navigation)
		drawMinimap(airship, navigation, chunks)

		rl.EndDrawing()
	}
}

func updateChunks(airship *Airship, chunks map[int64]*TerrainChunk) {
	currentChunkX, currentChunkZ := worldToChunk(airship.X, airship.Z)

	// Generate chunks around player
	for x := currentChunkX - RenderDistance; x <= currentChunkX+RenderDistance; x++ {
		for z := currentChunkZ - RenderDistance; z <= currentChunkZ+RenderDistance; z++ {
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
	rl.DrawText(fmt.Sprintf("Score: %d", nav.Score), 10, y, 20, rl.Gold)
	y += 25
	rl.DrawText(fmt.Sprintf("Packages: %d/10", nav.PackageCount), 10, y, 18, ColorPickup)
	y += 22
	rl.DrawText(fmt.Sprintf("Deliveries: %d", nav.DeliveriesComplete), 10, y, 18, rl.Green)

	// Mission status
	if nav.CurrentMission == MissionDeliver {
		y += 30
		rl.DrawText("MISSION: DELIVER", 10, y, 16, rl.Yellow)
		y += 18
		rl.DrawText("Land near black sphere!", 10, y, 12, rl.LightGray)
	}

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
