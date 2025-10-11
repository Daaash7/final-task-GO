package server

import (
	"fmt"
	"net/http"
	"os"

	"final-task-GO/pkg/api"
)

func Start() error {
	api.Init()

	webDir := "./web"

	port := "7540"
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		port = envPort
	}

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	fmt.Printf("Server is running on http://localhost:%s/\n", port)
	return http.ListenAndServe(":"+port, nil)
}
