package main

import (
	"github.com/sirupsen/logrus"
	"middleware/consumer-alerter/internal/services"
	"os"
	"os/signal"
)

func main() {
	logrus.Info("Starting Alerter Consumer...")

	err := services.InitNats()
	if err != nil {
		logrus.Fatalf("Failed to initialize NATS: %s", err.Error())
	}
	logrus.Info("NATS initialized")

	err = services.SubscribeToModifications()
	if err != nil {
		logrus.Fatalf("Failed to subscribe to modifications: %s", err.Error())
	}
	logrus.Info("Subscribed to EVENTS.modified - waiting for notifications...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	logrus.Info("Shutting down alerter...")
}
