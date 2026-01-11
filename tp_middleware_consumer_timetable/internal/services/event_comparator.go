package services

import (
	"github.com/gofrs/uuid"
	"github.com/sirupsen/logrus"
	"middleware/consumer-timetable/internal/helpers"
	"middleware/consumer-timetable/internal/models"
	"time"
)

func ProcessEvent(icalEvent models.ICalEvent) (*models.EventModification, error) {
	existingEvent, err := helpers.GetEventByUID(icalEvent.UID)

	if err != nil {
		newEvent := convertICalToEvent(icalEvent)
		err := helpers.CreateEvent(&newEvent)
		if err != nil {
			logrus.Errorf("Error creating event: %s", err.Error())
			return nil, err
		}
		logrus.Infof("New event created: %s", newEvent.Name)
		return &models.EventModification{
			Type:      "created",
			Event:     newEvent,
			AgendaIds: icalEvent.AgendaIds,
		}, nil
	}

	if hasChanged(existingEvent, icalEvent) {
		updatedEvent := convertICalToEvent(icalEvent)
		updatedEvent.Id = existingEvent.Id
		err := helpers.UpdateEvent(&updatedEvent)
		if err != nil {
			logrus.Errorf("Error updating event: %s", err.Error())
			return nil, err
		}
		logrus.Infof("Event updated: %s", updatedEvent.Name)
		return &models.EventModification{
			Type:      "updated",
			Event:     updatedEvent,
			AgendaIds: icalEvent.AgendaIds,
		}, nil
	}

	return nil, nil
}

func convertICalToEvent(ical models.ICalEvent) models.Event {
	id := uuid.Must(uuid.NewV4())
	return models.Event{
		Id:          &id,
		AgendaIds:   ical.AgendaIds,
		UID:         ical.UID,
		Description: ical.Description,
		Name:        ical.Summary,
		Start:       ical.DtStart,
		End:         ical.DtEnd,
		Location:    ical.Location,
		LastUpdate:  time.Now(),
	}
}

func hasChanged(existing *models.Event, ical models.ICalEvent) bool {
	return existing.Name != ical.Summary ||
		existing.Location != ical.Location ||
		existing.Description != ical.Description ||
		!existing.Start.Equal(ical.DtStart) ||
		!existing.End.Equal(ical.DtEnd)
}
