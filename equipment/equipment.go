package equipment

import (
	"coalMine/company"
	"coalMine/miners"
)

type Equipment struct {
	Pick    bool
	Vent    bool
	Trolley bool
}

func NewEquipment() *Equipment {
	return &Equipment{
		Pick:    false,
		Vent:    false,
		Trolley: false,
	}
}

func (e *Equipment) BuyPick() bool {
	if e.Pick != true && miners.Coal.Load() >= 3000 {
		e.Pick = true
		miners.Coal.Add(-3000)
		return true
	} else {
		return false
	}
}
func (e *Equipment) BuyVent() bool {
	if e.Vent != true && miners.Coal.Load() >= 15000 {
		e.Vent = true
		miners.Coal.Add(-15000)
		return true
	} else {
		return false
	}
}
func (e *Equipment) BuyTrolley() bool {
	if e.Trolley != true && miners.Coal.Load() >= 50000 {
		e.Trolley = true
		miners.Coal.Add(-50000)
		return true
	} else {
		return false
	}
}

func (e *Equipment) Check() bool {
	if e.Pick == true && e.Trolley == true && e.Vent == true {
		return true
	} else {
		return false
	}
}

func (e Equipment) Info() Equipment {
	return e
}
