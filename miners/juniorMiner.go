package miners

import (
	"context"
	"sync"
	"time"
)

type JuniorMiner struct {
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

var JuniorMiners = make(map[int]JuniorMiner)

func NewJuniorMiner() *JuniorMiner {
	var ID int
	if len(JuniorMiners) == 0 {
		ID = 1
	} else {
		ID = len(JuniorMiners) + 1
	}
	return &JuniorMiner{
		ID:          ID,
		Class:       1,
		Price:       5,
		Energy:      30,
		CoalPerMine: 1,
		SleepTime:   3,
		Finished:    false,
		HiredAt:     time.Now(),
		FinishedAt:  nil,
	}
}

func mineJunior(ctx context.Context, wg *sync.WaitGroup, Ch chan int, miner *JuniorMiner) {
	defer wg.Done()
	JuniorMiners[miner.ID] = *miner
	for i := 1; i <= miner.Energy; miner.Energy-- {
		select {
		case <-ctx.Done():
			return
		default:
			Ch <- miner.CoalPerMine
			JuniorMiners[miner.ID] = *miner
			time.Sleep(time.Duration(miner.SleepTime) * time.Second)
		}
	}
	finishedTime := time.Now()
	miner.Finished = true
	miner.FinishedAt = &finishedTime
	JuniorMiners[miner.ID] = *miner
}

func (m *JuniorMiner) Run(ctx context.Context) <-chan int {
	coalCh := make(chan int)
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go mineJunior(ctx, wg, coalCh, m)
	go func() {
		wg.Wait()
		close(coalCh)
	}()
	return coalCh
}

func (m *JuniorMiner) Info() MinerInfo {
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
