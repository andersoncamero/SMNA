package repositories

import (
	"context"

	"github.com/go/SMNA/internal/domain/entities"
)

type SerialRepository interface {
	Connect(portName string, baudRate int) error
	ReadMessage(ctx context.Context) (*entities.Message, error)
	Close() error
}
