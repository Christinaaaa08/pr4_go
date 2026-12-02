package main

import (
	"fmt"
	"log"
	"net/http"

	"device-registry/internal/handler"
	"device-registry/internal/repository"

	"github.com/go-chi/chi/v5"
)

func main() {
	fmt.Println("=== Мережевий реєстр пристроїв (Device Registry API) ===")

	repo := repository.NewInMemoryDeviceRepository()
	fmt.Println("[СЕРВЕР] Ініціалізація сховища даних (sync.RWMutex: active)")

	r := chi.NewRouter()
	r.Mount("/api/v1/devices", handler.NewDeviceHandler(repo).Routes())
	fmt.Println("[СЕРВЕР] Маршрути Chi змонтовано на префіксі /api/v1/devices")

	fmt.Println("[СЕРВЕР] HTTP-сервер запущено на порту :8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
