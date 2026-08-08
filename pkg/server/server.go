package server

import (
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
)

func Start() error {
	webDir := "web"

	api.Init(os.Getenv("TODO_PASSWORD"))

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	log.Println("server started on http://localhost:" + port)

	return http.ListenAndServe(":"+port, nil)
}
