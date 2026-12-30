package ui

import (
	ab "github.com/cerover/appointment_booking"
	"webtyp.com/components/listselect"
	"webtyp.com/components/rowmenu"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/check"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/time"
	"webtyp.com/widget"
)

// Horas que recepción se guarda (el «no dar» de siempre): se bloquean desde el ⋮ de una hora libre, una o varias a la
// vez, se ven en la lista del día en su hora y se liberan desde su propio ⋮.

const (
	PartAsideSlotBlocked = widget.Part("slot-blocked")
	PartAsideBlockBar    = widget.Part("block-bar")
	PartAsideBlockSave   = widget.Part("block-save")
	PartAsideBlockLeave  = widget.Part("block-leave")
)

var (
	clsAsideSlotBlocked = NameDeskAside.Class(PartAsideSlotBlocked)
	clsAsideBlockBar    = NameDeskAside.Class(PartAsideBlockBar)
	clsAsideBlockSave   = NameDeskAside.Class(PartAsideBlockSave)
	clsAsideBlockLeave  = NameDeskAside.Class(PartAsideBlockLeave)
)

const (
	TextBlockOne   lang.Text = "Block this time"
	TextBlockMany  lang.Text = "Block several…"
	TextBlockSave  lang.Text = "Block"
	TextBlockFree  lang.Text = "Release this time"
	textBlockLeave lang.Text = "Leave without blocking"
	textBlocked    lang.Text = "Blocked by reception"
	textBlockUntil lang.Text = "Until"
	textBlockDone  lang.Text = "Time blocked"
	textBlockFreed lang.Text = "Time released"
)

// deskBlock es el estado de las horas bloqueadas por recepción.
type deskBlock struct {
	rows []ab.WorkCalendarException // las del día y profesional que se miran
	mode listselect.Mode            // «Bloquear varias…»: se marcan horas libres
	seq  int                        // la última lectura pedida: una respuesta atrasada no pisa a la vigente
}

func (v *DeskView) initBlock() {
	v.block.mode.Mark = check.Ref
}

// blocking: se están marcando horas libres para bloquearlas.
func (v *DeskView) blocking() bool { return v.block.mode.On().Get() }

// reloadBlocked trae las horas bloqueadas del día. Sin profesional elegido no hay de quién mostrarlas, igual que con
// las horas libres.
func (v *DeskView) reloadBlocked() {
	v.block.seq++
	seq := v.block.seq
	v.block.rows = nil
	day, err := time.ParseDateUTC(v.selectedDay)
	if v.staffID == "" || err != nil {
		return
	}
	list := ab.WorkCalendarExceptionList{}
	filter := &ab.WorkCalendarException{StaffId: v.staffID, SpecificDate: day}
	readFiltered(v.caller, &ab.WorkCalendarException{}, filter, &list, func(err error) {
		if seq != v.block.seq {
			return
		}
		if err != nil {
			v.notifyErr(err)
			return
		}
		for _, x := range list {
			if x.ExceptionType == ab.ExcBlockedByDesk {
				v.block.rows = append(v.block.rows, *x)
			}
		}
		v.rebuildDayView()
	})
}

// freeSlotKey es la clave de una hora libre: la de su fila y la de su marca.
func freeSlotKey(sl ab.BookableSlot) string {
	return "free:" + fmt.Convert(int64(sl.StartUtc)).String()
}

// dayFreeSlots son las horas libres que la lista del día muestra, en su orden.
func (v *DeskView) dayFreeSlots() []ab.BookableSlot {
	from, to, err := v.zone.Day(v.selectedDay)
	if err != nil {
		return nil
	}
	var out []ab.BookableSlot
	for _, sl := range v.slots {
		if !sl.Taken && sl.StartUtc >= from && sl.StartUtc < to {
			out = append(out, sl)
		}
	}
	return out
}

// freeSlotKeys son sus claves; leer slotsList hace que el contador «k / N» se recalcule cuando la lista cambia.
func (v *DeskView) freeSlotKeys() []string {
	_ = v.slotsList.Get()
	var keys []string
	for _, sl := range v.dayFreeSlots() {
		keys = append(keys, freeSlotKey(sl))
	}
	return keys
}

// freeSlotMenu es el ⋮ de una hora libre.
func (v *DeskView) freeSlotMenu(sl ab.BookableSlot) *rowmenu.RowMenu {
	return &rowmenu.RowMenu{Items: []rowmenu.Item{
		{Label: TextBlockOne, Pick: func() { v.blockSlots([]ab.BookableSlot{sl}) }},
		{Label: TextBlockMany, Pick: func() { v.startBlocking(freeSlotKey(sl)) }},
	}}
}

// startBlocking abre el modo de marcar horas, con la elegida ya marcada.
func (v *DeskView) startBlocking(key string) {
	if v.reservationOpen() {
		v.clearSelection()
	}
	v.block.mode.SetOn(true)
	v.block.mode.CheckAll([]string{key})
	v.rebuildDayView()
}

