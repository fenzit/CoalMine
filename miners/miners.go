package miners

import "time"

type Miner struct {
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
