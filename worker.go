package main

import (
	"context"
	"log"
	"sync"
	"time"
)

func worker(ctx context.Context, wg *sync.WaitGroup, id int, jobs <-chan int, results chan<- int) {
	defer wg.Done()
	log.Printf("Worker %d iniciando...\n", id)

	for {
		select {
		case jobValue, ok := <-jobs:
			if !ok {
				return
			}

			// trabajo 
			log.Printf("Worker %d: inicio trabajo \n", id)
			time.Sleep(workDuration)
			log.Printf("Worker %d: termino trabajo \n", id)

			
			results <- jobValue

		case <-ctx.Done():

			log.Printf("Worker %d terminando.\n", id)
			return
		}
	}
}