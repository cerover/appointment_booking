package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
)

// Read responde la lectura de reservation_move_proposal, que no es una tabla: para cada reserva de filter.ReservationIds
// ofrece la hora libre más cercana a la original dentro de filter.TargetDay, o el motivo por el que no cabe. No escribe.
// crud ya validó los argumentos, aplicó el tope de página y comprobó el permiso antes de llamarte.
func (p *ReservationMoveProposal) Read(a crud.CurrentUser, filter *ReservationMoveProposal, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	if filter.TargetDay == "" || filter.ReservationIds == "" {
		return nil, ErrMissingArgs
	}
	ids := fmt.Split(filter.ReservationIds, MoveIDSeparator)
	rows, err := m.proposeMove(m.repoOn(m.store), filter.TargetDay, filter.TargetStaffId, ids)
	if err != nil {
		return nil, err
	}
	answer := &ReservationMoveProposal{TargetDay: filter.TargetDay}
	answer.Items = append(answer.Items, rows...)
	return &ReservationMoveProposalList{answer}, nil
}
