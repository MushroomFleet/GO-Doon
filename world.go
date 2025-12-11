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
