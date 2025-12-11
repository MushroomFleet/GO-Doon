package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Desert Color Palette
var (
	ColorSand       = rl.Color{R: 212, G: 165, B: 116, A: 255} // Warm sand
	ColorRock       = rl.Color{R: 139, G: 69, B: 19, A: 255}   // Dark red-brown rock
	ColorRockLight  = rl.Color{R: 160, G: 82, B: 45, A: 255}   // Lighter rock
	ColorSky        = rl.Color{R: 0, G: 180, B: 216, A: 255}   // Hard cyan blue
	ColorBuilding   = rl.Color{R: 120, G: 100, B: 80, A: 255}  // Weathered tan
	ColorPickup     = rl.Color{R: 220, G: 20, B: 20, A: 255}   // Bright red
	ColorCompass    = rl.Color{R: 255, G: 255, B: 0, A: 255}   // Yellow arrow
	ColorAirship    = rl.Color{R: 192, G: 192, B: 192, A: 255} // Silver airship
	ColorDelivery   = rl.Color{R: 0, G: 0, B: 0, A: 255}       // Black delivery sphere

	// Sun colors
	ColorSun1 = rl.Color{R: 255, G: 240, B: 200, A: 255} // Warm white
	ColorSun2 = rl.Color{R: 255, G: 200, B: 150, A: 255} // Orange tint
)

const (
	Sun1Size     = 80.0   // Increased proportionally with distance (24 * 3.3)
	Sun2Size     = 50.0   // Increased proportionally with distance (15 * 3.3)
	Sun1Distance = 5000.0 // Increased to be beyond max render distance (1800 * 2.8)
	Sun2Distance = 6000.0 // Increased to be beyond max render distance (1800 * 3.3)
)
