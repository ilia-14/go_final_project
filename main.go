package main

import (
	"log"
	"os"

	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

func main() {
	dbfile := "scheduler.db"
	if v := os.Getenv("TODO_DBFILE"); v != "" {
		dbfile = v
	}

	if err := db.Init(dbfile); err != nil {
		log.Fatal("db init error: ", err)
	}

	server.Start()
}
