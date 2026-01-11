package models

import (
	"github.com/gofrs/uuid"
	"time"
)

type Event struct {
	Id          *uuid.UUID   `json:"id"`
	AgendaIds   []uuid.UUID  `json:"agendaIds"`
	UID         string       `json:"uid"`
	Description string       `json:"description"`
	Name        string       `json:"name"`
	Start       time.Time    `json:"start"`
	End         time.Time    `json:"end"`
	Location    string       `json:"location"`
	LastUpdate  time.Time    `json:"lastUpdate"`
}

type ICalEvent struct {
	UID         string      `json:"uid"`
	Summary     string      `json:"summary"`
	Description string      `json:"description"`
	Location    string      `json:"location"`
	DtStart     time.Time   `json:"dtstart"`
	DtEnd       time.Time   `json:"dtend"`
	LastMod     time.Time   `json:"lastModified"`
	AgendaIds   []uuid.UUID `json:"agendaIds"`
}

type EventModification struct {
	Type      string      `json:"type"`
	Event     Event       `json:"event"`
	AgendaIds []uuid.UUID `json:"agendaIds"`
}
