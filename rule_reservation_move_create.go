package appointmentbooking

import "webtyp.com/crud"

// Create es la regla de negocio de crear reservation_move: pasa la reserva p.ReservationId a p.NewTime. Crea la reserva
// nueva (p.NewId, con rescheduled_from_id) y marca la original RESCHEDULED, en la transacción de crud: varias filas de
// una misma llamada van juntas, y si una no cabe ninguna cambia. Conserva precio, pago y estado; avisa al terminar.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (p *ReservationMove) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	item := ReservationMoveItem{ReservationId: p.ReservationId, NewId: p.NewId, NewTime: int64(p.NewTime)}
	created, originals, err := m.applyMove(m.repoOn(tx), tx, a.UserID, p.TargetStaffId, []ReservationMoveItem{item})
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	p.ActorId = a.UserID
	m.publishMoved(created, originals)
	return crud.ApplyAndPublish(), nil
}
