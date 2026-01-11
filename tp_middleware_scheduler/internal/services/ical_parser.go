package services

import (
	"bufio"
	"bytes"
	"fmt"
	"github.com/gofrs/uuid"
	"github.com/sirupsen/logrus"
	"io"
	"middleware/scheduler/internal/models"
	"net/http"
	"strings"
	"time"
)

func FetchAndParseICal(agendas []models.Agenda) ([]models.ICalEvent, error) {
	if len(agendas) == 0 {
		return []models.ICalEvent{}, nil
	}

	idsStr := ""
	agendaIdMap := make(map[string][]uuid.UUID)

	for i, agenda := range agendas {
		if i > 0 {
			idsStr += ","
		}
		idsStr += fmt.Sprintf("%d", agenda.UcaId)

		agendaUUID, err := uuid.FromString(agenda.Id)
		if err != nil {
			logrus.Warnf("Invalid agenda ID: %s", agenda.Id)
			continue
		}
		agendaIdMap[fmt.Sprintf("%d", agenda.UcaId)] = []uuid.UUID{agendaUUID}
	}

	url := fmt.Sprintf("https://edt.uca.fr/jsp/custom/modules/plannings/anonymous_cal.jsp?resources=%s&projectId=3&calType=ical&nbWeeks=4&displayConfigId=128", idsStr)
	logrus.Infof("Fetching iCal from: %s", url)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching iCal: %w", err)
	}
	defer resp.Body.Close()

	rawData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading iCal data: %w", err)
	}

	logrus.Infof("Received %d bytes of iCal data", len(rawData))
	return parseICalData(rawData, agendas)
}

func parseICalData(rawData []byte, agendas []models.Agenda) ([]models.ICalEvent, error) {
	scanner := bufio.NewScanner(bytes.NewReader(rawData))

	var eventArray []models.ICalEvent
	currentEvent := make(map[string]string)
	inEvent := false
	currentKey := ""
	currentValue := ""

	agendaIds := make([]uuid.UUID, 0)
	for _, agenda := range agendas {
		id, err := uuid.FromString(agenda.Id)
		if err == nil {
			agendaIds = append(agendaIds, id)
		}
	}

	eventCount := 0

	for scanner.Scan() {
		line := scanner.Text()

		if !inEvent && line != "BEGIN:VEVENT" {
			continue
		}

		if line == "BEGIN:VEVENT" {
			inEvent = true
			currentEvent = make(map[string]string)
			eventCount++
			continue
		}

		if line == "END:VEVENT" {
			inEvent = false
			event := mapToEvent(currentEvent, agendaIds)
			eventArray = append(eventArray, event)
			logrus.Debugf("Parsed event: %s", event.Summary)
			continue
		}

		if strings.HasPrefix(line, " ") {
			currentValue += strings.TrimPrefix(line, " ")
			currentEvent[currentKey] = currentValue
			continue
		}

		splitted := strings.SplitN(line, ":", 2)
		if len(splitted) == 2 {
			currentKey = splitted[0]
			currentValue = splitted[1]
			currentEvent[currentKey] = currentValue
		}
	}

	logrus.Infof("Found %d VEVENT blocks, parsed %d events", eventCount, len(eventArray))
	return eventArray, nil
}

func mapToEvent(eventMap map[string]string, agendaIds []uuid.UUID) models.ICalEvent {
	event := models.ICalEvent{
		UID:         eventMap["UID"],
		Summary:     eventMap["SUMMARY"],
		Description: eventMap["DESCRIPTION"],
		Location:    eventMap["LOCATION"],
		AgendaIds:   agendaIds,
	}

	if dtStart, err := parseICalTime(eventMap["DTSTART"]); err == nil {
		event.DtStart = dtStart
	} else {
		logrus.Warnf("Failed to parse DTSTART: %s, error: %v", eventMap["DTSTART"], err)
	}

	if dtEnd, err := parseICalTime(eventMap["DTEND"]); err == nil {
		event.DtEnd = dtEnd
	} else {
		logrus.Warnf("Failed to parse DTEND: %s, error: %v", eventMap["DTEND"], err)
	}

	if lastMod, err := parseICalTime(eventMap["LAST-MODIFIED"]); err == nil {
		event.LastMod = lastMod
	}

	return event
}

func parseICalTime(timeStr string) (time.Time, error) {
	layout := "20060102T150405Z"
	return time.Parse(layout, timeStr)
}
