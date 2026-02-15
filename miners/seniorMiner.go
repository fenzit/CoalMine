package miners

import (
	"context"
	"sync"
	"time"
)

type SeniorMiner struct {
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

var SeniorMiners = make(map[int]SeniorMiner)

func NewSeniorMiner() *SeniorMiner {
	var ID int
	if len(SeniorMiners) == 0 {
		ID = 1
	} else {
		ID = len(SeniorMiners) + 1
	}
	return &SeniorMiner{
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

func mineSenior(ctx context.Context, wg *sync.WaitGroup, Ch chan int, miner *SeniorMiner) {
	defer wg.Done()
	SeniorMiners[miner.ID] = *miner
	for i := 1; i <= miner.Energy; miner.Energy-- {
		select {
		case <-ctx.Done():
			return
		default:
			Ch <- miner.CoalPerMine
			SeniorMiners[miner.ID] = *miner
			time.Sleep(time.Duration(miner.SleepTime) * time.Second)
		}
	}
	finishedTime := time.Now()
	miner.Finished = true
	miner.FinishedAt = &finishedTime
	SeniorMiners[miner.ID] = *miner
}

func (m *SeniorMiner) Run(ctx context.Context) <-chan int {
	coalCh := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go mineSenior(ctx, wg, coalCh, m)
	go func() {
		wg.Wait()
		close(coalCh)
	}()
	return coalCh
}

func (m *SeniorMiner) Info() MinerInfo {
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
