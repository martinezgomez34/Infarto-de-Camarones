package main

import "time"
import "github.com/hajimehoshi/ebiten/v2"

var (
	runnerImage *ebiten.Image
	itemImage   *ebiten.Image
)

const (
	screenWidth  = 320
	screenHeight = 240
	frameOX      = 0
	frameOY      = 32
	frameWidth   = 32
	frameHeight  = 32
	frameCount   = 8
)

const (
	speed     = 4.0
	gravity   = 0.6
	jumpPower = -12.0
	groundLevel = 180.0
)

const (
	spawnTime = 20
	maxItemsOnScreen = 5 
	itemScale       = 0.5
	
	numWorkers      = 3
	workDuration    = 2 * time.Second
)