package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search acota las respuestas a la reserva pedida (reservation_id); sin ella, todas las del establecimiento.
func (p *PatientReply) Search(a crud.CurrentUser, filter *PatientReply, m *Module) ([]storage.Condition, error) {
	if filter.ReservationId == "" {
		return nil, nil
	}
	return []storage.Condition{storage.Eq(PatientReply_.ReservationId, filter.ReservationId)}, nil
}
