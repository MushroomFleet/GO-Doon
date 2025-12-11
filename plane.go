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
