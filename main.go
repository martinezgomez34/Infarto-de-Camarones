package main

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/images"
)

func main() {
	rngSource := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(rngSource)

	jobs := make(chan int, 100)
	results := make(chan int, 100)


	ctx, cancel := context.WithCancel(context.Background())

	wg := &sync.WaitGroup{}


	log.Printf("Iniciando %d workers...\n", numWorkers)
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, wg, i, jobs, results)
	}

	// carga de assets
	imgRunner, _, err := image.Decode(bytes.NewReader(images.Runner_png))
	if err != nil {
		log.Fatal(err)
	}
	runnerImage = ebiten.NewImageFromImage(imgRunner)

	imgItem, _, err := image.Decode(bytes.NewReader(images.Ebiten_png))
	if err != nil {
		log.Fatal(err)
	}
	itemImage = ebiten.NewImageFromImage(imgItem)

	origItemW := float64(itemImage.Bounds().Dx())
	origItemH := float64(itemImage.Bounds().Dy())
	itemW := origItemW * itemScale
	itemH := origItemH * itemScale


	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Camarones empanizados")

	game := &Game{
		x:             screenWidth / 2,
		y:             groundLevel,
		isOnGround:    true,
		isFacingRight: true,
		isAlive:       true,
		
		itemWidth:     itemW,
		itemHeight:    itemH,
		rng:           rng,
		
		jobs:          jobs,
		results:       results,

		items: make([]*Item, 0, maxItemsOnScreen),
	}

	// ejecucion y cierre limpio
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}

	log.Println("exit")
	cancel()  
	close(jobs) 
	wg.Wait()  
	log.Println("los workers terminaron")
}