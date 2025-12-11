package main

import (
	"math"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type SandstormSystem struct {
	Active          bool
	Intensity       float32 // 0.0 to 1.0
	TimeElapsed     float64
	CycleDuration   float64 // Total cycle time (storm + clear)
	StormDuration   float64 // How long storm lasts
	FadeInDuration  float64 // Time to fade in
	FadeOutDuration float64 // Time to fade out
}

func NewSandstormSystem() *SandstormSystem {
	return &SandstormSystem{
		Active:          false,
		Intensity:       0.0,
		TimeElapsed:     0.0,
		CycleDuration:   240.0, // 4 minutes total (3 min clear + 1 min storm)
		StormDuration:   60.0,  // 1 minute storm
		FadeInDuration:  5.0,   // 5 second fade in
		FadeOutDuration: 5.0,   // 5 second fade out
	}
}

func (s *SandstormSystem) Update(deltaTime float64) {
	s.TimeElapsed += deltaTime

	// Calculate cycle position
	cyclePosition := math.Mod(s.TimeElapsed, s.CycleDuration)

	// Storm starts at 180 seconds (3 minutes of clear weather)
	clearDuration := s.CycleDuration - s.StormDuration

	if cyclePosition >= clearDuration {
		// In storm phase
		s.Active = true
		stormTime := cyclePosition - clearDuration

		if stormTime < s.FadeInDuration {
			// Fading in
			s.Intensity = float32(stormTime / s.FadeInDuration)
		} else if stormTime > (s.StormDuration - s.FadeOutDuration) {
			// Fading out
			fadeOutTime := stormTime - (s.StormDuration - s.FadeOutDuration)
			s.Intensity = float32(1.0 - (fadeOutTime / s.FadeOutDuration))
		} else {
			// Full intensity
			s.Intensity = 1.0
		}
	} else {
		// Clear weather
		s.Active = false
		s.Intensity = 0.0
	}

	// Clamp intensity
	if s.Intensity < 0.0 {
		s.Intensity = 0.0
	}
	if s.Intensity > 1.0 {
		s.Intensity = 1.0
	}
}

func (s *SandstormSystem) DrawEffect(airship *Airship) {
	if s.Intensity <= 0.0 {
		return
	}

	// Draw 3D particle-like planes swirling around airship
	numParticles := int(s.Intensity * 150.0) // Up to 150 particles at full intensity

	for i := 0; i < numParticles; i++ {
		// Create swirling motion
		angle := float64(i)*0.5 + s.TimeElapsed*2.0
		radius := 30.0 + float64(i)*0.8
		height := math.Sin(angle*0.3+float64(i)*0.2) * 40.0

		particleX := airship.X + radius*math.Cos(angle)
		particleY := airship.Y + height
		particleZ := airship.Z + radius*math.Sin(angle)

		// Particle size varies
		size := float32(3.0 + math.Sin(angle*2.0+float64(i))*2.0)

		// Sand-colored particles with varying opacity
		alpha := s.Intensity * 0.3 * float32(0.5+math.Sin(angle+float64(i))*0.5)
		color := rl.Color{
			R: 212,
			G: 165,
			B: 116,
			A: uint8(alpha * 255),
		}

		rl.DrawCube(
			rl.Vector3{X: float32(particleX), Y: float32(particleY), Z: float32(particleZ)},
			size,
			size,
			size,
			color,
		)
	}
}

func (s *SandstormSystem) Draw2DOverlay() {
	if s.Intensity <= 0.0 {
		return
	}

	// Draw fog overlay reducing visibility (increased from 0.6 to 0.85)
	fogAlpha := s.Intensity * 0.85 // Max 85% opacity for more intense effect
	rl.DrawRectangle(
		0,
		0,
		ScreenWidth,
		ScreenHeight,
		rl.Fade(ColorSand, fogAlpha),
	)

	// Draw warning text when storm is active
	if s.Intensity > 0.3 {
		warningText := "SANDSTORM WARNING - REDUCED VISIBILITY"
		textWidth := rl.MeasureText(warningText, 20)

		// Pulsating warning
		pulse := float32(0.7 + 0.3*math.Sin(s.TimeElapsed*4.0))

		rl.DrawText(
			warningText,
			ScreenWidth/2-textWidth/2,
			ScreenHeight-50,
			20,
			rl.Fade(rl.Red, pulse*s.Intensity),
		)
	}
}

func (s *SandstormSystem) GetVisibilityMultiplier() float32 {
	// Return a value from 1.0 (full visibility) to 0.15 (15% visibility during storm)
	return 1.0 - (s.Intensity * 0.85)
}

func (s *SandstormSystem) GetTimeUntilNextStorm() float64 {
	cyclePosition := math.Mod(s.TimeElapsed, s.CycleDuration)
	clearDuration := s.CycleDuration - s.StormDuration

	if cyclePosition < clearDuration {
		return clearDuration - cyclePosition
	}
	return s.CycleDuration - cyclePosition
}

func (s *SandstormSystem) GetRenderDistanceMultiplier() float64 {
	if s.Active {
		// During storm: 50% of normal render distance
		return 0.5
	}
	// Clear weather: 200% of base render distance (100% increase)
	return 2.0
}
