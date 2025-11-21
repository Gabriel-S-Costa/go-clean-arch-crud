package handlers

import (
	"Golang/go_clean_arch/internal/usecases"
	"fmt"
	"log/slog"
	"net/http"
)

type Handlers struct {
	useCases *usecases.UseCases
}

func New(useCases *usecases.UseCases) *Handlers {
	return &Handlers{useCases: useCases}
}

func (h Handlers) Listen(port int) error {
	h.registerUserEndpoints()

	slog.Info("listening on", "port", port)

	p := fmt.Sprintf(":%v", port)
	return http.ListenAndServe(p, nil)
}
