package services

import (
	"encoding/json"
	"fmt"
	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
	"middleware/consumer-alerter/internal/helpers"
	"middleware/consumer-alerter/internal/models"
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

func SubscribeToModifications() error {
	_, err := jsc.Subscribe("EVENTS.modified", func(msg *nats.Msg) {
		logrus.Info("Received modification from NATS")

		var modification models.EventModification
		err := json.Unmarshal(msg.Data, &modification)
		if err != nil {
			logrus.Errorf("Error unmarshaling modification: %s", err.Error())
			msg.Nak()
			return
		}

		err = ProcessModification(modification)
		if err != nil {
			logrus.Errorf("Error processing modification: %s", err.Error())
			msg.Nak()
			return
		}

		msg.Ack()
	}, nats.Durable("alerter-consumer"), nats.ManualAck())

	return err
}

func ProcessModification(modification models.EventModification) error {
	logrus.Infof("Processing %s modification for: %s", modification.Type, modification.Event.Name)

	for _, agendaId := range modification.AgendaIds {
		alerts, err := helpers.GetAlertsByAgendaId(agendaId.String())
		if err != nil {
			logrus.Errorf("Error getting alerts for agenda %s: %s", agendaId.String(), err.Error())
			continue
		}

		if len(alerts) == 0 {
			logrus.Infof("No alerts configured for agenda %s", agendaId.String())
			continue
		}

		agenda, err := helpers.GetAgendaById(agendaId.String())
		if err != nil {
			logrus.Errorf("Error getting agenda %s: %s", agendaId.String(), err.Error())
			continue
		}

		for _, alert := range alerts {
			err := SendEmailNotification(alert, modification, agenda.Name)
			if err != nil {
				logrus.Errorf("Error sending email to %s: %s", alert.Email, err.Error())
			}
		}
	}

	return nil
}
