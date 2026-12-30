package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Update es la regla de negocio de actualizar reservation: cambia el estado (solo por una transición que la máquina de estados
// permite: confirmar, cancelar, completar, no-show, vencer) y/o la observación interna. Cualquier otro campo se rechaza.
// crud ya validó el esquema, los campos solo del servidor, los límites y el permiso antes de llamarte.
func (next *Reservation) Update(a crud.CurrentUser, tx crud.Tx, old *Reservation, fields []string, m *Module) (crud.RuleAnswer, error) {
	changesStatus, changesNote := hasField(fields, Reservation_.Status), hasField(fields, Reservation_.Notes)
	if !changesStatus && !changesNote {
		return crud.RuleAnswer{}, &model.FieldError{Field: Reservation_.Status, Err: ErrStatusOrNoteRequired}
	}
	for _, f := range fields {
		if f != Reservation_.Status && f != Reservation_.Notes {
			return crud.RuleAnswer{}, &model.FieldError{Field: f, Err: ErrOnlyStatusOrNoteChange}
		}
	}
	if changesStatus {
		if _, ok := userEventTo(old.Status, next.Status); !ok {
			return crud.RuleAnswer{}, &model.FieldError{Field: Reservation_.Status, Err: ErrInvalidTransition}
		}
	}
	if changesStatus {
		if err := m.repoOn(tx).logChange(old.Id, next.Status, a.UserID); err != nil {
			return crud.RuleAnswer{}, err
		}
	}
	next.UpdatedBy = a.UserID
	if err := tx.UpdateFields(next, old.Id, []string{Reservation_.UpdatedBy}); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
