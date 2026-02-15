package api

import (
	"coalMine/company"
	"coalMine/miners"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

func HandleHireMiner(w http.ResponseWriter, r *http.Request) {
	class := r.URL.Query().Get("class")
	classInt, err := strconv.Atoi(class)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	minerInfo, err := miners.Run(classInt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	minerInfoJson, err := json.MarshalIndent(minerInfo, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(minerInfoJson); err != nil {
		log.Fatal(err)
		return
	}
}

func HandleGetMiners(w http.ResponseWriter, r *http.Request) {
	class := r.URL.Query().Get("class")
	var filteredMiners map[int]miners.MinerInfo
	if class == "" {
		filteredMiners = miners.GetAllWorkingMiners()
	} else {
		classInt, err := strconv.Atoi(class)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		filteredMiners = miners.GetAllWorkingMinersByClass(classInt)
	}
	minersJson, err := json.MarshalIndent(filteredMiners, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(minersJson); err != nil {
		log.Fatal(err)
		return
	}
}

func HandleGetPrices(w http.ResponseWriter, r *http.Request) {
	prices := company.Prices()
	pricesJson, err := json.MarshalIndent(prices, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(pricesJson); err != nil {
		log.Fatal(err)
		return
	}
}

func HandleBuyEquipment(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	switch name {
	case "pick":
		ok := company.Equipment.BuyPick()
		if ok {
			log.Println("bought pick")
		}
	case "vent":
		company.Equipment.BuyVent()
	case "trolley":
		company.Equipment.BuyTrolley()
	default:
		http.Error(w, errors.New("name url query not found").Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func HandleInfoEquipment(w http.ResponseWriter, r *http.Request) {
	equipmentInfo := company.Equipment.Info()
	equipmentInfoJson, err := json.MarshalIndent(equipmentInfo, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(equipmentInfoJson); err != nil {
		log.Fatal(err)
		return
	}
}

func HandleInfo(w http.ResponseWriter, r *http.Request) {
	info := company.Info()
	infoJson, err := json.MarshalIndent(info, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(infoJson); err != nil {
		log.Fatal(err)
		return
	}
}

func HandleCheck(w http.ResponseWriter, r *http.Request) {
	finished := company.Equipment.Check()
	if finished {
		w.WriteHeader(http.StatusOK)
		company.EndGame()
		if _, err := w.Write([]byte("Congratulations you finished our game!")); err != nil {
			log.Fatal(err)
			return
		}
	}
	equipmentInfo := company.Equipment.Info()
	equipmentInfoJson, err := json.MarshalIndent(equipmentInfo, "", "    ")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(equipmentInfoJson); err != nil {
		log.Fatal(err)
	}
}

func HandleEndGame(w http.ResponseWriter, r *http.Request) {
	company.EndGame()
}
