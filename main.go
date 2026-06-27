package main

import (
	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
	"log"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.CloseDB()

	err = server.Start()
	if err != nil {
		log.Fatal(err)
	}
}
