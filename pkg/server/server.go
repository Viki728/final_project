package server

import (
	"final_project/pkg/api"
	"fmt"
	"net/http"
)

func Start() {

	//Регистрируем API обработчики
	api.Init()

	webDir := "./web"
	//Создаем файловый сервер
	fs := http.FileServer(http.Dir(webDir))

	//Регистируем маршруты
	http.Handle("/", fs)

	err := http.ListenAndServe(":7540", nil)
	if err != nil {
		fmt.Println(err)
	}
}
