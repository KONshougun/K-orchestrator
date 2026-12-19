package main

import (
	"log"
	"orchestrator/orchestrator"

	"github.com/joho/godotenv"
)

func loadEnv() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Errore caricamento .env:", err)
	}
}

func main() {
	loadEnv()

	orche, err := orchestrator.NewOrchestrator(2)
	if err != nil {
		log.Fatal(err)
	}
	orche.Start()
}
