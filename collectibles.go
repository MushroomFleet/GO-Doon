package main

import (
	"math"
	"math/rand"
)

type MissionType int

const (
	MissionCollect MissionType = iota
	MissionDeliver
)

type Collectible struct {
	X, Y, Z float64
	Size    float64
	Active  bool
	ChunkX  int
	ChunkZ  int
}

type DeliveryLocation struct {
	X, Y, Z float64
	Size    float64
	Active  bool
}

type NavigationSystem struct {
	CurrentTarget      *Collectible
	DeliveryTarget     *DeliveryLocation
	Collectibles       map[int64]*Collectible
	CollectedCount     int
	PackageCount       int // Current packages held
	Score              int
	TotalDistance      float64
	CurrentMission     MissionType
	DeliveriesComplete int
	Chunks             *map[int64]*TerrainChunk // Reference to world chunks
}

func NewNavigationSystem() *NavigationSystem {
	nav := &NavigationSystem{
		Collectibles:     make(map[int64]*Collectible),
		CollectedCount:   0,
		PackageCount:     0,
		Score:            0,
		TotalDistance:    0,
		CurrentMission:   MissionCollect,
		DeliveriesComplete: 0,
	}

	// Note: First collectible will be generated after chunks are set
	return nav
}

func (n *NavigationSystem) SetChunks(chunks *map[int64]*TerrainChunk) {
	n.Chunks = chunks
	// Generate first collectible now that we have chunks
	n.generateNewCollectible(0, 0, *chunks)
}

func (n *NavigationSystem) generateNewCollectible(fromChunkX, fromChunkZ int, chunks map[int64]*TerrainChunk) {
	// Search ALL chunks for spawn points - no distance restriction
	validSpawnPoints := make([]struct {
		point SpawnPoint
		key   int64
	}, 0)

	// Collect all spawn points from all chunks
	for key, chunk := range chunks {
		for _, spawnPoint := range chunk.SpawnPoints {
			validSpawnPoints = append(validSpawnPoints, struct {
				point SpawnPoint
				key   int64
			}{spawnPoint, key})
		}
	}

	// If we have spawn points, use a random one
	if len(validSpawnPoints) > 0 {
		selected := validSpawnPoints[rand.Intn(len(validSpawnPoints))]

		collectible := &Collectible{
			X:      selected.point.X,
			Y:      selected.point.Y,
			Z:      selected.point.Z,
			Size:   7.5, // 2.5 * 3 (3x scale)
			Active: true,
			ChunkX: int(selected.point.X / ChunkSize),
			ChunkZ: int(selected.point.Z / ChunkSize),
		}

		n.Collectibles[selected.key] = collectible
		n.CurrentTarget = collectible
		return
	}

	// Fallback: spawn at random position if no spawn points found
	distance := rand.Intn(6) + 3
	angle := rand.Float64() * 2 * math.Pi
	targetChunkX := fromChunkX + int(float64(distance)*math.Cos(angle))
	targetChunkZ := fromChunkZ + int(float64(distance)*math.Sin(angle))
	baseX := float64(targetChunkX) * ChunkSize
	baseZ := float64(targetChunkZ) * ChunkSize

	collectible := &Collectible{
		X:      baseX + rand.Float64()*ChunkSize,
		Y:      120.0, // 40.0 * 3
		Z:      baseZ + rand.Float64()*ChunkSize,
		Size:   7.5,   // 2.5 * 3
		Active: true,
		ChunkX: targetChunkX,
		ChunkZ: targetChunkZ,
	}

	key := getChunkKey(targetChunkX, targetChunkZ)
	n.Collectibles[key] = collectible
	n.CurrentTarget = collectible
}

func (n *NavigationSystem) generateDeliveryLocation(fromX, fromZ float64) {
	// Generate delivery location ~18000 units away (6000 * 3 for scale)
	angle := rand.Float64() * 2 * math.Pi
	distance := 16500.0 + rand.Float64()*3000.0 // 16500-19500 units away (5500-6500 * 3)

	targetX := fromX + distance*math.Cos(angle)
	targetZ := fromZ + distance*math.Sin(angle)

	n.DeliveryTarget = &DeliveryLocation{
		X:      targetX,
		Y:      0.0,  // On the ground
		Z:      targetZ,
		Size:   45.0, // Large sphere (15.0 * 3)
		Active: true,
	}

	n.CurrentMission = MissionDeliver
}

func (n *NavigationSystem) CheckCollection(airship *Airship) bool {
	if n.CurrentMission == MissionCollect {
		if n.CurrentTarget == nil || !n.CurrentTarget.Active {
			return false
		}

		dx := airship.X - n.CurrentTarget.X
		dy := airship.Y - n.CurrentTarget.Y
		dz := airship.Z - n.CurrentTarget.Z
		distance := math.Sqrt(dx*dx + dy*dy + dz*dz)

		if distance < 30.0 { // Collection radius (10.0 * 3)
			// Collected!
			n.CurrentTarget.Active = false
			n.CollectedCount++
			n.PackageCount++
			n.Score += 10 // 10 points per collection
			n.TotalDistance += distance

			// Check if we should trigger delivery mission
			if n.PackageCount >= 10 {
				n.generateDeliveryLocation(airship.X, airship.Z)
			} else {
				// Generate next collectible
				chunkX, chunkZ := worldToChunk(airship.X, airship.Z)
				if n.Chunks != nil {
					n.generateNewCollectible(chunkX, chunkZ, *n.Chunks)
				}
			}

			return true
		}
	}

	return false
}

func (n *NavigationSystem) CheckDelivery(airship *Airship) bool {
	if n.CurrentMission != MissionDeliver || n.DeliveryTarget == nil {
		return false
	}

	dx := airship.X - n.DeliveryTarget.X
	dy := airship.Y - n.DeliveryTarget.Y
	dz := airship.Z - n.DeliveryTarget.Z
	distance := math.Sqrt(dx*dx + dy*dy + dz*dz)

	// Must be close to ground level and within radius (3x scale)
	if distance < 60.0 && airship.Y < 45.0 { // 20.0*3 and 15.0*3
		// Delivery complete!
		n.Score += 200 // 200 points for delivery
		n.PackageCount = 0
		n.DeliveriesComplete++
		n.DeliveryTarget = nil
		n.CurrentMission = MissionCollect

		// Generate new collectible (will use any available spawn point)
		if n.Chunks != nil {
			chunkX, chunkZ := worldToChunk(airship.X, airship.Z)
			n.generateNewCollectible(chunkX, chunkZ, *n.Chunks)
		}

		return true
	}

	return false
}

func (n *NavigationSystem) GetDirectionToTarget(airship *Airship) (angle float64, distance float64) {
	var dx, dz float64

	if n.CurrentMission == MissionDeliver && n.DeliveryTarget != nil {
		dx = n.DeliveryTarget.X - airship.X
		dz = n.DeliveryTarget.Z - airship.Z
	} else if n.CurrentTarget != nil {
		dx = n.CurrentTarget.X - airship.X
		dz = n.CurrentTarget.Z - airship.Z
	} else {
		return 0, 0
	}

	distance = math.Sqrt(dx*dx + dz*dz)
	angle = math.Atan2(dx, dz)

	return angle, distance
}
