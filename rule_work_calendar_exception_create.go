package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/time"
)

// Create es la regla de negocio de crear work_calendar_exception: recalcula en la misma transacción qué reservas dejan de caber.
// Una hora que bloquea recepción debe estar libre: si otro la reservó mientras tanto se rechaza, para no dejar a ese
// paciente en conflicto sin que nadie lo haya querido.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (p *WorkCalendarException) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	r := m.repoOn(tx)
	from := time.MidnightUTC(p.SpecificDate)
	if p.ExceptionType == ExcBlockedByDesk {
		if err := m.checkHoursFree(r, p.StaffId, m.at(from, int(p.StartTime)), m.at(from, int(p.EndTime))); err != nil {
			return crud.RuleAnswer{}, err
		}
	}
	if err := m.recomputeForRule(r, p.StaffId, from, from, scheduleChange{addException: p}); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
