package company

import (
	"coalMine/equipment"
	"coalMine/miners"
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
var Equipment = equipment.NewEquipment()

func StartGame() {
	go func() {
		for {
			miners.Coal.Add(1)
			time.Sleep(1 * time.Second)
		}
	}()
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
