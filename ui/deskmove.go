package ui

import (
	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/listselect"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/calendar"
	"webtyp.com/icons/undo"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/svg"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// Partes de la barra de acciones del traslado de reservas (columna de horas del mesón).
const (
	PartAsideMoveBar    = widget.Part("move-bar")
	PartAsideMoveHint   = widget.Part("move-hint")
	PartAsideMoveFooter = widget.Part("move-footer")
	PartAsideMoveAction = widget.Part("move-action")
	PartAsideMoveIcon   = widget.Part("move-icon")
)

var (
	clsAsideMoveBar    = NameDeskAside.Class(PartAsideMoveBar)
	clsAsideMoveHint   = NameDeskAside.Class(PartAsideMoveHint)
	clsAsideMoveFooter = NameDeskAside.Class(PartAsideMoveFooter)
	clsAsideMoveAction = NameDeskAside.Class(PartAsideMoveAction)
	clsAsideMoveIcon   = NameDeskAside.Class(PartAsideMoveIcon)
)

const (
	textMoveEnter    lang.Text = "Select reservations to change their day"
	textMoveCommit   lang.Text = "Change the day of the marked reservations"
	textMoveHint     lang.Text = "Pick the new day in the calendar"
	textMoveTo       lang.Text = "Move to"
	textMoveConfirm  lang.Text = "Confirm the new days and times"
	textMovePickTime lang.Text = "Pick another time"
	textMoveDone     lang.Text = "Reservations moved"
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
	editing string       // reserva cuya hora se está eligiendo de nuevo
	bar     *SignalNodes // la indicación de arriba (elige el día)
	// El pie (botones de icono, como el de la lista de servicios): qué botones se ven, su texto y si el principal está apagado.
	commitOn, cancelOn, commitOff *SignalBool
	commitTip, cancelTip          *SignalString
	header                        *SignalBool // el contador «k / N» se ve al elegir, no al revisar la propuesta
}

// deskMoveFooter es el pie de la tarjeta derecha: los botones del traslado de reservas.
type deskMoveFooter struct {
	Element
	desk *DeskView
}

func (v *DeskView) initMove() {
	v.move.bar = NewNodes()
	v.move.commitOn, v.move.cancelOn, v.move.commitOff = NewBool(false), NewBool(false), NewBool(false)
	v.move.commitTip, v.move.cancelTip = NewString(""), NewString("")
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

// iconButton es un botón de icono del pie: el mismo recorte (Primary, mismo alto, mismo icono) que el pie de la lista de
// servicios (crudview). Se arma una sola vez; lo que cambia con el paso (el texto que explica el botón al pasar el
// cursor y si está habilitado) viaja por señales, no reconstruyendo el botón.
func iconButton(icon svg.Icon, tip *SignalString, off *SignalBool, on func()) *Element {
	b := Button().Attr("type", "button").Set(clsAsideMoveAction.AsAttr()).
		BindAttr("title", tip).BindAttr("aria-label", tip).
		Child(icon.Render(string(clsAsideMoveIcon)))
	if off != nil {
		b.BindAttrBool("disabled", off)
	}
	return b.OnClick(func(Event) { on() })
}

func (f *deskMoveFooter) Render() *Element {
	m := &f.desk.move
	return Div().Set(clsAsideMoveFooter.AsAttr()).Child(
		Show(m.commitOn, func() *Element { return iconButton(calendar.Ref, m.commitTip, m.commitOff, f.desk.commitMove) }),
		Show(m.cancelOn, func() *Element { return iconButton(undo.Ref, m.cancelTip, nil, f.desk.endMove) }),
	)
}

// commitMove es lo que hace el botón principal del pie según el paso: abrir la selección, pedir el día de destino o
// confirmar la propuesta.
func (v *DeskView) commitMove() {
	switch {
	case v.move.stage == moveReview:
		v.confirmMove()
	case v.move.mode.On().Get():
		v.beginPickDay()
	default:
		// Las reservas que ya no caben en la agenda quedan marcadas de entrada: es lo que casi siempre se quiere mover.
		v.startMove(v.conflictedIDs())
	}
}

// rebuildMoveBar redibuja la indicación de arriba y deja el pie al día según el paso del traslado.
func (v *DeskView) rebuildMoveBar() {
	if v.move.bar == nil {
		return
	}
	v.move.header.Set(v.move.mode.On().Get() && v.move.stage != moveReview)
	var hint []*Element
	commit, cancel, off := false, v.move.mode.On().Get(), false
	tip := textMoveEnter
	suffix := ""
	switch {
	case v.move.stage == movePickDay:
		hint = []*Element{Span().Set(clsAsideMoveHint.AsAttr()).Key("hint").Text(lang.Translate(textMoveHint).String())}
		cancel = true
	case v.move.stage == moveReview:
		ready := 0
		for _, it := range v.move.items {
			if it.NewTime > 0 {
				ready++
			}
		}
		commit, cancel, off, tip, suffix = true, true, ready == 0, textMoveConfirm, " ("+fmt.Convert(ready).String()+")"
	case v.move.mode.On().Get():
		n := v.move.mode.Count()
		commit, off, tip, suffix = true, n == 0, textMoveCommit, " ("+fmt.Convert(n).String()+")"
	default:
		commit = len(v.movableIDs()) > 0
	}
	v.move.bar.Set(hint)
	v.move.commitTip.Set(lang.Translate(tip).String() + suffix)
	v.move.cancelTip.Set(lang.Translate(textResCancel).String())
	v.move.commitOff.Set(off)
	v.move.commitOn.Set(commit)
	v.move.cancelOn.Set(cancel)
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
