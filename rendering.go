package main

import (
	"fmt"
	"math"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func drawAirshipModel(airship *Airship) {
	// Draw silver sphere representing the airship (3x scale)
	airshipSize := float32(18.0) // 6.0 * 3

	rl.DrawSphere(
		rl.Vector3{X: float32(airship.X), Y: float32(airship.Y), Z: float32(airship.Z)},
		airshipSize/2, // Radius
		ColorAirship,
	)

	// Draw wireframe for better visibility
	rl.DrawSphereWires(
		rl.Vector3{X: float32(airship.X), Y: float32(airship.Y), Z: float32(airship.Z)},
		airshipSize/2,
		8,
		8,
		rl.Black,
	)
}

func drawSkybox(airship *Airship) {
	// Draw cyan sky background (already set with ClearBackground)

	// Calculate sun positions relative to airship (3x scale)
	// Sun 1 (larger, primary)
	sun1X := airship.X + Sun1Distance*math.Cos(0.5)
	sun1Y := 450.0 // 150.0 * 3
	sun1Z := airship.Z + Sun1Distance*math.Sin(0.5)

	rl.DrawSphere(
		rl.Vector3{X: float32(sun1X), Y: float32(sun1Y), Z: float32(sun1Z)},
		float32(Sun1Size),
		ColorSun1,
	)

	// Sun 2 (smaller, secondary)
	sun2X := airship.X + Sun2Distance*math.Cos(2.0)
	sun2Y := 360.0 // 120.0 * 3
	sun2Z := airship.Z + Sun2Distance*math.Sin(2.0)

	rl.DrawSphere(
		rl.Vector3{X: float32(sun2X), Y: float32(sun2Y), Z: float32(sun2Z)},
		float32(Sun2Size),
		ColorSun2,
	)
}

func drawTerrainWithHeatHaze(chunk *TerrainChunk, airship *Airship) {
	time := float64(rl.GetTime())

	for _, obj := range chunk.Objects {
		// Calculate distance from airship to object
		dx := obj.X - airship.X
		dz := obj.Z - airship.Z
		distance := math.Sqrt(dx*dx + dz*dz)

		// Heat haze effect parameters
		const hazeStartDistance = 600.0  // Start haze at 600 units (2 chunks away)
		const hazeMaxDistance = 1200.0   // Max haze at 1200 units (4 chunks away)
		const hazeStrength = 4.0         // Maximum vertical offset in units
		const hazeSpeed = 0.8            // Animation speed
		const hazeFrequency = 0.015      // Wave frequency

		// Calculate haze intensity based on distance
		var hazeIntensity float64 = 0.0
		if distance > hazeStartDistance {
			hazeIntensity = (distance - hazeStartDistance) / (hazeMaxDistance - hazeStartDistance)
			if hazeIntensity > 1.0 {
				hazeIntensity = 1.0
			}
		}

		// Apply wavy heat haze offset to Y position
		var yOffset float64 = 0.0
		if hazeIntensity > 0.0 {
			// Create wavy distortion using multiple sine waves
			wave1 := math.Sin(obj.X*hazeFrequency + time*hazeSpeed)
			wave2 := math.Cos(obj.Z*hazeFrequency*0.7 + time*hazeSpeed*1.3)
			yOffset = (wave1 + wave2*0.5) * hazeStrength * hazeIntensity
		}
		var color rl.Color
		var ambientFactor float32 = 1.0

		if obj.IsBuilding {
			color = ColorBuilding
			ambientFactor = 0.9 // Slight ambient darkening for buildings
		} else if obj.Type == TerrainRock {
			color = ColorRock
			ambientFactor = 0.85 // Darker rocks for contrast
		} else {
			color = ColorSand
			ambientFactor = 1.0
		}

		// Apply ambient lighting
		litColor := rl.Color{
			R: uint8(float32(color.R) * ambientFactor),
			G: uint8(float32(color.G) * ambientFactor),
			B: uint8(float32(color.B) * ambientFactor),
			A: color.A,
		}

		// Apply distance fade for far objects (atmospheric perspective)
		var fadeAlpha float32 = 1.0
		if hazeIntensity > 0.5 {
			fadeAlpha = 1.0 - float32((hazeIntensity-0.5)*0.4) // Max 20% fade
		}
		litColor.A = uint8(float32(litColor.A) * fadeAlpha)

		// Draw cube with heat haze Y offset applied
		rl.DrawCube(
			rl.Vector3{X: float32(obj.X), Y: float32(obj.Y + yOffset), Z: float32(obj.Z)},
			float32(obj.SizeX),
			float32(obj.SizeY),
			float32(obj.SizeZ),
			litColor,
		)

		// Draw simple shadow plane below objects (cheap shadow effect)
		// Raised to 0.5 to eliminate Z-fighting with ground plane
		if obj.Type == TerrainRock || obj.IsBuilding {
			shadowY := float32(0.5) // Raised above ground to prevent z-fighting
			shadowSize := float32(math.Max(obj.SizeX, obj.SizeZ) * 1.2)

			rl.DrawPlane(
				rl.Vector3{X: float32(obj.X), Y: shadowY, Z: float32(obj.Z)},
				rl.Vector2{X: shadowSize, Y: shadowSize},
				rl.Fade(rl.Black, 0.3),
			)
		}

		// Draw wireframe for buildings (with heat haze offset)
		if obj.IsBuilding {
			rl.DrawCubeWires(
				rl.Vector3{X: float32(obj.X), Y: float32(obj.Y + yOffset), Z: float32(obj.Z)},
				float32(obj.SizeX),
				float32(obj.SizeY),
				float32(obj.SizeZ),
				rl.Fade(rl.Black, fadeAlpha),
			)
		}
	}
}

// drawTerrain - original function kept for backwards compatibility
func drawTerrain(chunk *TerrainChunk) {
	for _, obj := range chunk.Objects {
		var color rl.Color
		var ambientFactor float32 = 1.0

		if obj.IsBuilding {
			color = ColorBuilding
			ambientFactor = 0.9
		} else if obj.Type == TerrainRock {
			color = ColorRock
			ambientFactor = 0.85
		} else {
			color = ColorSand
			ambientFactor = 1.0
		}

		litColor := rl.Color{
			R: uint8(float32(color.R) * ambientFactor),
			G: uint8(float32(color.G) * ambientFactor),
			B: uint8(float32(color.B) * ambientFactor),
			A: color.A,
		}

		rl.DrawCube(
			rl.Vector3{X: float32(obj.X), Y: float32(obj.Y), Z: float32(obj.Z)},
			float32(obj.SizeX),
			float32(obj.SizeY),
			float32(obj.SizeZ),
			litColor,
		)

		if obj.Type == TerrainRock || obj.IsBuilding {
			shadowY := float32(0.5) // Raised to prevent z-fighting
			shadowSize := float32(math.Max(obj.SizeX, obj.SizeZ) * 1.2)
			rl.DrawPlane(
				rl.Vector3{X: float32(obj.X), Y: shadowY, Z: float32(obj.Z)},
				rl.Vector2{X: shadowSize, Y: shadowSize},
				rl.Fade(rl.Black, 0.3),
			)
		}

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

	// Draw main cube first (solid)
	rl.DrawCube(
		rl.Vector3{X: float32(collectible.X), Y: float32(collectible.Y), Z: float32(collectible.Z)},
		float32(collectible.Size*scale),
		float32(collectible.Size*scale),
		float32(collectible.Size*scale),
		ColorPickup,
	)

	// Draw glow layers on top (bloom-like effect)
	for i := 1; i <= 3; i++ {
		glowScale := scale * (1.0 + float64(i)*0.2)
		glowAlpha := float32(0.15 / float64(i))

		rl.DrawCube(
			rl.Vector3{X: float32(collectible.X), Y: float32(collectible.Y), Z: float32(collectible.Z)},
			float32(collectible.Size*glowScale),
			float32(collectible.Size*glowScale),
			float32(collectible.Size*glowScale),
			rl.Fade(ColorPickup, glowAlpha),
		)
	}

	// Draw rotating wireframe
	rl.DrawCubeWires(
		rl.Vector3{X: float32(collectible.X), Y: float32(collectible.Y), Z: float32(collectible.Z)},
		float32(collectible.Size*scale*1.2),
		float32(collectible.Size*scale*1.2),
		float32(collectible.Size*scale*1.2),
		rl.Black,
	)
}

func drawNavigationHUD(airship *Airship, nav *NavigationSystem) {
	if nav.CurrentTarget == nil {
		return
	}

	angle, distance := nav.GetDirectionToTarget(airship)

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

	// Distance text with mission indicator
	if nav.CurrentMission == MissionDeliver {
		rl.DrawText("DELIVERY", centerX-35, centerY+45, 12, rl.White)
	} else {
		rl.DrawText("TARGET", centerX-30, centerY+45, 12, rl.White)
	}
	rl.DrawText(fmt.Sprintf("%.0fm", distance), centerX-25, centerY+60, 14, ColorCompass)
}

func drawDeliveryLocation(delivery *DeliveryLocation) {
	if delivery == nil || !delivery.Active {
		return
	}

	// Draw large black sphere on ground
	rl.DrawSphere(
		rl.Vector3{X: float32(delivery.X), Y: float32(delivery.Y + delivery.Size/2), Z: float32(delivery.Z)},
		float32(delivery.Size),
		ColorDelivery,
	)

	// Draw pulsating ring around it
	time := rl.GetTime()
	ringScale := 1.0 + 0.15*math.Sin(float64(time)*2.0)

	rl.DrawSphereWires(
		rl.Vector3{X: float32(delivery.X), Y: float32(delivery.Y + delivery.Size/2), Z: float32(delivery.Z)},
		float32(delivery.Size*ringScale),
		16,
		16,
		rl.Yellow,
	)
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

func drawMinimap(airship *Airship, nav *NavigationSystem, chunks map[int64]*TerrainChunk) {
	// Minimap constants
	minimapX := int32(ScreenWidth - 210)
	minimapY := int32(10)
	minimapSize := int32(200)
	minimapScale := 2.0 // Units per pixel

	// Draw minimap background
	rl.DrawRectangle(minimapX, minimapY, minimapSize, minimapSize, rl.Fade(rl.Black, 0.7))
	rl.DrawRectangleLines(minimapX, minimapY, minimapSize, minimapSize, rl.White)

	// Draw title
	rl.DrawText("RADAR", minimapX+75, minimapY+5, 12, rl.LightGray)

	// Center of minimap represents player position
	centerX := minimapX + minimapSize/2
	centerY := minimapY + minimapSize/2

	// Draw rendered chunks (no fog of war) - clipped to minimap bounds
	currentChunkX, currentChunkZ := worldToChunk(airship.X, airship.Z)
	for x := currentChunkX - RenderDistance; x <= currentChunkX+RenderDistance; x++ {
		for z := currentChunkZ - RenderDistance; z <= currentChunkZ+RenderDistance; z++ {
			key := getChunkKey(x, z)
			if _, exists := chunks[key]; exists {
				// Calculate chunk center position relative to player
				chunkCenterX := float64(x)*ChunkSize + ChunkSize/2
				chunkCenterZ := float64(z)*ChunkSize + ChunkSize/2
				relX := (chunkCenterX - airship.X) / minimapScale
				relZ := (chunkCenterZ - airship.Z) / minimapScale

				screenX := centerX + int32(relX)
				screenY := centerY + int32(relZ)

				// Only draw small dot if within minimap bounds
				if screenX >= minimapX && screenX <= minimapX+minimapSize &&
					screenY >= minimapY && screenY <= minimapY+minimapSize {
					rl.DrawRectangle(
						screenX-2,
						screenY-2,
						4,
						4,
						rl.Fade(ColorSand, 0.5),
					)
				}
			}
		}
	}

	// Draw fog of war (unrendered areas)
	// This is shown as darker areas outside the render distance

	// Draw rock clusters as dots
	for _, chunk := range chunks {
		if len(chunk.Objects) > 0 {
			// Find first rock in chunk
			for _, obj := range chunk.Objects {
				if obj.Type == TerrainRock && !obj.IsBuilding {
					relX := (obj.X - airship.X) / minimapScale
					relZ := (obj.Z - airship.Z) / minimapScale

					screenX := centerX + int32(relX)
					screenY := centerY + int32(relZ)

					// Only draw if within minimap bounds
					if screenX >= minimapX && screenX <= minimapX+minimapSize &&
						screenY >= minimapY && screenY <= minimapY+minimapSize {
						rl.DrawCircle(screenX, screenY, 2, ColorRockLight)
					}
					break // Only draw one marker per chunk
				}
			}
		}
	}

	// Draw current target
	if nav.CurrentMission == MissionCollect && nav.CurrentTarget != nil {
		relX := (nav.CurrentTarget.X - airship.X) / minimapScale
		relZ := (nav.CurrentTarget.Z - airship.Z) / minimapScale
		screenX := centerX + int32(relX)
		screenY := centerY + int32(relZ)

		if screenX >= minimapX && screenX <= minimapX+minimapSize &&
			screenY >= minimapY && screenY <= minimapY+minimapSize {
			rl.DrawCircle(screenX, screenY, 4, ColorPickup)
		}
	} else if nav.CurrentMission == MissionDeliver && nav.DeliveryTarget != nil {
		relX := (nav.DeliveryTarget.X - airship.X) / minimapScale
		relZ := (nav.DeliveryTarget.Z - airship.Z) / minimapScale
		screenX := centerX + int32(relX)
		screenY := centerY + int32(relZ)

		if screenX >= minimapX && screenX <= minimapX+minimapSize &&
			screenY >= minimapY && screenY <= minimapY+minimapSize {
			rl.DrawCircle(screenX, screenY, 6, rl.Yellow)
		}
	}

	// Draw player as silver dot in center
	rl.DrawCircle(centerX, centerY, 4, ColorAirship)
	rl.DrawCircleLines(centerX, centerY, 4, rl.White)

	// Draw heading indicator
	headingLength := int32(15)
	headingX := centerX + int32(float64(headingLength)*math.Sin(airship.Yaw))
	headingY := centerY + int32(float64(headingLength)*math.Cos(airship.Yaw))
	rl.DrawLine(centerX, centerY, headingX, headingY, rl.White)
}
