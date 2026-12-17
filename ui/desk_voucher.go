package ui

import (
	"webtyp.com/document"
	"webtyp.com/fmt"
	"webtyp.com/time"
)

// VoucherData reúne los datos públicos de la reserva para armar el comprobante en vivo.
// Nunca incluye la observación interna de recepción (D9).
type VoucherData struct {
	PatientName string
	PatientDoc  string
	DateLabel   string
	TimeLabel   string
	ServiceName string
	DurationMin int64
	PriceLabel  string
	StaffName   string
	Specialty   string
	StatusLabel string
	Preparation string
}

var voucherCols = []document.TableCol{{Width: "36%"}, {Width: "64%"}}

// Document describe el comprobante de reserva de recepción en papel de rollo 80 mm (solo impresión).
func (d VoucherData) Document() *document.Doc {
	val := func(s string) string {
		if s == "" {
			return "—"
		}
		return s
	}
	patient := val(d.PatientName)
	if d.PatientDoc != "" {
		patient += " (" + d.PatientDoc + ")"
	}
	when := val(d.DateLabel)
	if d.TimeLabel != "" {
		when += " · " + d.TimeLabel
	}
	svc := val(d.ServiceName)
	if d.PriceLabel != "" {
		svc += " · " + d.PriceLabel
	}
	prof := val(d.StaffName)
	if d.Specialty != "" {
		prof += " (" + d.Specialty + ")"
	}
	prep := d.Preparation
	if prep == "" {
		prep = "Presentarse 10 minutos antes con su cédula de identidad."
	}
	return &document.Doc{
		Keeps: document.PrintOnly,
		Paper: document.Roll80mm,
		Blocks: []document.Block{
			{Kind: document.BlockKindH1, Text: "COMPROBANTE DE RESERVA", Align: document.AlignCenter},
			{Kind: document.BlockKindSeparator},
			{Kind: document.BlockKindText, Text: when, Bold: true, Align: document.AlignCenter},
			{Kind: document.BlockKindSeparator},
			{
				Kind: document.BlockKindTable,
				Cols: voucherCols,
				Rows: []document.TableRow{
					{Cells: []document.TableCell{{Text: "PACIENTE:", Bold: true}, {Text: patient}}},
					{Cells: []document.TableCell{{Text: "SERVICIO:", Bold: true}, {Text: svc}}},
					{Cells: []document.TableCell{{Text: "PROFESIONAL:", Bold: true}, {Text: prof}}},
					{Cells: []document.TableCell{{Text: "ESTADO:", Bold: true}, {Text: val(d.StatusLabel)}}},
				},
			},
			{Kind: document.BlockKindSeparator},
			{Kind: document.BlockKindText, Text: "INDICACIONES:", Bold: true},
			{Kind: document.BlockKindText, Text: prep},
			{Kind: document.BlockKindSeparator},
		},
		FooterCenter: "Gracias por su preferencia",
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
