package serial

import (
	"context"
	"time"

	"go.bug.st/serial"

	"github.com/go/SMNA/internal/domain/entities"
)

type SerialRepositoryImpl struct {
	port   serial.Port
	buffer []byte
}

func NewSerialRepository() *SerialRepositoryImpl {
	return &SerialRepositoryImpl{
		buffer: make([]byte, 128),
	}
}

func (sri *SerialRepositoryImpl) Connect(portName string, baudRate int) error {
	mode := &serial.Mode{BaudRate: baudRate}
	port, err := serial.Open(portName, mode)
	if err != nil {
		return err
	}
	sri.port = port
	return nil
}

func (sri *SerialRepositoryImpl) ReadMessage(ctx context.Context) (*entities.Message, error) {
	n, err := sri.port.Read(sri.buffer)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return &entities.Message{
			Date:      string(sri.buffer[:n]),
			Timestamp: time.Now().Unix(),
		}, nil
	}
	return nil, nil
}

func (sri *SerialRepositoryImpl) Close() error {
	if sri.port != nil {
		return sri.port.Close()
	}
	return nil
}
