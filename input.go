package main

import rl "github.com/gen2brain/raylib-go/raylib"

// HandleAirshipInput processes keyboard input for airship controls
func HandleAirshipInput(airship *Airship, deltaTime float64) {
	// Horizontal turning (A/D)
	if rl.IsKeyDown(rl.KeyA) {
		airship.Turn(-1.0, deltaTime)
	} else if rl.IsKeyDown(rl.KeyD) {
		airship.Turn(1.0, deltaTime)
	}

	// Altitude control (Q/E)
	if rl.IsKeyDown(rl.KeyQ) {
		airship.ChangeAltitude(1.0, deltaTime) // Ascend
	} else if rl.IsKeyDown(rl.KeyE) {
		airship.ChangeAltitude(-1.0, deltaTime) // Descend
	} else {
		airship.ChangeAltitude(0.0, deltaTime) // Stabilize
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
		airship.VerticalMomentum = 0.0
	}
}
