package save

import (
	"books-api/internal/models"
	"books-api/pkg/logger/sl"
	"context"
	"errors"
	"log/slog"
	"net/http"

	"books-api/internal/storage"

	inmemorycache "github.com/Svetlov-al/in-memory-cache"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type BookCreator interface {
	CreateBook(ctx context.Context, book *models.Book) error
}

type Request struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

type Response struct {
	Book *models.Book `json:"book,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func New(logger *slog.Logger, bookCreator BookCreator, cache inmemorycache.Cache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.book.save.New"

		logger = logger.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		if err := render.DecodeJSON(r.Body, &req); err != nil {
			logger.Error("failed to decode request", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, ErrorResponse{Error: "invalid request body"})
			return
		}

		if req.Title == "" {
			logger.Info("title is empty")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, ErrorResponse{Error: "title is required"})
			return
		}

		if req.Author == "" {
			logger.Info("author is empty")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, ErrorResponse{Error: "author is required"})
			return
		}

		book := &models.Book{
			ID:     "",
			Title:  req.Title,
			Author: req.Author,
			Year:   req.Year,
		}

		err := bookCreator.CreateBook(r.Context(), book)
		if err != nil {
			switch {
			case errors.Is(err, storage.ErrBookAlreadyExists):
				logger.Info("book already exists", slog.String("title", req.Title))
				render.Status(r, http.StatusConflict)
				render.JSON(w, r, ErrorResponse{Error: "book already exists"})
			default:
				logger.Error("failed to create book", sl.Err(err))
				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, ErrorResponse{Error: "failed to create book"})
			}
			return
		}

		// Инвалидируем кеш списка (и потенциального объекта по ID)
		_ = cache.Delete("books:all")
		if book.ID != "" {
			_ = cache.Delete("book:" + book.ID)
		}

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, Response{Book: book})
	}
}
