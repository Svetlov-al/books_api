package update

import (
	"books-api/internal/models"
	"books-api/pkg/logger/sl"
	"context"
	"errors"
	"log/slog"
	"net/http"

	"books-api/internal/storage"

	inmemorycache "github.com/Svetlov-al/in-memory-cache"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type BookUpdater interface {
	UpdateBook(ctx context.Context, id string, book *models.Book) error
}

type Request struct {
	Title  string `json:"title,omitempty"`
	Author string `json:"author,omitempty"`
	Year   int    `json:"year,omitempty"`
}

type Response struct {
	Book *models.Book `json:"book,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func New(logger *slog.Logger, bookUpdater BookUpdater, cache inmemorycache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.book.update.New"

		logger = logger.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		id := chi.URLParam(r, "id")
		if id == "" {
			logger.Info("id is empty")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, ErrorResponse{Error: "id is required"})
			return
		}

		var req Request
		if err := render.DecodeJSON(r.Body, &req); err != nil {
			logger.Error("failed to decode request", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, ErrorResponse{Error: "invalid request body"})
			return
		}

		book := &models.Book{
			ID:     id,
			Title:  req.Title,
			Author: req.Author,
			Year:   req.Year,
		}

		err := bookUpdater.UpdateBook(r.Context(), id, book)
		if err != nil {
			switch {
			case errors.Is(err, storage.ErrBookNotFound):
				logger.Info("book not found", slog.String("id", id))
				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, ErrorResponse{Error: "book not found"})
			default:
				logger.Error("failed to update book", sl.Err(err))
				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, ErrorResponse{Error: "failed to update book"})
			}
			return
		}

		// Инвалидируем кеш после обновления
		cacheKey := "book:" + id
		if err := cache.Delete(cacheKey); err != nil {
			logger.Warn("failed to delete cache", sl.Err(err), slog.String("key", cacheKey))
		}
		_ = cache.Delete("books:all")

		render.Status(r, http.StatusOK)
		render.JSON(w, r, Response{Book: book})
	}
}
