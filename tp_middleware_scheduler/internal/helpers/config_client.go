package helpers

import (
	"encoding/json"
	"fmt"
	"io"
	"middleware/scheduler/internal/models"
	"net/http"
)

const ConfigAPIURL = "http://localhost:8081"

func GetAllAgendas() ([]models.Agenda, error) {
	resp, err := http.Get(fmt.Sprintf("%s/agendas", ConfigAPIURL))
	if err != nil {
		return nil, fmt.Errorf("error fetching agendas: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("config API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	var agendas []models.Agenda
	err = json.Unmarshal(body, &agendas)
	if err != nil {
		return nil, fmt.Errorf("error parsing agendas: %w", err)
	}

	return agendas, nil
}