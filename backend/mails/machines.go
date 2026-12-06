package mails

import (
	"fmt"
	"time"

	"go.laravel.com/mail"

	"app/models"
)

type MachineOffline struct {
	Machine  models.Machine
	LastSeen time.Time
}

func (m MachineOffline) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s dejó de enviar datos", m.Machine.Name),
		Text: fmt.Sprintf("%s no envía datos desde %s.\n\nPuede estar apagada, sin red o con el agente detenido.\n",
			m.Machine.Name, m.LastSeen.UTC().Format(time.RFC1123)),
	}
}

type MachineBack struct {
	Machine models.Machine
	Gap     time.Duration
}

func (m MachineBack) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s volvió a enviar datos", m.Machine.Name),
		Text:    fmt.Sprintf("%s volvió a enviar datos.\n\nEstuvo sin enviar: %s\n", m.Machine.Name, m.Gap.Round(time.Minute)),
	}
}

type DiskAlmostFull struct {
	Machine models.Machine
	Percent float64
}

func (m DiskAlmostFull) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("El disco de %s está casi lleno", m.Machine.Name),
		Text:    fmt.Sprintf("El disco de %s está al %.0f %%.\n\nLibera espacio antes de que se llene.\n", m.Machine.Name, m.Percent),
	}
}
