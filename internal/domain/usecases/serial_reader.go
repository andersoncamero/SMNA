package usecases

import (
	"context"

	"github.com/go/SMNA/internal/domain/entities"
	"github.com/go/SMNA/internal/domain/repositories"
)

type SerialReader struct {
	repo repositories.SerialRepository
}

func NewSerialReader(repo repositories.SerialRepository) *SerialReader {
	return &SerialReader{repo: repo}
}

func (sr *SerialReader) StartReading(ctx context.Context, portName string, baude int) error {
	if err := sr.repo.Connect(portName, baude); err != nil {
		return err
	}
	defer sr.repo.Close()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := sr.repo.ReadMessage(ctx)
			if err != nil {
				return err
			}
			if msg != nil {
				sr.processMessage(msg)
			}
		}
	}
}

func (sr *SerialReader) processMessage(msg *entities.Message) {
	println("Received message:", msg.Date)
}
