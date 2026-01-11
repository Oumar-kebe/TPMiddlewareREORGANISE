package models

import (
	"github.com/gofrs/uuid"
	"time"
)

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

type Agenda struct {
	Id    string `json:"id"`
	UcaId int    `json:"ucaId"`
	Name  string `json:"name"`
}