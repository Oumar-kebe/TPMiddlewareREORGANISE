package services

import (
	"encoding/json"
	"fmt"
	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
	"middleware/consumer-timetable/internal/models"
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

func SubscribeToEvents() error {
	_, err := jsc.Subscribe("EVENTS.fetched", func(msg *nats.Msg) {
		logrus.Info("Received event from NATS")

		var icalEvent models.ICalEvent
		err := json.Unmarshal(msg.Data, &icalEvent)
		if err != nil {
			logrus.Errorf("Error unmarshaling event: %s", err.Error())
			msg.Nak()
			return
		}

		modification, err := ProcessEvent(icalEvent)
		if err != nil {
			logrus.Errorf("Error processing event: %s", err.Error())
			msg.Nak()
			return
		}

		if modification != nil {
			err = PublishModification(*modification)
			if err != nil {
				logrus.Errorf("Error publishing modification: %s", err.Error())
				msg.Nak()
				return
			}
		}

		msg.Ack()
	}, nats.Durable("timetable-consumer"), nats.ManualAck())

	return err
}

func PublishModification(mod models.EventModification) error {
	modBytes, err := json.Marshal(mod)
	if err != nil {
		return err
	}

	pubAckFuture, err := jsc.PublishAsync("EVENTS.modified", modBytes)
	if err != nil {
		return err
	}

	select {
	case <-pubAckFuture.Ok():
		logrus.Infof("Published modification: %s - %s", mod.Type, mod.Event.Name)
		return nil
	case <-pubAckFuture.Err():
		return fmt.Errorf("error publishing: %s", string(pubAckFuture.Msg().Data))
	}
}
