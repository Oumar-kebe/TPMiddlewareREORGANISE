package main

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/zhashkevych/scheduler"
	"middleware/scheduler/internal/helpers"
	"middleware/scheduler/internal/services"
	"os"
	"os/signal"
	"time"
)

func main() {
	logrus.Info("Starting Scheduler...")

	err := services.InitNats()
	if err != nil {
		logrus.Fatalf("Failed to initialize NATS: %s", err.Error())
	}
	logrus.Info("NATS initialized successfully")

	ctx := context.Background()
	sc := scheduler.NewScheduler()

	sc.Add(ctx, fetchAndPublishEvents, time.Minute*5)
	logrus.Info("Scheduler started, will run every 5 minutes")

	fetchAndPublishEvents(ctx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	logrus.Info("Shutting down scheduler...")
	sc.Stop()
}

func fetchAndPublishEvents(ctx context.Context) {
	logrus.Info("Fetching agendas from Config API...")

	agendas, err := helpers.GetAllAgendas()
	if err != nil {
		logrus.Errorf("Error fetching agendas: %s", err.Error())
		return
	}

	if len(agendas) == 0 {
		logrus.Warn("No agendas found in Config API")
		return
	}

	logrus.Infof("Found %d agendas", len(agendas))

	logrus.Info("Fetching and parsing iCal events...")
	events, err := services.FetchAndParseICal(agendas)
	if err != nil {
		logrus.Errorf("Error parsing iCal: %s", err.Error())
		return
	}

	logrus.Infof("Parsed %d events", len(events))

	if len(events) > 0 {
		logrus.Info("Publishing events to NATS...")
		err = services.PublishEvents(events)
		if err != nil {
			logrus.Errorf("Error publishing events: %s", err.Error())
			return
		}
		logrus.Info("Events published successfully")
	}

	fmt.Println("=== Fetch cycle completed ===")
}