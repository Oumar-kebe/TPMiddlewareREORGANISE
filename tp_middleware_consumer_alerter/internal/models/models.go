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

type EventModification struct {
	Type      string      `json:"type"`
	Event     Event       `json:"event"`
	AgendaIds []uuid.UUID `json:"agendaIds"`
}

type Alert struct {
	Id       string `json:"id"`
	Email    string `json:"email"`
	AgendaId string `json:"agendaId"`
}

type Agenda struct {
	Id    string `json:"id"`
	UcaId int    `json:"ucaId"`
	Name  string `json:"name"`
}
