package appointmentbooking

import "webtyp.com/crud"

// Create es la regla de negocio de crear reservation_move: pasa cada reserva de p.Items a su hora nueva. Crea la
// reserva nueva (con rescheduled_from_id) y marca la original RESCHEDULED, todo en la transacción de crud: si una
// no cabe, ninguna cambia. Conserva precio, pago y estado; avisa al terminar.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (p *ReservationMove) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if len(p.Items) == 0 {
		return crud.RuleAnswer{}, ErrMissingArgs
	}
	created, originals, err := m.applyMove(m.repoOn(tx), tx, a.UserID, p.TargetStaffId, p.Items)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	p.Moved = int64(len(created))
	p.ActorId = a.UserID
	m.publishMoved(created, originals)
	return crud.ApplyAndPublish(), nil
}
