package get

import (
	"books-api/internal/models"
	"books-api/pkg/logger/sl"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"books-api/internal/storage"

	inmemorycache "github.com/Svetlov-al/in-memory-cache"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type BookGetter interface {
	GetBook(ctx context.Context, id string) (*models.Book, error)
}

type Response struct {
	Book *models.Book `json:"book,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func New(logger *slog.Logger, bookGetter BookGetter, cache inmemorycache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.book.get.New"

		logger = logger.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)
		id := chi.URLParam(r, "id")
		if id == "" {
			logger.Info("id is empty")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, ErrorResponse{Error: "id is empty"})
			return
		}

		// Проверяем кеш
		cacheKey := "book:" + id
		if cachedValue, err := cache.Get(cacheKey); err == nil {
			if cachedBook, ok := cachedValue.(*models.Book); ok {
				logger.Debug("book found in cache", slog.String("id", id))
				render.Status(r, http.StatusOK)
				render.JSON(w, r, Response{Book: cachedBook})
				return
			}
		}

		// Если нет в кеше, идем в БД
		book, err := bookGetter.GetBook(r.Context(), id)
		if err != nil {
			switch {
			case errors.Is(err, storage.ErrBookNotFound):
				logger.Info("book not found", slog.String("id", id))
				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, ErrorResponse{Error: "book not found"})
			default:
				logger.Error("failed to get book", sl.Err(err))
				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, ErrorResponse{Error: "failed to get book"})
			}
			return
		}

		// Сохраняем в кеш на 5 минут
		if err := cache.Set(cacheKey, book, 5*time.Minute); err != nil {
			logger.Warn("failed to set cache", sl.Err(err))
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, Response{Book: book})
	}
}
