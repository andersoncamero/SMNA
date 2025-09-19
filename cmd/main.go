package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/go/SMNA/internal/domain/usecases"
	"github.com/go/SMNA/internal/infrastructure/serial"
)

func main() {
	portName := "/dev/ttyAMA0"
	baudRate := 9600

	serialRepo := serial.NewSerialRepository()
	serialReader := usecases.NewSerialReader(serialRepo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go handleSignals(cancel)

	if err := serialReader.StartReading(ctx, portName, baudRate); err != nil {
		log.Panicf("Error starting serial reader: %v", err)
	}
}

func handleSignals(cancel context.CancelFunc) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
	cancel()
	log.Println("Received interrupt signal, shutting down...")
}
