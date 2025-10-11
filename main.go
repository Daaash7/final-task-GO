package main

import (
	"log"

	"final-task-GO/pkg/db"
	"final-task-GO/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}

	defer func() {
		if db.DB != nil {
			_ = db.DB.Close()
		}
	}()

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
