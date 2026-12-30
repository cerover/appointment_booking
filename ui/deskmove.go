package ui

import (
	ab "github.com/cerover/appointment_booking"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/crudfooter"
	"webtyp.com/components/listselect"
	"webtyp.com/components/selectsearch"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/calendar"
	"webtyp.com/icons/circleinfo"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// PartAsideInfo es la (i) del contador: dice qué hacer según el estado, sin ocupar una línea propia.
const (
	PartAsideInfo     = widget.Part("info")
	PartAsideInfoIcon = widget.Part("info-icon")
)

var (
	clsAsideInfo     = NameDeskAside.Class(PartAsideInfo)
	clsAsideInfoIcon = NameDeskAside.Class(PartAsideInfoIcon)
)

const (
	textMoveEnter     lang.Text = "Select reservations to change their day"
	textMoveHint      lang.Text = "Pick the new day in the calendar"
	textMoveTo        lang.Text = "Move to"
	textSameStaff     lang.Text = "Same professional"
	textMoveConfirm   lang.Text = "Confirm the new days and times"
	textMovePickTime  lang.Text = "Pick another time"
	textMoveDone      lang.Text = "Reservations moved"
	textMoveOne       lang.Text = "Change day or time…"
	textMovedOne      lang.Text = "Reservation moved"
	textMoveTaken     lang.Text = "The reservation was not changed: that time was taken in the meantime"
	textMoveFailed    lang.Text = "The reservation could not be changed"
	textCancelEnter   lang.Text = "Select reservations to cancel"
	textCancelMarked  lang.Text = "Cancel the marked reservations"
	textCancelDone    lang.Text = "Reservations cancelled"
	textNeedPatient   lang.Text = "Search for a patient to confirm the time"
	textPickFreeTime  lang.Text = "Pick a free time to start a reservation"
	textDiscardNew    lang.Text = "Discard the new reservation"
	textCloseRes      lang.Text = "Close the reservation without saving"
	textCancelThis    lang.Text = "Cancel this reservation"
	textNothingCancel lang.Text = "Nothing to cancel yet"
	textLeaveCancel   lang.Text = "Leave without cancelling"
	textLeaveMove     lang.Text = "Leave without changing the day"
)

// moveStage es el paso del traslado: sin propuesta o revisando la propuesta. Elegir el día de destino no es un paso
// aparte: es tocar el calendario con reservas marcadas.
type moveStage int

const (
	moveIdle moveStage = iota
	moveReview
)

// deskMove es el estado de las operaciones sobre varias reservas del día (cancelar, pasar a otro día) y de las señales
// que gobiernan el pie. La selección múltiple es listselect.Mode, la misma pieza que usa la lista de servicios, y el
// pie es crudfooter, el mismo que dibuja crudview: aquí solo se dice qué significa cada pulsación.
type deskMove struct {
	mode      listselect.Mode
	stage     moveStage
	ids       []string // reservas elegidas, fijadas al pedir la propuesta
	day       string   // día de destino
	items     []ab.ReservationMoveItem
	editing   string                     // reserva cuya hora se está eligiendo de nuevo
	slots     []ab.BookableSlot          // horas libres del día de destino para la reserva cuya hora se elige (su servicio y profesional)
	single    bool                       // «Cambiar día u hora…» de una sola reserva: no se marcan otras y elegir hora mueve al instante
	openID    *SignalString              // id de la reserva abierta
	prevStaff string                     // el profesional de la propuesta vigente, para volver si el servidor rechaza el nuevo
	staff     string                     // profesional destino ("" = cada reserva sigue con el suyo)
	picker    *selectsearch.SelectSearch // elige el profesional destino al revisar la propuesta
	picking   *SignalBool                // el selector se ve solo al revisar
	hint      lang.Text                  // qué hacer ahora; lo dice la (i) del contador
	hintTip   *SignalString              // la misma frase, para pasar el cursor
	header    *SignalBool                // el contador «k / N» se ve al elegir, no al revisar la propuesta
	footerOn  *SignalBool                // el pie se ve solo si hay algo que confirmar (borrador, selección o propuesta); lo demás se hace desde el ⋮ de cada fila

	// Señales del pie (crudfooter): el modo y lo que cada botón necesita saber.
	kind                                                                      *SignalString
	saveOff, composing, open, hasRows, hasMulti, hasChecked, hasEdits, saveOn *SignalBool
	tips                                                                      crudfooter.Tips
}

func (v *DeskView) initMove() {
	m := &v.move
	m.hintTip = NewString("")
	m.picking = NewBool(false)
	m.footerOn = NewBool(false)
	m.picker = &selectsearch.SelectSearch{
		Placeholder: textSameStaff,
		Clearable:   true,
		OnSelect: func(id, _ string) {
			v.move.prevStaff, v.move.staff = v.move.staff, id
			if v.move.stage == moveReview { // la propuesta se pide de nuevo con el profesional elegido
				v.proposeMoveTo(v.move.day)
			}
		},
	}
	m.picker.Init(nil)
	m.header = NewBool(false)
	m.kind = NewString(crudfooter.ModeNormal)
	m.saveOff = NewBool(false)
	m.composing, m.open, m.hasRows, m.hasMulti = NewBool(false), NewBool(false), NewBool(false), NewBool(false)
	m.hasChecked, m.hasEdits, m.saveOn = NewBool(false), NewBool(false), NewBool(false)
	m.tips = crudfooter.Tips{Toggle: NewString(""), Delete: NewString(""), Edit: NewString(""), Save: NewString("")}
	m.openID = NewString("")
	m.mode.Mark = calendar.Ref // la marca dice «pasar a otro día», no «editar»
	m.mode.Selected = m.openID // «1 / N» cuando hay una reserva abierta fuera de los modos de selección
	m.mode.Selectable = func(id string) bool {
		r, ok := v.reservationOf(id)
		return ok && movableStatus(r.Status)
	}
	m.mode.OnChange = func(int) { v.syncFooter() }
}

// footer arma el pie estándar con las acciones del mesón: 🗑 cancela reservas, ＋/↺ crea o deshace, ✏ pasa reservas a
// otro día y ✔ guarda la reserva abierta.
func (v *DeskView) footer() *Element {
	m := &v.move
	f := &crudfooter.CrudFooter{
		Host: NameDeskAside, NamePrefix: "desk-",
		Mode:       m.kind,
		HasChecked: m.hasChecked, HasEdits: m.hasEdits, SaveOn: m.saveOn, SaveOff: m.saveOff,
		Active:    m.open.Get,
		CanCreate: false, NoNew: true, CanDelete: true, CanBulkEdit: true,
		Tips:       &m.tips,
		SetMode:    v.setFooterMode,
		Toggle:     v.clearSelection,
		BulkDelete: v.cancelMarked,
		BulkEdit:   v.confirmMove,
		Save:       v.save,
	}
	return f.Render()
}

// reservationOpen: hay una reserva abierta (existente o un borrador sobre una hora libre).
func (v *DeskView) reservationOpen() bool { return v.editingID != "" || v.slotUTC > 0 }

// movableStatus: solo una reserva viva y sin atender se puede cancelar o pasar a otro día.
func movableStatus(status string) bool {
	return status == ab.StatusBooked || status == ab.StatusWaiting || status == ab.StatusConflicted
}

// shownIDs son todas las reservas que la lista muestra, marcables o no: el contador «k / N» cuenta lo que se ve.
func (v *DeskView) shownIDs() []string {
	_ = v.slotsList.Get()
	ids := make([]string, 0, len(v.dayRes))
	for _, r := range v.dayRes {
		ids = append(ids, r.Id)
	}
	return ids
}

// markableIDs son las reservas del día que se pueden marcar, en el orden de la lista. Leer slotsList hace que el
// contador «k / N» se recalcule cada vez que cambia la lista.
func (v *DeskView) markableIDs() []string {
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

// readyCount es cuántas reservas de la propuesta tienen hora nueva.
func (v *DeskView) readyCount() int {
	n := 0
	for _, it := range v.move.items {
		if it.NewTime > 0 {
			n++
		}
	}
	return n
}

// syncFooter deja el pie y la indicación de arriba al día según lo que se está haciendo: es el único lugar que
// traduce el estado del mesón a las señales de crudfooter.
func (v *DeskView) syncFooter() {
	m := &v.move
	if m.hintTip == nil {
		return
	}
	kind := m.kind.Get()
	markable := len(v.markableIDs())
	loaded := v.editingID != ""
	m.composing.Set(!loaded && v.slotUTC > 0)
	m.open.Set(v.reservationOpen()) // señal: los botones se vuelven a evaluar al abrir o soltar una reserva
	m.hasRows.Set(markable > 0)
	m.hasMulti.Set(markable > 0) // un lote de una reserva también vale
	m.hasChecked.Set(m.mode.Count() > 0)
	m.hasEdits.Set(m.stage == moveReview && v.readyCount() > 0)
	m.saveOn.Set(v.reservationOpen() && kind == crudfooter.ModeNormal)
	needPatient := !loaded && v.patientID == "" // una hora elegida sin paciente: ✔ aparece apagado hasta buscarlo
	m.saveOff.Set(needPatient)
	m.openID.Set(v.editingID)
	m.picking.Set(m.stage == moveReview)
	m.footerOn.Set(m.composing.Get() || m.mode.On().Get() || m.stage != moveIdle || kind != crudfooter.ModeNormal)
	m.header.Set(m.stage != moveReview && !v.blocking()) // el contador nunca desaparece: cuenta lo que la lista muestra

	var hint lang.Text
	say := func(t lang.Text) { hint = t }
	tr := func(s *SignalString, t lang.Text) { s.Set(lang.Translate(t).String()) }
	// Cada botón dice lo que hace AHORA. Los casos: nada abierto, un borrador sobre una hora libre, una reserva
	// existente abierta, el modo de cancelar y el modo de cambiar de día (sin marcas, con marcas, revisando).
	switch kind {
	case crudfooter.ModeDelete:
		tr(m.tips.Toggle, textLeaveCancel)
		if m.mode.Count() == 0 {
			say(textCancelEnter)
			tr(m.tips.Delete, textCancelEnter)
		} else {
			say(textCancelMarked)
			tr(m.tips.Delete, textCancelMarked)
		}
	case crudfooter.ModeEdit:
		tr(m.tips.Toggle, textLeaveMove)
		switch {
		case m.stage == moveReview:
			tr(m.tips.Edit, textMoveConfirm)
		case m.mode.Count() == 0:
			say(textMoveEnter)
			tr(m.tips.Edit, textMoveEnter)
		default:
			say(textMoveHint)
			tr(m.tips.Edit, textMoveHint)
		}
	default:
		switch {
		case loaded:
			say(textDeskSaveChanges)
			tr(m.tips.Toggle, textCloseRes)
			tr(m.tips.Delete, textCancelThis)
		case v.slotUTC > 0:
			if v.patientID == "" {
				say(textNeedPatient)
			} else {
				say(textDeskSave)
			}
			tr(m.tips.Toggle, textDiscardNew)
			tr(m.tips.Delete, textNothingCancel)
		default:
			say(textPickFreeTime)
			tr(m.tips.Toggle, textPickFreeTime)
			tr(m.tips.Delete, textCancelEnter)
			tr(m.tips.Edit, textMoveEnter)
		}
	}
	switch {
	case needPatient:
		tr(m.tips.Save, textNeedPatient)
	case loaded:
		tr(m.tips.Save, textDeskSaveChanges)
	default:
		tr(m.tips.Save, textDeskSave)
	}
	m.hint = hint
	m.hintTip.Set(lang.Translate(hint).String())
}

// setFooterMode entra a un modo de selección o vuelve a la lista normal. Entrar suelta la reserva abierta: el
// formulario no puede quedar a medias mientras se marcan filas, igual que en cualquier otra lista.
func (v *DeskView) setFooterMode(kind string) {
	if kind == crudfooter.ModeNormal {
		v.endMove()
		return
	}
	if v.reservationOpen() {
		v.clearSelection()
	}
	v.startMode(kind, v.conflictedIDsFor(kind))
}

// conflictedIDsFor: las reservas que ya no caben en la agenda quedan marcadas de entrada al pasar de día: es lo que
// casi siempre se quiere mover.
func (v *DeskView) conflictedIDsFor(kind string) []string {
	if kind == crudfooter.ModeEdit {
		return v.conflictedIDs()
	}
	return nil
}

// startMode abre el modo de selección; preselect (si trae algo) deja esas reservas ya marcadas.
func (v *DeskView) startMode(kind string, preselect []string) {
	v.move.kind.Set(kind)
	v.move.mode.SetDanger(kind == crudfooter.ModeDelete)
	v.move.mode.SetOn(true)
	if len(preselect) > 0 {
		v.move.mode.CheckAll(preselect)
	}
	if kind == crudfooter.ModeEdit {
		v.rebuildCalendar(v.moveOccupation())
	}
	v.syncFooter()
}

// startMoveOne: «Cambiar día u hora…» del ⋮. El mismo traslado que el de varias, con esa reserva marcada y sola.
func (v *DeskView) startMoveOne(id string) {
	if v.reservationOpen() {
		v.clearSelection()
	}
	v.move.single = true
	v.startMode(crudfooter.ModeEdit, []string{id})
	v.rebuildDayView() // las demás tarjetas pierden la casilla y se atenúan: solo se mueve esta
	// Los filtros pasan a la especialidad, el servicio y el profesional de la reserva: el calendario muestra los días
	// que ese profesional atiende y su ocupación, no todos los días abiertos.
	if r, ok := v.reservationOf(id); ok {
		v.specialty, v.serviceID, v.staffID = r.Specialty, r.ServiceId, r.StaffId
		v.syncCooperativeFilters()
		v.reloadAgenda()
	}
}

// moveOneTo propone pasar la reserva que se está moviendo sola a la hora libre start del día que se ve en la lista:
// la propuesta se revisa y el ✔ del pie la confirma, como al elegir otro día en el calendario (D11).
func (v *DeskView) moveOneTo(start int64) {
	ids := v.move.mode.CheckedIDs(v.markableIDs())
	if len(ids) != 1 {
		return
	}
	v.move.ids = ids
	v.move.day, v.move.editing, v.move.stage = v.selectedDay, "", moveReview
	v.move.items = []ab.ReservationMoveItem{{ReservationId: ids[0], NewTime: start}}
	v.move.picker.SetOptions(v.staffChoices())
	v.move.picker.Select(v.move.staff)
	v.syncFooter()
	v.rebuildReview()
}

// cancelMarked cancela las reservas marcadas: una sola llamada con el lote, el estado pasa a CANCELLED.
func (v *DeskView) cancelMarked() {
	ids := v.move.mode.CheckedIDs(v.markableIDs())
	if len(ids) == 0 {
		return
	}
	rec := &ab.Reservation{Status: ab.StatusCancelled}
	v.busy.Set(true)
	v.caller.Call(operation(rec, model.Update),
		&crud.UpdateArgs{IDs: ids, Fields: []string{ab.Reservation_.Status}, Record: rec},
		nil, func(err error) {
			v.busy.Set(false)
			if err != nil {
				v.notifyErr(err)
				return
			}
			v.notifyText(msgtype.Success, textCancelDone)
			v.endMove()
			v.reloadAgenda()
		})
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

// staffChoices son los profesionales que ofrecen TODOS los servicios de las reservas del lote: los únicos a los que
// se puede pasar el lote entero. Uno que no ofrece alguno no aparece, y el servidor igual lo rechaza si llegara.
func (v *DeskView) staffChoices() []selectsearch.SsOption {
	var services []string
	for _, id := range v.move.ids {
		if r, ok := v.reservationOf(id); ok && !hasOptionID(serviceKeys(services), r.ServiceId) {
			services = append(services, r.ServiceId)
		}
	}
	var out []selectsearch.SsOption
	for _, o := range v.offers {
		if hasOptionID(out, o.StaffId) {
			continue
		}
		all := true
		for _, s := range services {
			if !v.staffOffers(o.StaffId, s) {
				all = false
				break
			}
		}
		if all {
			out = append(out, selectsearch.SsOption{ID: o.StaffId, Label: input.FormatName(o.StaffName)})
		}
	}
	return out
}

func serviceKeys(ids []string) []selectsearch.SsOption {
	out := make([]selectsearch.SsOption, len(ids))
	for i, id := range ids {
		out[i] = selectsearch.SsOption{ID: id}
	}
	return out
}

func (v *DeskView) staffOffers(staffId, serviceId string) bool {
	for _, o := range v.offers {
		if o.StaffId == staffId && o.ServiceId == serviceId {
			return true
		}
	}
	return false
}

// endMove sale del traslado sin cambiar nada y vuelve a la lista normal del día.
func (v *DeskView) endMove() {
	v.move.stage, v.move.ids, v.move.items, v.move.editing, v.move.day, v.move.staff = moveIdle, nil, nil, "", "", ""
	v.move.single, v.move.slots = false, nil
	v.move.picker.Select("")
	v.move.kind.Set(crudfooter.ModeNormal)
	v.move.mode.SetDanger(false)
	v.move.mode.SetOn(false)
	v.rebuildCalendar(v.dayOccupation())
	if v.calendar.Selected.Get() != "" {
		v.calendar.Selected.Set(v.selectedDay) // la marca vuelve del día de destino al día que muestra la lista
	}
	v.rebuildDayView()
}

// proposeMoveTo pide al módulo la hora de cada reserva elegida en el día day y muestra la propuesta para revisarla.
func (v *DeskView) proposeMoveTo(day string) {
	if v.move.stage == moveIdle {
		v.move.ids = v.move.mode.CheckedIDs(v.markableIDs()) // la selección queda fija hasta confirmar o salir
	}
	if len(v.move.ids) == 0 {
		return
	}
	filter := &ab.ReservationMoveProposal{TargetDay: day, TargetStaffId: v.move.staff, ReservationIds: ab.JoinMoveIDs(v.move.ids)}
	list := ab.ReservationMoveProposalList{}
	v.busy.Set(true)
	readFiltered(v.caller, &ab.ReservationMoveProposal{}, filter, &list, func(err error) {
		v.busy.Set(false)
		if err != nil {
			v.move.staff = v.move.prevStaff // el rechazo (p. ej. no ofrece el servicio) deja la propuesta como estaba
			v.move.picker.Select(v.move.staff)
			v.notifyErr(err)
			return
		}
		if len(list) == 0 {
			return
		}
		v.move.day, v.move.items, v.move.editing, v.move.stage = day, list[0].Items, "", moveReview
		if v.move.single { // una sola reserva: sus horas libres del día se ven de una vez, sin tocar la fila
			v.editMoveTime(list[0].Items[0].ReservationId)
		}
		v.move.picker.SetOptions(v.staffChoices())
		v.move.picker.Select(v.move.staff)
		v.syncFooter()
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
	head := lang.Translate(textMoveTo).String() + " " + formatDateHuman(v.move.day)
	for _, o := range v.offers {
		if v.move.staff != "" && o.StaffId == v.move.staff {
			head += " · " + input.FormatName(o.StaffName)
			break
		}
	}
	v.slotsHead.Set(head)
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
		OnClick(func(Event) { v.editMoveTime(it.ReservationId) })
}

// editMoveTime abre la elección de hora de la reserva id: pide las horas libres del día de destino con su servicio y
// su profesional (o el profesional destino elegido), sin depender de los filtros de la agenda.
func (v *DeskView) editMoveTime(id string) {
	v.move.editing, v.move.slots = id, nil
	v.rebuildReview()
	r, ok := v.reservationOf(id)
	from, to, err := v.zone.Day(v.move.day)
	if !ok || err != nil {
		return
	}
	staff := r.StaffId
	if v.move.staff != "" {
		staff = v.move.staff
	}
	filter := &ab.BookableSlot{ServiceId: r.ServiceId, StaffId: staff, From: int64(from), To: int64(to)}
	list := ab.BookableSlotList{}
	readFiltered(v.caller, &ab.BookableSlot{}, filter, &list, func(err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		if v.move.editing != id {
			return // ya se eligió otra reserva
		}
		for _, it := range list {
			v.move.slots = append(v.move.slots, *it)
		}
		v.rebuildReview()
	})
}

// alternativeSlots son las horas libres del día de destino para la reserva que se está editando, menos las ya
// ofrecidas a otra reserva del lote.
func (v *DeskView) alternativeSlots() []*Element {
	var rows []*Element
	for _, sl := range v.move.slots {
		if sl.Taken || v.offeredToOther(int64(sl.StartUtc)) {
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
	v.syncFooter()
	v.rebuildReview()
}

// confirmMove (✔ del pie) mueve las reservas con hora nueva y deja «DESHACER» unos segundos (undobar, D9): la orden
// se envía cuando vence el plazo, una fila de reservation_move por reserva en una sola llamada, que crud crea en una
// transacción (si una no cabe, ninguna cambia). Las que no tienen hora propuesta no se envían y quedan como estaban.
func (v *DeskView) confirmMove() {
	var order []model.Model
	for _, it := range v.move.items {
		if it.NewTime > 0 {
			order = append(order, &ab.ReservationMove{Id: v.ids.NewID(), ReservationId: it.ReservationId, NewId: v.ids.NewID(), NewTime: time.Unix(it.NewTime), TargetStaffId: v.move.staff})
		}
	}
	if len(order) == 0 {
		return
	}
	said := textMoveDone
	if len(order) == 1 {
		said = textMovedOne
	}
	v.endMove()
	v.undoBar.Queue(said, func() { v.sendMove(order) }, v.rebuildDayView)
}

// sendMove envía un traslado cuyo plazo de deshacer venció. Si falla, dice qué no se hizo, no el texto del servidor.
func (v *DeskView) sendMove(order []model.Model) {
	v.busy.Set(true)
	v.caller.Call(operation(order[0], model.Create), &crud.CreateArgs{Records: order}, &ab.ReservationMove{}, func(err error) {
		v.busy.Set(false)
		switch {
		case err == nil:
		case errMatches(err, ab.ErrSlotTaken):
			v.notifyText(msgtype.Error, textMoveTaken)
		default:
			v.notifyText(msgtype.Error, textMoveFailed)
		}
		v.reloadAgenda() // con el error, la lista vuelve a mostrar lo que el servidor tiene
	})
}

// infoButton es la (i) que va a la izquierda del contador «k / N»: al pasar el cursor o al tocarla dice qué hacer en el
// estado actual. El aviso va al canal de mensajes del panel, así no tapa la lista.
func (v *DeskView) infoButton() *Element {
	return Button().Attr("type", "button").Set(clsAsideInfo.AsAttr()).
		BindAttr("title", v.move.hintTip).BindAttr("aria-label", v.move.hintTip).
		Child(circleinfo.Ref.Render(string(clsAsideInfoIcon))).
		OnClick(func(Event) { v.notifyText(msgtype.Info, v.move.hint) })
}
