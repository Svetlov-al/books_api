package getlist

import (
	"books-api/internal/models"
	"books-api/pkg/logger/sl"
	"context"
	"log/slog"
	"net/http"
	"time"

	inmemorycache "github.com/Svetlov-al/in-memory-cache"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type BookLister interface {
	ListBooks(ctx context.Context) ([]*models.Book, error)
}

type Response struct {
	Books []*models.Book `json:"books"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func New(logger *slog.Logger, bookLister BookLister, cache inmemorycache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.book.getlist.New"

		logger = logger.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		const cacheKey = "books:all"
		if cachedValue, err := cache.Get(cacheKey); err == nil {
			if cachedBooks, ok := cachedValue.([]*models.Book); ok {
				render.Status(r, http.StatusOK)
				render.JSON(w, r, Response{Books: cachedBooks})
				return
			}
		}

		books, err := bookLister.ListBooks(r.Context())
		if err != nil {
			logger.Error("failed to list books", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, ErrorResponse{Error: "failed to list books"})
			return
		}

		if err := cache.Set(cacheKey, books, 5*time.Minute); err != nil {
			logger.Warn("failed to set cache", sl.Err(err))
		}

		render.Status(r, http.StatusOK)
		render.JSON(w, r, Response{Books: books})
	}
}
