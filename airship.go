package main

import "math"

type Airship struct {
	// Position
	X, Y, Z float64

	// Orientation
	Yaw  float64 // Horizontal rotation
	Roll float64 // Banking angle during turns

	// Movement
	Velocity         float64
	VerticalVelocity float64

	// Airship characteristics
	MaxSpeed    float64
	TurnRate    float64 // Slow turn rate
	RollRate    float64 // Banking speed
	AscentRate  float64 // Vertical climb speed
	DescentRate float64 // Vertical descend speed

	// Altitude constraints
	MinAltitude float64
	MaxAltitude float64

	// Momentum
	ForwardMomentum  float64
	VerticalMomentum float64
}

func NewAirship() *Airship {
	return &Airship{
		X:                0.0,
		Y:                50.0, // Start at medium altitude
		Z:                0.0,
		Yaw:              0.0,
		Roll:             0.0,
		Velocity:         15.0,
		MaxSpeed:         30.0,
		TurnRate:         0.45, // 50% faster turns (was 0.3)
		RollRate:         1.0,
		AscentRate:       8.0,
		DescentRate:      8.0,
		MinAltitude:      5.0,
		MaxAltitude:      200.0,
		ForwardMomentum:  15.0,
		VerticalMomentum: 0.0,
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
	targetRoll := direction * 0.3 // Max 0.3 radians bank
	a.Roll += (targetRoll - a.Roll) * a.RollRate * deltaTime
}

func (a *Airship) ChangeAltitude(direction float64, deltaTime float64) {
	// direction: +1 for ascent, -1 for descent
	if direction > 0 {
		a.VerticalMomentum += a.AscentRate * deltaTime
	} else if direction < 0 {
		a.VerticalMomentum -= a.DescentRate * deltaTime
	} else {
		// Natural stabilization when no input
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
	if a.Velocity < 0.0 {
		a.Velocity = 0.0 // Allow complete stop
	}
}
