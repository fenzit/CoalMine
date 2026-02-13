package company

import (
	"coalMine/miners"
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var Coal atomic.Int64

func StartGame() {
	juniorContext, _ := context.WithCancel(context.Background())
	juniorMiner := miners.NewJuniorMiner()
	go func() {
		for {
			Coal.Add(1)
			time.Sleep(1 * time.Second)
		}
	}()
	go func() {
		for {
			fmt.Println(miners.JuniorMiners)
			time.Sleep(1 * time.Second)
		}
	}()
	coalCh := juniorMiner.Run(juniorContext)
	go func() {
		for {
			fmt.Println(Coal.Load())
			time.Sleep(1 * time.Second)
		}
	}()
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range coalCh {
			Coal.Add(int64(v))
		}
	}()
	wg.Wait()
}
