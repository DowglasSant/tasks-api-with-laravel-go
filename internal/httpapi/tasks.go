package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"app/internal/tasks"

	"go.laravel.com/web"
)

type Handler struct {
	service *tasks.Service
}

func NewHandler(service *tasks.Service) *Handler {
	return &Handler{service: service}
}

type taskInput struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func (h *Handler) Index(r *web.Request) *web.Response {
	tasks, err := h.service.List(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tasks)
}

func (h *Handler) Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	task, err := h.service.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(task)
}

func (h *Handler) Store(r *web.Request) *web.Response {
	input, invalid := readInput(r)
	if invalid != nil {
		return invalid
	}

	task, err := h.service.Create(r, input.Title, input.Done)
	if err != nil {
		return writeError(err)
	}

	return web.Created(task)
}

func (h *Handler) Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	input, invalid := readInput(r)
	if invalid != nil {
		return invalid
	}

	task, err := h.service.Update(r, id, input.Title, input.Done)
	if err != nil {
		return writeError(err)
	}

	return web.JSON(task)
}

func (h *Handler) Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	if err := h.service.Delete(r, id); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func readInput(r *web.Request) (taskInput, *web.Response) {
	var input taskInput
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4096))
	if err := decoder.Decode(&input); err != nil {
		return input, web.JSON(map[string]string{"message": "Envie um objeto JSON válido."}).WithStatus(http.StatusBadRequest)
	}

	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return input, web.JSON(map[string]string{"message": "Envie um único objeto JSON de até 4 KiB."}).WithStatus(http.StatusBadRequest)
	}

	return input, nil
}

func writeError(err error) *web.Response {
	if errors.Is(err, tasks.ErrInvalidTitle) {
		return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.Fail(err)
}
