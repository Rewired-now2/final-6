package main

import (
	"Final-6/final-6/internal/server"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "СЕРВЕР: ", log.LstdFlags)

	srv := server.New(logger)

	logger.Println("Запуск сервера на порту 8080...")

	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal("Ошибка сервера: ", err)
	}
}
