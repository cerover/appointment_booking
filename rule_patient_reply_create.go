package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Create es la regla de negocio de crear patient_reply: anota lo que contestó el paciente sobre una reserva todavía por
// atender, con quién preguntó y cuándo. «No viene» además anula la reserva y libera la hora, en la misma transacción.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (p *PatientReply) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	switch p.Channel {
	case ByPhone, ByWhatsApp, ByEmail:
	default:
		return crud.RuleAnswer{}, &model.FieldError{Field: PatientReply_.Channel, Err: ErrUnknownContactChannel}
	}
	switch p.Reply {
	case ReplyComing, ReplyNoAnswer, ReplyNotComing:
	default:
		return crud.RuleAnswer{}, &model.FieldError{Field: PatientReply_.Reply, Err: ErrUnknownPatientReply}
	}
	r := m.repoOn(tx)
	res, err := r.GetReservation(p.ReservationId)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if res.Status != StatusBooked && res.Status != StatusConflicted {
		return crud.RuleAnswer{}, &model.FieldError{Field: PatientReply_.ReservationId, Err: ErrReservationTakesNoReply}
	}
	p.ByUserId = a.UserID
	p.RepliedAt = time.NowNano()
	if p.Reply != ReplyNotComing {
		return crud.ApplyAndPublish(), nil
	}
	next, err := Transition(res.Status, EventCancel)
	if err != nil {
		return crud.RuleAnswer{}, &model.FieldError{Field: PatientReply_.Reply, Err: err}
	}
	if err := r.UpdateReservationStatus(res.Id, next, a.UserID, p.RepliedAt, res.Revision); err != nil {
		return crud.RuleAnswer{}, err
	}
	if m.pub != nil {
		res.Status = next
		m.pub.Publish(events.Event{Topic: EventReservationCancelled, Payload: &res})
	}
	return crud.ApplyAndPublish(), nil
}
