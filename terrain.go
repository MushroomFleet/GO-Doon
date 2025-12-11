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
	ChunkX       int
	ChunkZ       int
	Objects      []TerrainObject
	Generated    bool
	SpawnPoints  []SpawnPoint // Valid locations for package spawning
}

type SpawnPoint struct {
	X, Y, Z float64
}

type TerrainObject struct {
	X, Y, Z             float64
	SizeX, SizeY, SizeZ float64
	Type                TerrainType
	IsBuilding          bool
}

const (
	ChunkSize      = 300.0 // 3x scale increase
	RenderDistance = 3     // Chunks in each direction
)

func generateChunk(chunkX, chunkZ int) *TerrainChunk {
	chunk := &TerrainChunk{
		ChunkX:      chunkX,
		ChunkZ:      chunkZ,
		Objects:     make([]TerrainObject, 0),
		Generated:   true,
		SpawnPoints: make([]SpawnPoint, 0),
	}

	// Seed based on chunk coordinates for consistency
	seed := int64(chunkX*1000 + chunkZ)
	rng := rand.New(rand.NewSource(seed))

	baseX := float64(chunkX) * ChunkSize
	baseZ := float64(chunkZ) * ChunkSize

	// Generate rock formations in tight clusters (10% chance per chunk, but more rocks when present)
	if rng.Float64() < 0.1 {
		// Create a cluster center point
		clusterX := baseX + rng.Float64()*ChunkSize
		clusterZ := baseZ + rng.Float64()*ChunkSize
		numRocks := rng.Intn(5) + 3 // 3-7 rocks per cluster

		for i := 0; i < numRocks; i++ {
			// Rocks spawn close to cluster center (3x scale)
			offsetX := (rng.Float64() - 0.5) * 180.0 // 60.0 * 3
			offsetZ := (rng.Float64() - 0.5) * 180.0

			rock := TerrainObject{
				X:     clusterX + offsetX,
				Y:     rng.Float64()*12.0 + 4.5,  // 4.0*3 + 1.5*3
				Z:     clusterZ + offsetZ,
				SizeX: rng.Float64()*22.5 + 15.0, // 7.5*3 + 5.0*3
				SizeY: rng.Float64()*30.0 + 15.0, // 10.0*3 + 5.0*3
				SizeZ: rng.Float64()*22.5 + 15.0, // 7.5*3 + 5.0*3
				Type:  TerrainRock,
			}
			chunk.Objects = append(chunk.Objects, rock)

			// Calculate top of rock for building placement
			rockTopY := rock.Y + rock.SizeY/2

			// Add 2-4 buildings on top of each rock - all at same height
			numBuildings := rng.Intn(3) + 2
			for j := 0; j < numBuildings; j++ {
				buildingSizeY := rng.Float64()*6.0 + 4.5 // 2.0*3 + 1.5*3
				building := TerrainObject{
					X:          rock.X + (rng.Float64()-0.5)*rock.SizeX*0.8,
					Y:          rockTopY + buildingSizeY/2, // All buildings at same height on rock surface
					Z:          rock.Z + (rng.Float64()-0.5)*rock.SizeZ*0.8,
					SizeX:      rng.Float64()*4.5 + 3.0, // 1.5*3 + 1.0*3
					SizeY:      buildingSizeY,
					SizeZ:      rng.Float64()*4.5 + 3.0, // 1.5*3 + 1.0*3
					Type:       TerrainRock,
					IsBuilding: true,
				}
				chunk.Objects = append(chunk.Objects, building)

				// Add spawn point above this building (3x scale)
				chunk.SpawnPoints = append(chunk.SpawnPoints, SpawnPoint{
					X: building.X,
					Y: building.Y + building.SizeY/2 + 45.0, // 15.0 * 3
					Z: building.Z,
				})
			}

			// Also add spawn point above the rock itself (3x scale)
			chunk.SpawnPoints = append(chunk.SpawnPoints, SpawnPoint{
				X: rock.X,
				Y: rockTopY + 60.0, // 20.0 * 3
				Z: rock.Z,
			})
		}
	}

	// Generate sand dunes (small height variations) - 3x scale
	numDunes := rng.Intn(5) + 2
	for i := 0; i < numDunes; i++ {
		dune := TerrainObject{
			X:     baseX + rng.Float64()*ChunkSize,
			Y:     1.5,                            // 0.5 * 3
			Z:     baseZ + rng.Float64()*ChunkSize,
			SizeX: rng.Float64()*60.0 + 45.0, // 20.0*3 + 15.0*3
			SizeY: rng.Float64()*6.0 + 3.0,   // 2.0*3 + 1.0*3
			SizeZ: rng.Float64()*60.0 + 45.0, // 20.0*3 + 15.0*3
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
