package ui

import (
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/time"
)

// Textos del comprobante (claves en inglés; su traducción en lang.json).
const (
	textVoucherTitle       lang.Text = "Appointment voucher"
	textVoucherContact     lang.Text = "Contact"
	textVoucherService     lang.Text = "Service"
	textVoucherTime        lang.Text = "Time"
	textVoucherNoTime      lang.Text = "The time is not chosen yet"
	textVoucherStatus      lang.Text = "Status"
	textVoucherPreparation lang.Text = "Preparation instructions"
	textVoucherDefaultPrep lang.Text = "Arrive 10 minutes early with your identity card."
)

// VoucherData reúne los datos públicos de la reserva para armar el comprobante en vivo.
// Nunca incluye la observación interna de recepción (D9).
//
//	doc := VoucherData{PatientName: "Ana Rojas", ServiceName: "Ecografía"}.Document()
type VoucherData struct {
	PatientName  string
	PatientDoc   string
	PatientPhone string
	PatientEmail string
	DateLabel    string
	TimeLabel    string
	ServiceName  string
	DurationMin  int64
	PriceLabel   string
	StaffName    string
	Specialty    string
	StatusLabel  string
	Preparation  string
}

// emptyValue se muestra cuando aún no hay dato (paciente sin elegir, hora sin elegir).
const emptyValue = "—"

// joinDot une las partes no vacías con « · ».
func joinDot(parts ...string) string {
	out := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		if out != "" {
			out += " · "
		}
		out += p
	}
	return out
}

// Document describe el comprobante de reserva de recepción en papel de rollo 80 mm (solo impresión).
// En pantalla ocupa todo el visor; impreso sale en negro, apto para impresora térmica.
//
//	renderer.Render(VoucherData{PatientName: "Ana Rojas"}.Document(), mostrar)
func (d VoucherData) Document() *document.Doc {
	val := func(s string) string {
		if s == "" {
			return emptyValue
		}
		return s
	}
	label := func(t lang.Text) string { return lang.Translate(t).String() }

	patient := val(input.FormatName(d.PatientName))
	if d.PatientDoc != "" {
		patient += " (" + input.FormatRUT(d.PatientDoc) + ")"
	}
	// La hora va en su propia línea: junto a la fecha pasaba desapercibida, y sin hora elegida nada lo decía.
	clock := label(textVoucherNoTime)
	if d.TimeLabel != "" {
		clock = d.TimeLabel
		if d.DurationMin > 0 {
			clock += " (" + fmt.Convert(d.DurationMin).String() + " min)"
		}
	}
	prof := val(input.FormatName(d.StaffName))
	if d.Specialty != "" {
		prof += " (" + d.Specialty + ")"
	}
	rows := []document.TableRow{
		{Cells: []document.TableCell{{Text: label(textPatient), Bold: true}, {Text: patient}}},
	}
	if contact := joinDot(d.PatientPhone, d.PatientEmail); contact != "" {
		rows = append(rows, document.TableRow{Cells: []document.TableCell{{Text: label(textVoucherContact), Bold: true}, {Text: contact}}})
	}
	rows = append(rows,
		document.TableRow{Cells: []document.TableCell{{Text: label(textResDate), Bold: true}, {Text: val(d.DateLabel)}}},
		document.TableRow{Cells: []document.TableCell{{Text: label(textVoucherTime), Bold: true}, {Text: clock}}},
		document.TableRow{Cells: []document.TableCell{{Text: label(textVoucherService), Bold: true}, {Text: val(joinDot(d.ServiceName, d.PriceLabel))}}},
		document.TableRow{Cells: []document.TableCell{{Text: label(textProfessional), Bold: true}, {Text: prof}}},
		document.TableRow{Cells: []document.TableCell{{Text: label(textVoucherStatus), Bold: true}, {Text: val(d.StatusLabel)}}},
	)
	prepTitle := label(textVoucherPreparation)
	if d.ServiceName != "" {
		prepTitle += " (" + d.ServiceName + ")"
	}
	prep := d.Preparation
	if prep == "" {
		prep = label(textVoucherDefaultPrep)
	}
	return &document.Doc{
		Keeps: document.PrintOnly,
		Paper: document.Roll80mm,
		Blocks: []document.Block{
			{Kind: document.BlockKindH1, Text: label(textVoucherTitle), Align: document.AlignCenter},
			{Kind: document.BlockKindTable, Rows: rows},
			{Kind: document.BlockKindSeparator},
			{Kind: document.BlockKindH3, Text: prepTitle},
			{Kind: document.BlockKindText, Text: prep},
		},
	}
}

var (
	shortWeekdaysES = []string{"Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"}
	shortMonthsES   = []string{"", "ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}
)

// formatDateHuman formatea una fecha ISO "YYYY-MM-DD" en orden latinoamericano legible: "Mar 8 de dic del 2026".
func formatDateHuman(isoDate string) string {
	u, err := time.ParseDateUTC(isoDate)
	if err != nil {
		return isoDate
	}
	y, m, d, _, _, _ := time.CivilUTC(u)
	wd := time.WeekdayUTC(u)
	if wd < 0 || wd >= len(shortWeekdaysES) || m < 1 || m >= len(shortMonthsES) {
		return isoDate
	}
	return shortWeekdaysES[wd] + " " + fmt.Convert(d).String() + " de " + shortMonthsES[m] + " del " + fmt.Convert(y).String()
}

// formatClock formatea "HH:MM" en 24h ("09:00", "15:00") o en 12h AM/PM si use12h es true.
func formatClock(hhmm string, use12h bool) string {
	if !use12h {
		return hhmm
	}
	return formatClockAMPM(hhmm)
}

// formatClockAMPM convierte "HH:MM" (24h) a formato explícito 12h AM/PM ("09:00 AM", "03:30 PM").
func formatClockAMPM(hhmm string) string {
	mins, err := time.ParseTime(hhmm)
	if err != nil {
		return hhmm
	}
	h := int(mins) / 60
	m := int(mins) % 60
	period := "AM"
	if h >= 12 {
		period = "PM"
	}
	h12 := h % 12
	if h12 == 0 {
		h12 = 12
	}
	pad2 := func(n int) string {
		s := fmt.Convert(n).String()
		if n < 10 {
			return "0" + s
		}
		return s
	}
	return pad2(h12) + ":" + pad2(m) + " " + period
}
