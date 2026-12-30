package buildassets

import (
	"github.com/cerover/appointment_booking/ui"
	"webtyp.com/components/crudfooter"
	crudfooterbuildassets "webtyp.com/components/crudfooter/buildassets"
	listselectbuildassets "webtyp.com/components/listselect/buildassets"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// scheduleCSS es el chrome de la pestaña "Schedule".
func scheduleCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ScheduleView{}).
		Root(
			widgetstyle.Fill(),
		).
		Part(ui.PartHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}

// serviceConfigCSS es el chrome de la pestaña "Services".
func serviceConfigCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ServiceConfigView{}).
		Root(
			widgetstyle.Fill(),
		).
		Part(ui.PartServiceHeader,
			widgetstyle.Row(widgetstyle.Space2),
			widgetstyle.CenterContent(),
		).
		Stylesheet()
}

// bookingFlowCSS es la reserva en 6 pasos: columna con aire, error y aviso
// visibles, formularios en columna, botón principal y panel final.
func bookingFlowCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.BookingFlow{}).
		// KeepSize: dentro del panel con scroll del shell, la reserva crece con
		// su contenido; si se encogiera, el calendario taparía los pasos de abajo.
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4), widgetstyle.KeepSize()).
		Part(ui.PartFlowStep, widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartFlowError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartFlowNotice, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartFlowField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(ui.PartFlowCheck, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartFlowInput, widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.ControlBox()).
		Part(ui.PartFlowActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartFlowAction, widgetstyle.Button(widgetstyle.Primary)).
		When(widget.Busy, ui.PartFlowAction, widgetstyle.As(widgetstyle.Inactive)).
		Part(ui.PartFlowTitle, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartFlowFinal, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space4)).
		Stylesheet()
}

// reservationsCSS es el estilo de la pantalla «Reservations» del mesón.
func reservationsCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.ReservationsView{}).
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4), widgetstyle.KeepSize()).
		Part(ui.PartResToolbar, widgetstyle.Row(widgetstyle.Space3), widgetstyle.CenterContent()).
		Part(ui.PartResList, widgetstyle.Stack(widgetstyle.Space2)).
		Part(ui.PartResRow, widgetstyle.Row(widgetstyle.Space3), widgetstyle.CenterContent(), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3)).
		Part(ui.PartResInfo, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Grow()).
		Part(ui.PartResTime, widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartResMeta, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartResStatus, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartResActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartResAction, widgetstyle.Button(widgetstyle.Subtle)).
		Part(ui.PartResEmpty, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartResError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Stylesheet()
}

