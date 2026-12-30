package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search acota la historia de estados a la reserva pedida (reservation_id); sin ella, toda la del establecimiento.
func (p *ReservationChange) Search(a crud.CurrentUser, filter *ReservationChange, m *Module) ([]storage.Condition, error) {
	if filter.ReservationId == "" {
		return nil, nil
	}
	return []storage.Condition{storage.Eq(ReservationChange_.ReservationId, filter.ReservationId)}, nil
}
