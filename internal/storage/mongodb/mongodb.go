package mongodb

import (
	"context"
	"log"

	"books-api/internal/config"
	"books-api/internal/models"
	"books-api/internal/storage"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Storage struct {
	db  *mongo.Database
	cfg *config.Config
}

func NewStorage(cfg *config.Config) *Storage {
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(cfg.Storage.MongoDB.URL))
	if err != nil {
		log.Fatal(err)
	}
	return &Storage{db: client.Database(cfg.Storage.MongoDB.Database), cfg: cfg}
}

func (s *Storage) GetBook(ctx context.Context, id string) (*models.Book, error) {
	book := &models.Book{}
	err := s.db.Collection(s.cfg.Storage.MongoDB.Collection).FindOne(ctx, bson.M{"_id": id}).Decode(book)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, storage.ErrBookNotFound
		}
		return nil, err
	}
	return book, nil
}

func (s *Storage) CreateBook(ctx context.Context, book *models.Book) error {
	result, err := s.db.Collection(s.cfg.Storage.MongoDB.Collection).InsertOne(ctx, book)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return storage.ErrBookAlreadyExists
		}
		return err
	}

	if oid, ok := result.InsertedID.(string); ok {
		book.ID = oid
	} else if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		book.ID = oid.Hex()
	}
	return nil
}

func (s *Storage) UpdateBook(ctx context.Context, id string, book *models.Book) error {
	result, err := s.db.Collection(s.cfg.Storage.MongoDB.Collection).UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": book})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return storage.ErrBookNotFound
	}
	return nil
}

func (s *Storage) DeleteBook(ctx context.Context, id string) error {
	result, err := s.db.Collection(s.cfg.Storage.MongoDB.Collection).DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return storage.ErrBookNotFound
	}
	return nil
}

func (s *Storage) ListBooks(ctx context.Context) ([]*models.Book, error) {
	cur, err := s.db.Collection(s.cfg.Storage.MongoDB.Collection).Find(ctx, bson.D{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var books []*models.Book
	if err := cur.All(ctx, &books); err != nil {
		return nil, err
	}
	return books, nil
}