// deskViewCSS es el estilo de la tarjeta izquierda del panel único de recepción (v3).
// La separación en dos tarjetas la dibuja platformd (PrimaryCard + SecondaryCard con view.SplitHalf).
func deskViewCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.DeskView{}).
		Root(widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Fill()).
		Part(ui.PartDeskBody, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Fill()).
		Part(ui.PartDeskTopBar, widgetstyle.Row(widgetstyle.Space2), widgetstyle.KeepSize()).
		Part(ui.PartDeskPatientBar, widgetstyle.Row(widgetstyle.Space2), widgetstyle.Grow()).
		Part(ui.PartDeskPatientChip, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Grow(), widgetstyle.As(widgetstyle.Panel), widgetstyle.Interactive(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(ui.PartDeskPatientBtn, widgetstyle.Button(widgetstyle.Subtle)).
		Part(ui.PartDeskViewer, widgetstyle.Stack(widgetstyle.SpaceNone), widgetstyle.Fill(), widgetstyle.HideOverflow()).
		Part(ui.PartDeskActions, widgetstyle.Row(widgetstyle.Space2), widgetstyle.KeepSize()).
		Part(ui.PartDeskToggle, widgetstyle.Row(widgetstyle.Space1), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.FontSize(widgetstyle.TextSm)).
		When(widget.Selected, ui.PartDeskToggle, widgetstyle.As(widgetstyle.AccentWash)).
		When(widget.Disabled, ui.PartDeskToggle, widgetstyle.As(widgetstyle.Inactive)).
		Part(ui.PartDeskPrimary, widgetstyle.Button(widgetstyle.Primary), widgetstyle.PushEnd()).
		When(widget.Busy, ui.PartDeskPrimary, widgetstyle.As(widgetstyle.Inactive)).
		Part(ui.PartDeskSubtle, widgetstyle.Button(widgetstyle.Subtle)).
		Part(ui.PartDeskSearch, widgetstyle.Grow()).
		Part(ui.PartDeskChipTop, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartDeskHistLink, widgetstyle.Button(widgetstyle.Bare), widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartDeskOpenForm, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Grow()).
		Part(ui.PartDeskInput, widgetstyle.As(widgetstyle.Field), widgetstyle.Width(widgetstyle.Full), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.ControlBox()).
		Stylesheet()
}

// deskAsideCSS es el estilo de la tarjeta derecha del panel único de recepción (v3).
func deskAsideCSS() *css.Stylesheet {
	s := widgetstyle.For(&ui.DeskAside{}).
		Root(widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Fill()).
		Part(ui.PartAsideFilters, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.KeepSize()).
		Part(ui.PartAsideFilterTop, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartAsideSpecChips, widgetstyle.Row(widgetstyle.Space1), widgetstyle.Grow()).
		Part(ui.PartAsideSpecChip, widgetstyle.As(widgetstyle.Panel), widgetstyle.Interactive(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space1), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.Grow()).
		When(widget.Selected, ui.PartAsideSpecChip, widgetstyle.As(widgetstyle.Accent)).
		Part(ui.PartAsideCoopGrid, widgetstyle.Stack(widgetstyle.Space2)).
		Part(ui.PartAsideAgenda, widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine(), widgetstyle.Fill()).
		On(css.Mobile, ui.PartAsideAgenda, widgetstyle.FixedGrid(1, widgetstyle.Space2), widgetstyle.FillAndGrow()).
		Part(ui.PartAsideCalendar, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Width(widgetstyle.Compact), widgetstyle.KeepSize(), widgetstyle.Fill(), widgetstyle.Scroll()).
		Part(ui.PartAsideSlotsCol, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Fill(), widgetstyle.Grow()).
		Part(ui.PartAsideSlotsHead, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.KeepSize(), widgetstyle.CenterContent()).
		Part(ui.PartAsideSlotsList, widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Grow(), widgetstyle.Scroll()).
		Part(ui.PartAsideSlotRow, widgetstyle.Anchor(), widgetstyle.PadEdge(widgetstyle.EdgeBottom, widgetstyle.Space3), widgetstyle.Row(widgetstyle.Space1), widgetstyle.OneLine(), widgetstyle.KeepSize(), widgetstyle.As(widgetstyle.Inset), widgetstyle.Interactive(widgetstyle.Inset), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		When(widget.Selected, ui.PartAsideSlotRow, widgetstyle.As(widgetstyle.Accent)).
		When(widget.Receded, ui.PartAsideSlotRow, widgetstyle.Recede(widgetstyle.Dim)).
		Part(ui.PartAsideSlotFree, widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine(), widgetstyle.As(widgetstyle.Field), widgetstyle.Interactive(widgetstyle.Field), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		When(widget.Selected, ui.PartAsideSlotFree, widgetstyle.As(widgetstyle.Accent)).
		// Una hora que recepción se guardó: apagada, no se abre; solo su ⋮ responde.
		Part(ui.PartAsideSlotBlocked, widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine(), widgetstyle.KeepSize(), widgetstyle.As(widgetstyle.Inactive), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(ui.PartAsideBlockBar, widgetstyle.Row(widgetstyle.Space2), widgetstyle.KeepSize()).
		Part(ui.PartAsideBlockLeave, widgetstyle.Button(widgetstyle.Subtle)).
		Part(ui.PartAsideBlockSave, widgetstyle.Button(widgetstyle.Primary), widgetstyle.PushEnd()).
		// La zona que abre la reserva: toda la fila menos el ⋮, sin superficie propia (la fila pinta el fondo).
		Part(ui.PartAsideSlotHit, widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine(), widgetstyle.As(widgetstyle.Bare), widgetstyle.Grow(), widgetstyle.TextStart()).
		Part(ui.PartAsideSlotCard, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.Grow()).
		Part(ui.PartAsideSlotMain, widgetstyle.Row(widgetstyle.Space2), widgetstyle.OneLine()).
		Part(ui.PartAsideSlotNote, widgetstyle.Row(widgetstyle.Space1), widgetstyle.OneLine(), widgetstyle.Width(widgetstyle.Full), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(ui.PartAsideSlotNoteIcon, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.KeepSize()).
		Part(ui.PartAsideSlotNoteText, widgetstyle.Grow(), widgetstyle.TextStart(), widgetstyle.Truncate()).
		// Del alto de una línea: la tarjeta no crece y el campo no llega al borde donde flota la condición.
		Part(ui.PartAsideSlotNoteInput, widgetstyle.As(widgetstyle.Field), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Width(widgetstyle.Full), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(ui.PartAsideSlotTime, widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.KeepSize()).
		Part(ui.PartAsideSlotBody, widgetstyle.Stack(widgetstyle.SpaceNone), widgetstyle.Grow(), widgetstyle.TextStart()).
		Part(ui.PartAsideSlotName, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.FontWeight(widgetstyle.WeightBold), widgetstyle.Truncate()).
		Part(ui.PartAsideSlotMeta, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.Truncate()).
		// Las etiquetas (condición, pagada…) flotan en el borde inferior derecho, como el RUT en Pacientes: no tapan texto.
		Part(ui.PartAsideSlotEdge, widgetstyle.Row(widgetstyle.Space1), widgetstyle.OneLine(), widgetstyle.KeepSize(), widgetstyle.OnEdge(widgetstyle.EdgeBottom, widgetstyle.SideEnd, widgetstyle.SpaceNone, widgetstyle.Space3)).
		Part(ui.PartAsideSlotTags, widgetstyle.Row(widgetstyle.Space1)).
		Part(ui.PartAsideTag, widgetstyle.As(widgetstyle.Panel), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(ui.PartAsideTagOk, widgetstyle.As(widgetstyle.Success), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		// Etiquetas opacas: flotan sobre el borde y cruzan dos fondos, un tinte translúcido (Wash) deja ver lo de atrás.
		Part(ui.PartAsideTagWarn, widgetstyle.As(widgetstyle.Warning), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartAsideTagDanger, widgetstyle.As(widgetstyle.Danger), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartAsideTagDone, widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(ui.PartAsideChange, widgetstyle.Stack(widgetstyle.SpaceNone), widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space1)).
		Part(ui.PartAsideHistBar, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartAsideHistList, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Scroll()).
		Part(ui.PartAsideHistRow, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.As(widgetstyle.Panel), widgetstyle.Interactive(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(ui.PartAsideHistTop, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartAsideHistFoot, widgetstyle.Row(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(ui.PartAsideHistCTA, widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartAsideEmpty, widgetstyle.FontSize(widgetstyle.TextSm)).
		// La (i) es la de los formularios (tapinfotip): un glifo discreto con área de toque de 24 px, no un botón.
		Part(ui.PartAsideInfo, widgetstyle.Interactive(widgetstyle.Bare), widgetstyle.As(widgetstyle.Subtle), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.HitArea(), widgetstyle.KeepSize()).
		Cue(widget.Hover, ui.PartAsideInfo, widgetstyle.Glyph(widgetstyle.Accent)).
		Cue(widget.Press, ui.PartAsideInfo, widgetstyle.Glyph(widgetstyle.Accent)).
		Cue(widget.Focus, ui.PartAsideInfo, widgetstyle.As(widgetstyle.AccentOutline)).
		Part(ui.PartAsideInfoIcon, widgetstyle.IconBox(widgetstyle.IconSm))
	// El pie es el de crudview (crudfooter): una sola receta para el pie de toda pantalla de registros.
	crudfooterbuildassets.Apply(s)
	crudfooterbuildassets.ApplySave(s)
	// Dentro de la columna el pie conserva su alto y la lista de horas se queda con el resto.
	s.Part(crudfooter.PartFooter, widgetstyle.KeepSize())
	// La casilla y el contador «k / N» de los modos de selección: el mismo recorte que usa la lista de servicios.
	listselectbuildassets.ApplyRowInFlow(s, ui.PartAsideSlotRow)
	listselectbuildassets.ApplyRowInFlow(s, ui.PartAsideSlotFree)
	listselectbuildassets.ApplyHeader(s)
	return s.Stylesheet()
}

// RenderCSS lo ejecuta sitec al construir: las hojas del paquete ui en una.
func RenderCSS() *css.Stylesheet {
	return css.NewStylesheet(scheduleCSS(), serviceConfigCSS(), bookingFlowCSS(), reservationsCSS(), deskViewCSS(), deskAsideCSS())
}
