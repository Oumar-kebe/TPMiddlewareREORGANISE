package main

import (
	"github.com/sirupsen/logrus"
	"middleware/consumer-timetable/internal/helpers"
	"middleware/consumer-timetable/internal/services"
	"os"
	"os/signal"
)

func main() {
	logrus.Info("Starting Timetable Consumer...")

	err := helpers.InitDB()
	if err != nil {
		logrus.Fatalf("Failed to initialize database: %s", err.Error())
	}
	logrus.Info("Database initialized")

	err = services.InitNats()
	if err != nil {
		logrus.Fatalf("Failed to initialize NATS: %s", err.Error())
	}
	logrus.Info("NATS initialized")

	err = services.SubscribeToEvents()
	if err != nil {
		logrus.Fatalf("Failed to subscribe to events: %s", err.Error())
	}
	logrus.Info("Subscribed to EVENTS.fetched - waiting for messages...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	logrus.Info("Shutting down consumer...")
}
