package get

import (
	"books-api/internal/models"
	"books-api/pkg/logger/sl"
	"context"
	"errors"
	"log/slog"
	"net/http"

	"books-api/internal/storage"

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

func New(logger *slog.Logger, bookGetter BookGetter) http.HandlerFunc {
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

		render.Status(r, http.StatusOK)
		render.JSON(w, r, Response{Book: book})
	}
}
