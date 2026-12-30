package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search es la regla de negocio de leer work_calendar_exception: con staff_id en el filtro, solo las filas de ese
// profesional; con specific_date, solo las de ese día (recepción pide las del día que mira).
func (p *WorkCalendarException) Search(a crud.CurrentUser, filter *WorkCalendarException, m *Module) ([]storage.Condition, error) {
	var conds []storage.Condition
	if filter.StaffId != "" {
		conds = append(conds, storage.Eq(WorkCalendarException_.StaffId, filter.StaffId))
	}
	if filter.SpecificDate != 0 {
		conds = append(conds, storage.Eq(WorkCalendarException_.SpecificDate, int64(filter.SpecificDate)))
	}
	return conds, nil
}
