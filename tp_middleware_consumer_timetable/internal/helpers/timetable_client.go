package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"middleware/consumer-timetable/internal/models"
	"net/http"
)

const TimetableAPIURL = "http://localhost:8080"

func GetAllEvents() ([]models.Event, error) {
	resp, err := http.Get(fmt.Sprintf("%s/events", TimetableAPIURL))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var events []models.Event
	err = json.Unmarshal(body, &events)
	return events, err
}

func GetEventByUID(uid string) (*models.Event, error) {
	events, err := GetAllEvents()
	if err != nil {
		return nil, err
	}

	for _, event := range events {
		if event.UID == uid {
			return &event, nil
		}
	}
	return nil, fmt.Errorf("event not found")
}

func CreateEvent(event *models.Event) error {
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	resp, err := http.Post(
		fmt.Sprintf("%s/events", TimetableAPIURL),
		"application/json",
		bytes.NewBuffer(eventBytes),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to create event, status: %d", resp.StatusCode)
	}
	return nil
}

func UpdateEvent(event *models.Event) error {
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPut,
		fmt.Sprintf("%s/events/%s", TimetableAPIURL, event.Id.String()),
		bytes.NewBuffer(eventBytes),
	)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to update event, status: %d", resp.StatusCode)
	}
	return nil
}
