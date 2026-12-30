package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/time"
)

// Create es la regla de negocio de crear reservation_expiry: cierra lo que ya pasó (closeElapsedIn) y guarda cuántas reservas cambió.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (p *ReservationExpiry) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	closed, err := m.closeElapsedIn(m.repoOn(tx), time.NowUnix())
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	p.Expired = int64(len(closed))
	p.ActorId = a.UserID
	if m.pub != nil {
		for i := range closed {
			m.pub.Publish(events.Event{Topic: eventOfClosed(closed[i].Status), Payload: &closed[i]})
		}
	}
	return crud.ApplyAndPublish(), nil
}
