package company

import (
	"coalMine/miners"
	"fmt"
	"log"
	"sync"
	"time"
)

type GameInfo struct {
	Coal        int64
	MinersHired int
}

type Price struct {
	JuniorPrice  int
	MiddlePrice  int
	SeniorPrice  int
	PickPrice    int
	VentPrice    int
	TrolleyPrice int
}

var GameEnded = false

func StartGame() {
	go func() {
		for {
			miners.Coal.Add(1)
			time.Sleep(1 * time.Second)
		}
	}()
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := miners.Run(3); err != nil {
			log.Println(err)
		}
	}()
	wg.Wait()
	for !GameEnded {
	}
}

func EndGame() {
	miners.CtxCancel()
	GameEnded = true
}

func Info() GameInfo {
	return GameInfo{
		Coal:        miners.Coal.Load(),
		MinersHired: len(miners.AllMiners),
	}
}

func Prices() Price {
	return Price{
		JuniorPrice:  5,
		MiddlePrice:  50,
		SeniorPrice:  450,
		PickPrice:    3000,
		VentPrice:    15000,
		TrolleyPrice: 50000,
	}
}
