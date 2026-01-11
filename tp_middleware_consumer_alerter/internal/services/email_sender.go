package services

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"middleware/consumer-alerter/internal/models"
)

func SendEmailNotification(alert models.Alert, modification models.EventModification, agendaName string) error {
	subject := fmt.Sprintf("[Emploi du temps] %s - %s", modification.Type, agendaName)
	
	body := fmt.Sprintf(`
Bonjour,

Une modification a été détectée sur votre emploi du temps "%s":

Type de modification: %s
Cours: %s
Date: %s à %s
Salle: %s
Description: %s

Cordialement,
Système de notification UCA
	`,
		agendaName,
		modification.Type,
		modification.Event.Name,
		modification.Event.Start.Format("02/01/2006 15:04"),
		modification.Event.End.Format("15:04"),
		modification.Event.Location,
		modification.Event.Description,
	)

	logrus.Infof("Email sent to %s", alert.Email)
	logrus.Infof("   Subject: %s", subject)
	logrus.Infof("   Course: %s", modification.Event.Name)
	logrus.Infof("   Type: %s", modification.Type)

	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("TO: %s\n", alert.Email)
	fmt.Printf("SUBJECT: %s\n", subject)
	fmt.Printf("BODY:\n%s\n", body)
	fmt.Println("═══════════════════════════════════════")

	return nil
}
