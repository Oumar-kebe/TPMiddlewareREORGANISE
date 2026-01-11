package services

import (
	"encoding/json"
	"fmt"
	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
	"middleware/scheduler/internal/models"
)

var jsc nats.JetStreamContext

func InitNats() error {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		return fmt.Errorf("error connecting to NATS: %w", err)
	}

	jsc, err = nc.JetStream()
	if err != nil {
		return fmt.Errorf("error getting JetStream context: %w", err)
	}

	_, err = jsc.AddStream(&nats.StreamConfig{
		Name:     "EVENTS",
		Subjects: []string{"EVENTS.>"},
	})
	if err != nil {
		logrus.Warnf("Stream EVENTS may already exist: %s", err.Error())
	}

	return nil
}

func PublishEvents(events []models.ICalEvent) error {
	for _, event := range events {
		eventBytes, err := json.Marshal(event)
		if err != nil {
			logrus.Errorf("error marshaling event: %s", err.Error())
			continue
		}

		pubAckFuture, err := jsc.PublishAsync("EVENTS.fetched", eventBytes)
		if err != nil {
			logrus.Errorf("error publishing event: %s", err.Error())
			continue
		}

		select {
		case <-pubAckFuture.Ok():
			logrus.Infof("Published event: %s", event.Summary)
		case <-pubAckFuture.Err():
			logrus.Errorf("error publishing event: %s", string(pubAckFuture.Msg().Data))
		}
	}

	return nil
}