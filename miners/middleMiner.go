package miners

import (
	"context"
	"sync"
	"time"
)

type MiddleMiner struct {
	ID          int
	Class       int
	Price       int
	Energy      int
	CoalPerMine int
	SleepTime   int
	Finished    bool
	HiredAt     time.Time
	FinishedAt  *time.Time
}

var MiddleMiners = make(map[int]MiddleMiner)

func NewMiddleMiner() *MiddleMiner {
	var ID int
	if len(MiddleMiners) == 0 {
		ID = 1
	} else {
		ID = len(MiddleMiners) + 1
	}
	return &MiddleMiner{
		ID:          ID,
		Class:       2,
		Price:       50,
		Energy:      45,
		CoalPerMine: 3,
		SleepTime:   2,
		Finished:    false,
		HiredAt:     time.Now(),
		FinishedAt:  nil,
	}
}

func mineMiddle(ctx context.Context, wg *sync.WaitGroup, Ch chan int, miner *MiddleMiner) {
	defer wg.Done()
	MiddleMiners[miner.ID] = *miner
	for i := 1; i <= miner.Energy; miner.Energy-- {
		select {
		case <-ctx.Done():
			return
		default:
			Ch <- miner.CoalPerMine
			MiddleMiners[miner.ID] = *miner
			time.Sleep(time.Duration(miner.SleepTime) * time.Second)
		}
	}
	finishedTime := time.Now()
	miner.Finished = true
	miner.FinishedAt = &finishedTime
	MiddleMiners[miner.ID] = *miner
}

func (m *MiddleMiner) Run(ctx context.Context) <-chan int {
	coalCh := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go mineMiddle(ctx, wg, coalCh, m)
	go func() {
		wg.Wait()
		close(coalCh)
	}()
	return coalCh
}

func (m *MiddleMiner) Info() MinerInfo {
	return MinerInfo{
		ID:         m.ID,
		Class:      m.Class,
		Energy:     m.Energy,
		Price:      m.Price,
		Finished:   m.Finished,
		HiredAt:    m.HiredAt,
		FinishedAt: m.FinishedAt,
	}
}
