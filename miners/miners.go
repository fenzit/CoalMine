package miners

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

type MinerInfo struct {
	ID         int
	Class      int
	Energy     int
	Price      int
	Finished   bool
	HiredAt    time.Time
	FinishedAt *time.Time
}

type Miners interface {
	Run(ctx context.Context) <-chan int
	Info() MinerInfo
}

var Coal atomic.Int64
var Ctx, CtxCancel = context.WithCancel(context.Background())
var AllMiners = map[int]MinerInfo{}

func NewMiner(class int) (Miners, error) {
	switch class {
	case 1:
		return NewJuniorMiner(), nil
	case 2:
		return NewMiddleMiner(), nil
	case 3:
		return NewSeniorMiner(), nil
	default:
		return nil, errors.New("Bad request")
	}
}

func Run(class int) (MinerInfo, error) {
	miner, err := NewMiner(class)
	if err != nil {
		return MinerInfo{}, err
	}
	if Coal.Load() < int64(miner.Info().Price) {
		return MinerInfo{}, errors.New("Not enough coal")
	}
	Coal.Add(-int64(miner.Info().Price))
	AllMiners[miner.Info().ID] = miner.Info()
	coalCh := miner.Run(Ctx)
	go func() {
		AllMiners[miner.Info().ID] = miner.Info()
	}()
	go func() {
		for v := range coalCh {
			Coal.Add(int64(v))
		}
	}()
	AllMiners[miner.Info().ID] = miner.Info()
	return miner.Info(), nil
}

func GetAllWorkingMiners() map[int]MinerInfo {
	workingMiners := make(map[int]MinerInfo)
	for k, v := range AllMiners {
		if v.Finished {
			workingMiners[k] = v
		}
	}
	return workingMiners
}
func GetAllWorkingMinersByClass(class int) map[int]MinerInfo {
	workingMiners := make(map[int]MinerInfo)
	for k, v := range AllMiners {
		if v.Finished && v.Class == class {
			workingMiners[k] = v
		}
	}
	return workingMiners
}
