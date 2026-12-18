package ui

import (
	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/listselect"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/calendar"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// Partes de la barra de acciones del traslado de reservas (columna de horas del mesón).
const (
	PartAsideMoveBar   = widget.Part("move-bar")
	PartAsideMoveBtn   = widget.Part("move-btn")
	PartAsideMoveGhost = widget.Part("move-ghost")
	PartAsideMoveHint  = widget.Part("move-hint")
)

var (
	clsAsideMoveBar   = NameDeskAside.Class(PartAsideMoveBar)
	clsAsideMoveBtn   = NameDeskAside.Class(PartAsideMoveBtn)
	clsAsideMoveGhost = NameDeskAside.Class(PartAsideMoveGhost)
	clsAsideMoveHint  = NameDeskAside.Class(PartAsideMoveHint)
)

const (
	textMoveEnter     lang.Text = "Change day"
	textMoveConflicts lang.Text = "No longer fit"
	textMoveAbsent    lang.Text = "Professional absent"
	textMoveHint      lang.Text = "Pick the new day in the calendar"
	textMoveTo        lang.Text = "Move to"
	textMoveConfirm   lang.Text = "Confirm change"
	textMovePickTime  lang.Text = "Pick another time"
	textMoveDone      lang.Text = "Reservations moved"
)

// moveStage es el paso del traslado: nada, elegir el día de destino o revisar la propuesta.
type moveStage int

const (
	moveIdle moveStage = iota
	movePickDay
	moveReview
)

// deskMove es el estado del traslado de reservas de un día a otro. La selección múltiple es listselect.Mode, la misma
// pieza que usa la lista de servicios; aquí solo cambia la marca (calendario en vez de lápiz) y la acción del pie.
type deskMove struct {
	mode    listselect.Mode
	stage   moveStage
	ids     []string // reservas elegidas, fijadas al pedir la propuesta
	day     string   // día de destino
	items   []ab.ReservationMoveItem
	editing string // reserva cuya hora se está eligiendo de nuevo
	bar     *SignalNodes
	header  *SignalBool // el contador «k / N» se ve al elegir, no al revisar la propuesta
}

func (v *DeskView) initMove() {
	v.move.bar = NewNodes()
	v.move.header = NewBool(false)
	v.move.mode.Mark = calendar.Ref
	v.move.mode.OnChange = func(int) { v.rebuildMoveBar() }
}

// movableStatus: solo una reserva viva y sin atender se puede pasar a otro día.
func movableStatus(status string) bool {
	return status == ab.StatusPending || status == ab.StatusConfirmed || status == ab.StatusConflicted
}

// movableIDs son las reservas del día que se pueden marcar, en el orden de la lista. Leer slotsList hace que el
// contador «k / N» se recalcule cada vez que cambia la lista.
func (v *DeskView) movableIDs() []string {
	_ = v.slotsList.Get()
	ids := make([]string, 0, len(v.dayRes))
	for _, r := range v.dayRes {
		if movableStatus(r.Status) {
			ids = append(ids, r.Id)
		}
	}
	return ids
}

func (v *DeskView) conflictedIDs() []string {
	var ids []string
	for _, r := range v.dayRes {
		if r.Status == ab.StatusConflicted {
			ids = append(ids, r.Id)
		}
	}
	return ids
}

// moveButton arma un botón de la barra. La clave lleva el rótulo y el sufijo: la barra es una lista con clave y un
// botón cuyo contador cambió debe reemplazarse, no reutilizarse con el texto viejo.
func (v *DeskView) moveButton(label lang.Text, suffix string, cls widget.Class, on func()) *Element {
	return Button().Attr("type", "button").Set(cls.AsAttr()).Key(string(label) + suffix).
		Text(lang.Translate(label).String() + suffix).
		OnClick(func(Event) { on() })
}

func (v *DeskView) rebuildMoveBar() {
	if v.move.bar == nil {
		return
	}
	v.move.header.Set(v.move.mode.On().Get() && v.move.stage != moveReview)
	var nodes []*Element
	switch {
	case v.move.stage == movePickDay:
		nodes = []*Element{
			Span().Set(clsAsideMoveHint.AsAttr()).Key("hint").Text(lang.Translate(textMoveHint).String()),
			v.moveButton(textResCancel, "", clsAsideMoveGhost, v.endMove),
		}
	case v.move.stage == moveReview:
		ready := 0
		for _, it := range v.move.items {
			if it.NewTime > 0 {
				ready++
			}
		}
		confirm := v.moveButton(textMoveConfirm, " ("+fmt.Convert(ready).String()+")", clsAsideMoveBtn, v.confirmMove)
		if ready == 0 {
			confirm.Attr("disabled", "disabled")
		}
		nodes = []*Element{v.moveButton(textResCancel, "", clsAsideMoveGhost, v.endMove), confirm}
	case v.move.mode.On().Get():
		n := v.move.mode.Count()
		next := v.moveButton(textMoveEnter, " ("+fmt.Convert(n).String()+")", clsAsideMoveBtn, v.beginPickDay)
		if n == 0 {
			next.Attr("disabled", "disabled")
		}
		nodes = []*Element{v.moveButton(textResCancel, "", clsAsideMoveGhost, v.endMove), next}
	default:
		movable := v.movableIDs()
		if len(movable) == 0 {
			break
		}
		nodes = append(nodes, v.moveButton(textMoveEnter, "", clsAsideMoveGhost, func() { v.startMove(nil) }))
		if conflicted := v.conflictedIDs(); len(conflicted) > 0 {
			nodes = append(nodes, v.moveButton(textMoveConflicts, " ("+fmt.Convert(len(conflicted)).String()+")", clsAsideMoveGhost,
				func() { v.startMove(conflicted) }))
		}
		if v.staffID != "" {
			nodes = append(nodes, v.moveButton(textMoveAbsent, "", clsAsideMoveGhost, func() { v.startMove(movable) }))
		}
	}
	v.move.bar.Set(nodes)
}

// startMove abre el modo de selección; preselect (si trae algo) deja esas reservas ya marcadas.
func (v *DeskView) startMove(preselect []string) {
	v.move.mode.SetOn(true)
	if len(preselect) > 0 {
		v.move.mode.CheckAll(preselect)
	}
	v.rebuildMoveBar()
}

func (v *DeskView) beginPickDay() {
	ids := v.move.mode.CheckedIDs(v.movableIDs())
	if len(ids) == 0 {
		return
	}
	v.move.ids = ids
	v.move.stage = movePickDay
	v.rebuildCalendar(v.moveOccupation())
	v.rebuildMoveBar()
}

// moveOccupation habilita todos los días desde hoy para elegir el destino: sin un profesional elegido el calendario
// no tiene datos de agenda y dejaría todos los días apagados. Los días con datos conservan su ocupación; el módulo
// dice después a qué hora cabe cada reserva (o por qué no).
func (v *DeskView) moveOccupation() []calendarslider.OccupationDay {
	occ := v.dayOccupation()
	now := time.NowUnix()
	for i := 0; i < calendarMonths*31; i++ {
		day := v.zone.Date(now + time.Unix(i)*secondsPerDay)
		known := false
		for _, o := range occ {
			if o.Date == day {
				known = true
				break
			}
		}
		if !known {
			occ = append(occ, calendarslider.OccupationDay{Date: day})
		}
	}
	return occ
}

// endMove sale del traslado sin cambiar nada y vuelve a la lista normal del día.
func (v *DeskView) endMove() {
	v.move.stage, v.move.ids, v.move.items, v.move.editing, v.move.day = moveIdle, nil, nil, "", ""
	v.move.mode.SetOn(false)
	v.rebuildCalendar(v.dayOccupation())
	v.rebuildMoveBar()
	v.rebuildDayView()
}

// proposeMoveTo pide al módulo la hora de cada reserva elegida en el día day y muestra la propuesta para revisarla.
func (v *DeskView) proposeMoveTo(day string) {
	filter := &ab.ReservationMoveProposal{TargetDay: day, ReservationIds: ab.JoinMoveIDs(v.move.ids)}
	list := ab.ReservationMoveProposalList{}
	v.busy.Set(true)
	readFiltered(v.caller, &ab.ReservationMoveProposal{}, filter, &list, func(err error) {
		v.busy.Set(false)
		if err != nil {
			v.notifyErr(err)
			return
		}
		if len(list) == 0 {
			return
		}
		v.move.day, v.move.items, v.move.editing, v.move.stage = day, list[0].Items, "", moveReview
		v.rebuildMoveBar()
		v.rebuildReview()
	})
}

func (v *DeskView) reservationOf(id string) (ab.DeskReservation, bool) {
	for _, r := range v.dayRes {
		if r.Id == id {
			return r, true
		}
	}
	return ab.DeskReservation{}, false
}

// rebuildReview dibuja la propuesta: por cada reserva, su hora de ahora → la nueva, o el motivo por el que no cabe.
// Tocar una fila deja elegir otra hora libre del día de destino.
func (v *DeskView) rebuildReview() {
	v.slotsHead.Set(lang.Translate(textMoveTo).String() + " " + formatDateHuman(v.move.day))
	rows := make([]*Element, 0, len(v.move.items)+1)
	for i := range v.move.items {
		rows = append(rows, v.buildReviewRow(i))
	}
	if v.move.editing != "" {
		rows = append(rows, P().Set(clsAsideSlotName.AsAttr()).Text(lang.Translate(textMovePickTime).String()))
		rows = append(rows, v.alternativeSlots()...)
	}
	v.slotsList.Set(rows)
}

func (v *DeskView) buildReviewRow(i int) *Element {
	it := v.move.items[i]
	r, _ := v.reservationOf(it.ReservationId)
	when := formatClock(r.TimeLabel, v.steps.Use12HourClock)
	tags := Div().Set(clsAsideSlotTags.AsAttr())
	if it.NewTime > 0 {
		when += " → " + formatClock(v.zone.Clock(time.Unix(it.NewTime)), v.steps.Use12HourClock)
	} else {
		tags.Child(Span().Set(clsAsideTagDanger.AsAttr()).Text(lang.Translate(lang.Text(it.Reason)).String()))
	}
	return Button().Attr("type", "button").
		Set(clsAsideSlotRow.AsAttr()).
		Key("move:"+it.ReservationId+":"+fmt.Convert(it.NewTime).String()).
		BindStateFunc(widget.Selected, func() bool { return v.move.editing == it.ReservationId }).
		Child(
			Strong().Set(clsAsideSlotTime.AsAttr()).Text(when),
			Div().Set(clsAsideSlotBody.AsAttr()).Child(
				Span().Set(clsAsideSlotName.AsAttr()).Text(input.FormatName(r.PatientName)),
				Span().Set(clsAsideSlotMeta.AsAttr()).Text(r.ServiceName),
			),
			tags,
		).
		OnClick(func(Event) {
			v.move.editing = it.ReservationId
			v.rebuildReview()
		})
}

// alternativeSlots son las horas libres del día de destino del profesional que se está viendo, menos las ya ofrecidas
// a otra reserva del lote. Si no hay un profesional elegido no hay lista de horas y la fila no ofrece alternativas.
func (v *DeskView) alternativeSlots() []*Element {
	r, ok := v.reservationOf(v.move.editing)
	offer, hasOffer := v.currentOffer()
	if !ok || !hasOffer || r.StaffId != offer.StaffId {
		return nil
	}
	dayFrom, dayTo, err := v.zone.Day(v.move.day)
	if err != nil {
		return nil
	}
	var rows []*Element
	for _, sl := range v.slots {
		if sl.Taken || sl.StartUtc < dayFrom || sl.StartUtc >= dayTo || v.offeredToOther(int64(sl.StartUtc)) {
			continue
		}
		slot := sl
		clock := formatClock(v.zone.Clock(slot.StartUtc), v.steps.Use12HourClock)
		rows = append(rows, Button().Attr("type", "button").
			Set(clsAsideSlotFree.AsAttr()).
			Key("alt:"+fmt.Convert(int64(slot.StartUtc)).String()).
			Child(Strong().Set(clsAsideSlotTime.AsAttr()).Text(clock)).
			OnClick(func(Event) { v.chooseMoveTime(int64(slot.StartUtc)) }))
	}
	return rows
}

func (v *DeskView) offeredToOther(start int64) bool {
	for _, it := range v.move.items {
		if it.ReservationId != v.move.editing && it.NewTime == start {
			return true
		}
	}
	return false
}

func (v *DeskView) chooseMoveTime(start int64) {
	for i := range v.move.items {
		if v.move.items[i].ReservationId == v.move.editing {
			v.move.items[i].NewTime, v.move.items[i].Reason = start, ""
		}
	}
	v.move.editing = ""
	v.rebuildMoveBar()
	v.rebuildReview()
}

// confirmMove envía la orden: el módulo crea las reservas nuevas y marca las originales en una sola transacción.
// Las que no tienen hora propuesta no se envían y quedan como estaban.
func (v *DeskView) confirmMove() {
	order := &ab.ReservationMove{Id: v.ids.NewID()}
	for _, it := range v.move.items {
		if it.NewTime > 0 {
			order.Items = append(order.Items, ab.ReservationMoveItem{ReservationId: it.ReservationId, NewId: v.ids.NewID(), NewTime: it.NewTime})
		}
	}
	if len(order.Items) == 0 {
		return
	}
	v.busy.Set(true)
	createOne(v.caller, order, &ab.ReservationMove{}, func(err error) {
		v.busy.Set(false)
		if err != nil {
			v.notifyErr(err)
			return
		}
		v.notifyText(msgtype.Success, textMoveDone)
		v.endMove()
		v.reloadAgenda()
	})
}
