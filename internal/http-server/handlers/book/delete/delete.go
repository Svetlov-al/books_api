package delete

import (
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

type BookDeleter interface {
	DeleteBook(ctx context.Context, id string) error
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type Response struct {
	Message string `json:"message"`
}

func New(logger *slog.Logger, bookDeleter BookDeleter, cache inmemorycache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.book.delete.New"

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

		err := bookDeleter.DeleteBook(r.Context(), id)
		if err != nil {
			switch {
			case errors.Is(err, storage.ErrBookNotFound):
				logger.Info("book not found", slog.String("id", id))
				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, ErrorResponse{Error: "book not found"})
			default:
				logger.Error("failed to delete book", sl.Err(err))
				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, ErrorResponse{Error: "failed to delete book"})
			}
			return
		}

		// Инвалидируем кеш после удаления
		cacheKey := "book:" + id
		if err := cache.Delete(cacheKey); err != nil {
			logger.Warn("failed to delete cache", sl.Err(err), slog.String("key", cacheKey))
		}
		_ = cache.Delete("books:all")

		render.Status(r, http.StatusOK)
		render.JSON(w, r, Response{Message: "book deleted successfully"})
	}
}
