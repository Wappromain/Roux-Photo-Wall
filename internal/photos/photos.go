package photos

import (
	"context"
	"errors"
)

// Photo is one image on the wall plus its caption details.
type Photo struct {
	ID           string `json:"id" dynamodbav:"id"`
	Theme        string `json:"theme" dynamodbav:"theme"`
	Photographer string `json:"photographer" dynamodbav:"photographer"`
	Location     string `json:"location" dynamodbav:"location"`
	Caption      string `json:"caption" dynamodbav:"caption"`
	ImageKey     string `json:"imageKey" dynamodbav:"imageKey"` // S3 object key
}

var (
	ErrNotFound      = errors.New("photo not found")
	ErrAlreadyExists = errors.New("photo already exists")
)

// Store is any place photo metadata can live (memory, DynamoDB, ...).
type Store interface {
	List(ctx context.Context, theme string) ([]Photo, error) // "" = all
	Get(ctx context.Context, id string) (Photo, error)
	Create(ctx context.Context, p Photo) error
	Update(ctx context.Context, p Photo) error
	Delete(ctx context.Context, id string) error
}
