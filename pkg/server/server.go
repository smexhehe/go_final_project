package server

import (
	"go_final_project/pkg/api"
	"log"
	"net/http"
	"os"
)

func Start() error {
	webDir := "web"

	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	log.Println("server started on http://localhost:" + port)

	return http.ListenAndServe(":"+port, nil)
}
