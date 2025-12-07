package main

import (
	"final_project/pkg/db"
	"final_project/pkg/server"
	"log"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatalf("db init failed: %v", err)
	}
	defer db.DB.Close()

	//Запускаем сервер
	server.Start()
}
