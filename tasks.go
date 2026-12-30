package appointmentbooking

import (
	"webtyp.com/schedule"
	"webtyp.com/time"
)

// closeEveryHour es cuándo corre el cierre: cada hora en punto, así una reserva en línea sin pagar libera su hora pronto.
const closeEveryHour = "0 * * * *"

// Tasks declara el cierre de lo que ya pasó (CloseElapsedReservations) para que appkit lo ejecute en el servidor.
//
// Ejemplo: tasks := m.Tasks()
func (m *Module) Tasks() []schedule.Task {
	return []schedule.Task{{Name: "close_elapsed", When: schedule.Cron(closeEveryHour), Run: func(now time.Unix) error {
		_, err := m.CloseElapsedReservations(m.tenantID, now)
		return err
	}}}
}
