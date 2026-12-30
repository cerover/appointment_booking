package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/time"
)

// StartCare deja en atención (IN_CARE) la reserva cuya ficha abrió su profesional, haya llegado o no el paciente. Una
// reserva de otro profesional no se toca; una ya en atención, atendida o anulada queda como está.
//
// Escribe en tx, la transacción de quien llama: abrir otra dentro de ella bloquea la base del equipo para siempre.
//
// Ejemplo: err := m.StartCare(tx, "t1", "res1", "doc1", "u1")
func (m *Module) StartCare(tx crud.Tx, tenantID, reservationID, staffID, userID string) error {
	return m.care(tx, tenantID, reservationID, staffID, userID, func(r *Repository, res Reservation) (string, string, error) {
		next, err := Transition(res.Status, EventStart)
		if err != nil {
			return "", "", nil // nada que empezar
		}
		return next, EventReservationStarted, nil
	})
}

// LeaveCare cierra la atención cuando el profesional pasa a otro paciente: si escribió en la ficha (attended), la
// reserva queda atendida (COMPLETED); si solo la miró, vuelve al estado que tenía antes de abrirla.
//
// Ejemplo: err := m.LeaveCare(tx, "t1", "res1", "doc1", "u1", true)
func (m *Module) LeaveCare(tx crud.Tx, tenantID, reservationID, staffID, userID string, attended bool) error {
	return m.care(tx, tenantID, reservationID, staffID, userID, func(r *Repository, res Reservation) (string, string, error) {
		if res.Status != StatusInCare {
			return "", "", nil
		}
		if attended {
			return StatusCompleted, EventReservationCompleted, nil
		}
		previous, err := r.statusBefore(res.Id, StatusInCare)
		return previous, EventReservationReleased, err
	})
}

// care aplica en tx a una reserva del profesional staffID el estado que decide next ("" la deja igual) y avisa su evento.
func (m *Module) care(tx crud.Tx, tenantID, reservationID, staffID, userID string, next func(*Repository, Reservation) (status, topic string, err error)) error {
	if err := m.own(tenantID); err != nil {
		return err
	}
	r := m.repoOn(tx)
	res, err := r.GetReservation(reservationID)
	if err != nil {
		return err
	}
	if res.StaffIdsnapshot != staffID {
		return ErrNotFound
	}
	status, topic, err := next(r, res)
	if err != nil || status == "" {
		return err
	}
	if err := r.UpdateReservationStatus(res.Id, status, userID, time.NowNano(), res.Revision); err != nil {
		return err
	}
	if topic == "" || m.pub == nil {
		return nil
	}
	updated, err := r.GetReservation(res.Id)
	if err != nil {
		return err
	}
	m.pub.Publish(events.Event{Topic: topic, Payload: &updated})
	return nil
}
