package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read responde la lectura de reservation_move_proposal, que no es una tabla: para cada reserva de filter.Items
// ofrece la hora libre más cercana a la original dentro de filter.TargetDay, o el motivo por el que no cabe. No escribe.
// crud ya validó los argumentos, aplicó el tope de página y comprobó el permiso antes de llamarte.
func (p *ReservationMoveProposal) Read(a crud.CurrentUser, filter *ReservationMoveProposal, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	if filter.TargetDay == "" || len(filter.Items) == 0 {
		return nil, ErrMissingArgs
	}
	ids := make([]string, 0, len(filter.Items))
	for _, it := range filter.Items {
		ids = append(ids, it.ReservationId)
	}
	rows, err := m.proposeMove(m.repoOn(m.store), filter.TargetDay, ids)
	if err != nil {
		return nil, err
	}
	answer := &ReservationMoveProposal{TargetDay: filter.TargetDay}
	answer.Items = append(answer.Items, rows...)
	return &ReservationMoveProposalList{answer}, nil
}
