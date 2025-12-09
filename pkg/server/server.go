package server

import (
	"fmt"
	"net/http"

	"final_project/pkg/api"
)

func Start() {
	// Регистрируем API обработчики
	api.Init()

	webDir := "./web"
	// Создаем файловый сервер
	fs := http.FileServer(http.Dir(webDir))

	// Регистируем маршруты
	http.Handle("/", fs)

	port := "7540"
	// Печатаем порт перед запуском
	fmt.Printf("Server starting on port %s\n", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println(err)
	}
}
