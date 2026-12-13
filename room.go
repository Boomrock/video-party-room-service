package main

import (
	"log"
	"net/http"
	"os"
	"room/database"
	"room/handlers/room"
	"room/handlers/user"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

// 1. Создание комнаты
// 2. Закачка на сервер
// 3. Синхронизация видео

func main() {
	sqllite, err := database.New("./sqlite.db")
	if err != nil {
		log.Fatalf("база данных не открылась: %v", err)
	}
	err = sqllite.CreateTable()
	if err != nil {
		log.Fatalf("база данных не создалась: %v", err)
	}

	router := chi.NewRouter()
	router.Use(middleware.Recoverer)                 // Восстановление после паники
	router.Use(middleware.Timeout(30 * time.Second)) // Таймаут на обработку

	router.Route("/room", func(r chi.Router) {
		r.Get("/", room.GetRoom(sqllite))
		r.Get("/create", room.CreateRoom(sqllite))
		r.Get("/setVideo", room.SetVideo(sqllite))
		r.Get("/ws", room.VideoController())
	})
	router.Route("/user", func(r chi.Router) {
		r.Get("/create", user.CreateUser(sqllite))
		r.Get("/delete", user.DeleteUser(sqllite))
	})

	address := os.Getenv("PARTY_VIDEO_LISTEN_ADDR")
	if address == "" {
		address = ":3000"
	}
	log.Printf("Сервис комнат слушает %s", address)
	log.Fatal(http.ListenAndServe(address, router))
}