func (v *DeskView) endBlocking() {
	v.block.mode.SetOn(false)
	v.rebuildDayView()
}

// blockMarked bloquea las horas marcadas.
func (v *DeskView) blockMarked() {
	var marked []ab.BookableSlot
	for _, sl := range v.dayFreeSlots() {
		if v.block.mode.IsChecked(freeSlotKey(sl)) {
			marked = append(marked, sl)
		}
	}
	v.blockSlots(marked)
}

// blockSlots guarda un bloqueo por hora, todos en la misma llamada (o se guardan todos o ninguno): así cada hora se
// libera después por separado.
func (v *DeskView) blockSlots(slots []ab.BookableSlot) {
	day, err := time.ParseDateUTC(v.selectedDay)
	offer, ok := v.currentOffer()
	if err != nil || !ok || len(slots) == 0 || v.busy.Get() {
		return
	}
	records := make([]model.Model, 0, len(slots))
	for _, sl := range slots {
		start := int64(v.zone.Minutes(sl.StartUtc))
		records = append(records, &ab.WorkCalendarException{
			Id: v.ids.NewID(), StaffId: offer.StaffId, SpecificDate: day, ExceptionType: ab.ExcBlockedByDesk,
			StartTime: start, EndTime: start + offer.DurationMin,
		})
	}
	v.busy.Set(true)
	v.caller.Call(operation(&ab.WorkCalendarException{}, model.Create), &crud.CreateArgs{Records: records}, nil, func(err error) {
		v.busy.Set(false)
		if errMatches(err, ab.ErrSlotTaken) { // otro la reservó mientras tanto: la lista muestra lo que hay ahora
			v.notifyText(msgtype.Warning, textTimeJustTaken)
		} else if err != nil {
			v.notifyErr(err)
		} else {
			v.block.mode.SetOn(false)
			v.notifyText(msgtype.Success, textBlockDone)
		}
		v.reloadAgenda()
	})
}

// releaseBlocked devuelve la hora a la agenda.
func (v *DeskView) releaseBlocked(id string) {
	deleteOne(v.caller, &ab.WorkCalendarException{}, id, func(err error) {
		if err != nil {
			v.notifyErr(err)
		} else {
			v.notifyText(msgtype.Success, textBlockFreed)
		}
		v.reloadAgenda()
	})
}

// buildBlockedRow es la fila de una hora bloqueada: apagada, sin nada que abrir; lo único que se hace con ella está en su ⋮.
func (v *DeskView) buildBlockedRow(x ab.WorkCalendarException, start time.Unix) *Element {
	end := v.zone.Clock(start + time.Unix((x.EndTime-x.StartTime)*60))
	meta := lang.Translate(textBlockUntil).String() + " " + formatClock(end, v.steps.Use12HourClock)
	if n := noteText(x.Notes); n != "" {
		meta += " · " + n
	}
	idle := DeriveBool(func() bool { return !v.blocking() && !v.move.mode.On().Get() })
	menu := &rowmenu.RowMenu{Items: []rowmenu.Item{{Label: TextBlockFree, Pick: func() { v.releaseBlocked(x.Id) }}}}
	return Div().Set(clsAsideSlotBlocked.AsAttr()).Key("blocked:"+x.Id).Child(
		Strong().Set(clsAsideSlotTime.AsAttr()).Text(formatClock(v.zone.Clock(start), v.steps.Use12HourClock)),
		Div().Set(clsAsideSlotBody.AsAttr()).Child(
			Span().Set(clsAsideSlotName.AsAttr()).Text(lang.Translate(textBlocked).String()),
			Span().Set(clsAsideSlotMeta.AsAttr()).Text(meta),
		),
		Show(idle, func() *Element { return menu.Render() }),
	)
}

// blockBar es la barra de «Bloquear varias…»: cuántas se van a bloquear y la salida.
func (v *DeskView) blockBar() *Element {
	none := func() bool {
		_ = v.block.mode.Changed().Get()
		return v.block.mode.Count() == 0 || v.busy.Get()
	}
	return Div().Set(clsAsideBlockBar.AsAttr()).Child(
		Button().Attr("type", "button").Set(clsAsideBlockLeave.AsAttr()).
			Text(lang.Translate(textBlockLeave).String()).
			OnClick(func(Event) { v.endBlocking() }),
		Button().Attr("type", "button").Set(clsAsideBlockSave.AsAttr()).
			BindAttrBool("disabled", DeriveBool(none)).
			BindTextFunc(func() string {
				_ = v.block.mode.Changed().Get()
				return lang.Translate(TextBlockSave).String() + " " + fmt.Convert(v.block.mode.Count()).String()
			}).
			OnClick(func(Event) { v.blockMarked() }),
	)
}
