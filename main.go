package main

import (
	"coalMine/api"
	"coalMine/company"
	"log"
)

func main() {
	company.StartGame()
	if err := api.StartServer(); err != nil {
		log.Fatal(err)
		return
	}
}
