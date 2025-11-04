package main

import (
	"fmt"
	"image"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Item struct {
	x, y      float64
	isVisible bool
}


type Game struct {
	count int

	// jugador
	x             float64
	y             float64
	vy            float64
	isOnGround    bool
	isRunning     bool
	isFacingRight bool
	isAlive       bool

	// items
	items      []*Item
	itemWidth  float64 
	itemHeight float64
	spawnTimer int 
	rng        *rand.Rand


	score        int
	pendingScore int

	jobs         chan<- int
	results      <-chan int
}

func (g *Game) addNewItem() {
	item := &Item{
		x: g.rng.Float64() * (screenWidth - g.itemWidth),
		y:         groundLevel - g.itemHeight,
		isVisible: true,
	}
	g.items = append(g.items, item)
}


func (g *Game) Update() error {

	if !g.isAlive {
		return nil
	}
	
	g.isRunning = false
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.x += speed
		g.isRunning = true
		g.isFacingRight = true
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.x -= speed
		g.isRunning = true
		g.isFacingRight = false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) && g.isOnGround {
		g.vy = jumpPower
		g.isOnGround = false
	}
	g.vy += gravity
	g.y += g.vy
	if g.y >= groundLevel {
		g.y = groundLevel
		g.vy = 0
		g.isOnGround = true
	}
	if g.isRunning {
		g.count++
	}

	// spawning 

	g.spawnTimer++
	if g.spawnTimer >= spawnTime && len(g.items) < maxItemsOnScreen {
		g.spawnTimer = 0
		g.addNewItem()
	}

	// logica de Colision Producer
	
	// Bucle 1: Chequear colisiones y enviar trabajos
	playerLeft := g.x - (frameWidth / 2)
	playerRight := g.x + (frameWidth / 2)
	playerTop := g.y - (frameHeight / 2)
	playerBottom := g.y + (frameHeight / 2)

	for _, item := range g.items {

		if !item.isVisible {
			continue
		}

		itemLeft := item.x
		itemRight := item.x + g.itemWidth
		itemTop := item.y
		itemBottom := item.y + g.itemHeight

		// Chequeo de colision
		if playerRight > itemLeft &&
			playerLeft < itemRight &&
			playerBottom > itemTop &&
			playerTop < itemBottom {

			// Colision intentar enviar el trabajo 
			select {
			case g.jobs <- 1:
				g.pendingScore++
				item.isVisible = false // Marcar para eliminar
			default:
				//
			}
		}
	}

	// Bucle 2: Limpieza
	remainingItems := g.items[:0] 
	for _, item := range g.items {
		if item.isVisible {
			remainingItems = append(remainingItems, item)
		}
	}
	g.items = remainingItems 

	// consumer
Loop:
	for {
		select {
		case scoreToAdd := <-g.results:
			g.score += scoreToAdd
			g.pendingScore--

			if g.score >= 50 {
				g.isAlive = false
				log.Println("¡GAME OVER! Infarto por exceso de camarones.")
				break Loop
			}
		default:
			break Loop
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	
	// dibujar jugador

	var i int
	if !g.isAlive {
		// Muerto: frame de salto/caída
		i = 3
	} else {
		// Vivo: animación normal
		if !g.isOnGround {
			i = 3 // Saltando
		} else if g.isRunning {
			i = (g.count / 5) % frameCount // Corriendo
		} else {
			i = 0 // Parado
		}
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(frameWidth)/2, -float64(frameHeight)/2)
	
	if !g.isFacingRight {
		op.GeoM.Scale(-1, 1)
	}
	
	op.GeoM.Translate(g.x, g.y)

	sx, sy := frameOX+i*frameWidth, frameOY
	subImg := runnerImage.SubImage(image.Rect(sx, sy, sx+frameWidth, sy+frameHeight)).(*ebiten.Image)
	screen.DrawImage(subImg, op)

	// dibujar items
	for _, item := range g.items {
		opItem := &ebiten.DrawImageOptions{}
		opItem.GeoM.Scale(itemScale, itemScale)
		opItem.GeoM.Translate(item.x, item.y)
		screen.DrawImage(itemImage, opItem)
	}

	// dibujar hub
	scoreText := fmt.Sprintf("Score: %d", g.score)
	ebitenutil.DebugPrint(screen, scoreText)
	pendingText := fmt.Sprintf("Camarones deborando: %d", g.pendingScore)
	ebitenutil.DebugPrintAt(screen, pendingText, 0, 15)
	jobQueueText := fmt.Sprintf("Camarones en tu bolsa: %d", len(g.jobs))
	ebitenutil.DebugPrintAt(screen, jobQueueText, 0, 30)

	if !g.isAlive {
		ebitenutil.DebugPrintAt(screen, "¡GAME OVER!", screenWidth/2-40, screenHeight/2-10)
		ebitenutil.DebugPrintAt(screen, "(Infarto fulminante)", screenWidth/2-60, screenHeight/2+5)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}