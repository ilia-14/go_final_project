package server

import (
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
)

// Запускает веб-сервер и отдаёт файлы из папки web
func Start() {
	webDir := "./web"

	port := "7540"
	envPort := os.Getenv("TODO_PORT")
	if envPort != "" {
		port = envPort
	}

	api.Init()

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Println("Сервер запущен на http://localhost:" + port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
