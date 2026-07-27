package main

import (
	"fmt"
	"net/http"
	"os"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
)

func main() {
	dbFile := "scheduler.db"
	if envDBFile := os.Getenv("TODO_DBFILE"); envDBFile != "" {
		dbFile = envDBFile
	}
	err := db.Init(dbFile)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	webDir := "./web"
	port := "7540"
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	fmt.Printf("Listening on :%s\n", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		panic(err)
	}
}
