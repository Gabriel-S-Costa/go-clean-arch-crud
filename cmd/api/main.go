package main

import (
	"Golang/go_clean_arch/internal/handlers"
	"Golang/go_clean_arch/internal/repositories"
	"Golang/go_clean_arch/internal/usecases"
)

func main() {
	repos := repositories.New()

	useCases := usecases.New(repos)

	h := handlers.New(useCases)

	h.Listen(8080)
}
