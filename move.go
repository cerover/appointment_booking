package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/time"
)

// MoveIDSeparator separa los ids en ReservationMoveProposal.ReservationIds.
const MoveIDSeparator = ","

// fieldTargetDay es el campo target_day de reservation_move_proposal, para señalarlo en un error.
const fieldTargetDay = "target_day"

// fieldTargetStaff es el campo target_staff_id, para señalarlo en un error.
const fieldTargetStaff = "target_staff_id"

// moveSpan es un tramo ya ofrecido a otra reserva del mismo lote: dos propuestas del mismo profesional no se pisan.
type moveSpan struct {
	staffId    string
	start, end time.Unix
}

// proposeMove responde, para cada reserva de ids, la hora libre del día targetDay más cercana a su hora original
// (o el motivo por el que no cabe). No escribe. Las reservas se atienden de la más temprana a la más tardía y
// cada hora ofrecida deja de estar disponible para las siguientes.
func (m *Module) proposeMove(r *Repository, targetDay, targetStaff string, ids []string) ([]ReservationMoveItem, error) {
	dayFrom, dayTo, err := m.zone.Day(targetDay)
	if err != nil {
		return nil, &model.FieldError{Field: fieldTargetDay, Err: ErrMissingArgs}
	}
	dayKey, err := time.ParseDateUTC(targetDay)
	if err != nil {
		return nil, &model.FieldError{Field: fieldTargetDay, Err: ErrMissingArgs}
	}
	list := make([]Reservation, 0, len(ids))
	for _, id := range ids {
		res, err := r.GetReservation(id)
		if err != nil {
			return nil, err
		}
		list = append(list, res)
	}
	for i := 1; i < len(list); i++ { // inserción: un lote tiene decenas de reservas, no miles
		for j := i; j > 0 && list[j].ReservationTime < list[j-1].ReservationTime; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
	for _, res := range list { // todo o nada: un doctor que no ofrece algún servicio no recibe un lote a medias
		if _, err := m.targetOffer(r, res, targetStaff); err != nil {
			return nil, err
		}
	}
	var offered []moveSpan
	out := make([]ReservationMoveItem, 0, len(list))
	for _, res := range list {
		item := ReservationMoveItem{ReservationId: res.Id}
		if _, err := Transition(res.Status, EventReschedule); err != nil {
			item.Reason = err.Error()
			out = append(out, item)
			continue
		}
		cfg, err := m.targetOffer(r, res, targetStaff)
		if err != nil {
			return nil, err
		}
		slots, err := m.availability(r, cfg.StaffId, cfg.Id, dayKey-time.Day, dayKey+time.Day)
		if err != nil {
			return nil, err
		}
		want := m.zone.Minutes(time.Unix(res.ReservationTime))
		best, found := TimeSlot{}, false
		bestGap := 0
		for _, s := range slots {
			if s.StartUtc < dayFrom || s.StartUtc >= dayTo || overlapsOffered(offered, cfg.StaffId, s) {
				continue
			}
			gap := m.zone.Minutes(s.StartUtc) - want
			if gap < 0 {
				gap = -gap
			}
			if !found || gap < bestGap {
				best, found, bestGap = s, true, gap
			}
		}
		if !found {
			item.Reason = ErrNoFreeSlot.Error()
			out = append(out, item)
			continue
		}
		offered = append(offered, moveSpan{staffId: cfg.StaffId, start: best.StartUtc, end: best.EndUtc})
		item.NewTime = int64(best.StartUtc)
		out = append(out, item)
	}
	return out, nil
}

// targetOffer es la oferta (profesional + servicio) con la que queda la reserva: la suya si no se pide otro profesional,
// o la que ese profesional tiene del mismo servicio. Sin ella devuelve ErrStaffLacksService.
func (m *Module) targetOffer(r *Repository, res Reservation, targetStaff string) (EmployeeServiceConfig, error) {
	cfg, err := r.GetEmployeeServiceConfig(res.EmployeeServiceConfigId)
	if err != nil {
		return EmployeeServiceConfig{}, err
	}
	if targetStaff == "" || targetStaff == cfg.StaffId {
		return cfg, nil
	}
	offers, err := r.ListEmployeeServiceConfigByStaff(targetStaff)
	if err != nil {
		return EmployeeServiceConfig{}, err
	}
	for _, o := range offers {
		if o.ServiceId == cfg.ServiceId && o.IsActive {
			return o, nil
		}
	}
	return EmployeeServiceConfig{}, &model.FieldError{Field: fieldTargetStaff, Err: ErrStaffLacksService}
}

func overlapsOffered(offered []moveSpan, staffId string, s TimeSlot) bool {
	for _, o := range offered {
		if o.staffId == staffId && s.StartUtc < o.end && o.start < s.EndUtc {
			return true
		}
	}
	return false
}

// applyMove crea las reservas nuevas y marca las originales RESCHEDULED dentro de la transacción tx. La original se
// libera primero para que un cambio dentro del mismo día pueda usar su propia hora. Devuelve lo creado y lo marcado
// para avisarlo; si algo falla devuelve el error y quien llama deja que la transacción se deshaga entera.
func (m *Module) applyMove(r *Repository, tx crud.Tx, actorId, targetStaff string, items []ReservationMoveItem) (created, originals []Reservation, err error) {
	for _, it := range items {
		if it.ReservationId == "" || it.NewId == "" || it.NewTime == 0 {
			return nil, nil, ErrMissingArgs
		}
		orig, err := r.GetReservation(it.ReservationId)
		if err != nil {
			return nil, nil, err
		}
		offer, err := m.targetOffer(r, orig, targetStaff)
		if err != nil {
			return nil, nil, err
		}
		res := Reservation{
			Id: it.NewId, TenantId: orig.TenantId, ClientId: orig.ClientId, EmployeeServiceConfigId: offer.Id,
			ReservationTime: it.NewTime, Origin: OriginCounter, RescheduledFromId: orig.Id, Notes: orig.Notes,
			CreatorUserId: actorId, UpdatedAt: time.NowNano(),
		}
		marked, err := m.rescheduleOriginal(r, &res)
		if err != nil {
			return nil, nil, err
		}
		if err := m.prepareReservation(r, &res, false, true); err != nil {
			return nil, nil, err
		}
		res.PriceSnapshot, res.CurrencySnapshot, res.PaymentId = orig.PriceSnapshot, orig.CurrencySnapshot, orig.PaymentId
		if next := resumedStatus(orig); next != StatusPending {
			res.Status = next
		}
		if err := tx.Create(&res); err != nil {
			return nil, nil, err
		}
		created = append(created, res)
		originals = append(originals, *marked)
	}
	return created, originals, nil
}

// resumedStatus es el estado con que sigue la reserva movida: la confirmada sigue confirmada; la que estaba en
// conflicto vuelve al estado que tenía antes de entrar en conflicto.
func resumedStatus(orig Reservation) string {
	if orig.Status == StatusConflicted {
		return orig.StatusBeforeConflict
	}
	return orig.Status
}

func (m *Module) publishMoved(created, originals []Reservation) {
	if m.pub == nil {
		return
	}
	for i := range created {
		m.pub.Publish(events.Event{Topic: EventReservationCreated, Payload: &created[i]})
		m.pub.Publish(events.Event{Topic: EventReservationRescheduled, Payload: &originals[i]})
	}
}

// JoinMoveIDs arma el filtro reservation_ids de una propuesta.
//
// Ejemplo: filter := &ReservationMoveProposal{TargetDay: "2026-12-22", ReservationIds: JoinMoveIDs([]string{"r1", "r2"})}
func JoinMoveIDs(ids []string) string { return fmt.JoinSlice(ids, MoveIDSeparator) }
