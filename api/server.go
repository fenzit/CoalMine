package api

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

func StartServer() error {
	router := mux.NewRouter()
	router.Path("/miners").Methods("POST").HandlerFunc(HandleHireMiner)
	router.Path("/miners").Methods("GET").HandlerFunc(HandleGetMiners)
	router.Path("/equipments").Methods("POST").HandlerFunc(HandleBuyEquipment)
	router.Path("/equipments/check").Methods("GET").HandlerFunc(HandleCheck)
	router.Path("/info/equipments").Methods("GET").HandlerFunc(HandleInfoEquipment)
	router.Path("/info/prices").Methods("GET").HandlerFunc(HandleGetPrices)
	router.Path("/info").Methods("GET").HandlerFunc(HandleInfo)
	router.Path("/endgame").Methods("POST").HandlerFunc(HandleEndGame)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	return nil
}
