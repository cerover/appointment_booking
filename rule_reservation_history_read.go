package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Read responde «Cambios de esta cita»: los estados y las respuestas de la reserva pedida, del más reciente al más
// antiguo. crud ya comprobó el permiso antes de llamarte.
func (p *ReservationHistory) Read(a crud.CurrentUser, filter *ReservationHistory, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	if filter == nil || filter.ReservationId == "" {
		return nil, ErrMissingArgs
	}
	repo := m.repoOn(m.store)
	changes, err := repo.changes(storage.Eq(ReservationChange_.ReservationId, filter.ReservationId))
	if err != nil {
		return nil, err
	}
	replies, err := repo.replies(storage.Eq(PatientReply_.ReservationId, filter.ReservationId))
	if err != nil {
		return nil, err
	}
	list := ReservationHistoryList{}
	add := func(item *ReservationHistory, by string) {
		item.ReservationId = filter.ReservationId
		item.Automatic = by == ActorSystem
		if !item.Automatic {
			item.ByName = m.nameOf(by)
		}
		list = append(list, item)
		for i := len(list) - 1; i > 0 && newer(list[i], list[i-1]); i-- { // más reciente primero
			list[i], list[i-1] = list[i-1], list[i]
		}
	}
	for _, c := range changes {
		add(&ReservationHistory{Id: c.Id, Status: c.Status, ChangedAt: c.ChangedAt}, c.ByUserId)
	}
	for _, r := range replies {
		add(&ReservationHistory{Id: r.Id, Reply: r.Reply, Channel: r.Channel, ChangedAt: r.RepliedAt}, r.ByUserId)
	}
	return &list, nil
}

// newer dice si a pasó después que b. Dos líneas del mismo instante (el navegador mide en milisegundos) se ordenan
// por id, que crece con el tiempo.
func newer(a, b *ReservationHistory) bool {
	return a.ChangedAt > b.ChangedAt || a.ChangedAt == b.ChangedAt && a.Id > b.Id
}

// nameOf es el nombre de la persona de una cuenta; vacío si no se sabe (sin Deps.Users, o una cuenta sin ficha).
func (m *Module) nameOf(userID string) string {
	if m.users == nil || userID == "" {
		return ""
	}
	_, name, _, found, err := m.users.StaffByUser(m.tenantID, userID)
	if err != nil || !found {
		return ""
	}
	return name
}
