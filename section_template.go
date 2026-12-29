package appointmentbooking

import (
	"webtyp.com/dom"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/landing"
	"webtyp.com/markdowntext"
	"webtyp.com/publicsite"
)

// SectionKindOnlineBooking es el código de plantilla de sección para «Reserva en línea» en el sitio público.
const SectionKindOnlineBooking = "online_booking"

const (
	labelOnlineBooking lang.Text = "Online booking"
	labelBookNow       lang.Text = "Book online"
)

// OnlineBookingTemplate es la plantilla de sección que aporta appointment_booking al sitio público (D7, D9):
// dibuja el texto de la sección junto al enlace hacia la dirección pública de reservas del CMS.
//
// Ejemplo: m.WithTemplates(bookingMod.SectionTemplates()...)
type OnlineBookingTemplate struct {
	PublicURL string
}

func (OnlineBookingTemplate) SectionKind() string     { return SectionKindOnlineBooking }
func (OnlineBookingTemplate) SectionLabel() lang.Text { return labelOnlineBooking }

func (t OnlineBookingTemplate) HasContent(_ publicsite.Section, _ publicsite.Snapshot) bool {
	return t.PublicURL != ""
}

func (t OnlineBookingTemplate) DrawSection(sec publicsite.Section, _ publicsite.Snapshot) *landing.Section {
	blocks := markdowntext.Elements(sec.Body)
	if t.PublicURL != "" {
		blocks = append(blocks, html.P().Child(html.A(t.PublicURL).Text(lang.Translate(labelBookNow).String())))
	}
	return landing.SplitLed(sec.Title, sec.Subtitle, "", blocks...)
}

func (OnlineBookingTemplate) Pages(_ publicsite.Snapshot) []publicsite.PublicPage {
	return nil
}

// SectionTemplates devuelve las plantillas abiertas de sitio público que aporta este módulo.
// Cuando PublicBookingURL está vacío devuelve nil (sin plantilla rota).
//
// Ejemplo: siteMod.WithTemplates(bookingMod.SectionTemplates()...)
func (m *Module) SectionTemplates() []publicsite.SectionTemplate {
	if m == nil || m.publicBookingURL == "" {
		return nil
	}
	return []publicsite.SectionTemplate{OnlineBookingTemplate{PublicURL: m.publicBookingURL}}
}

var _ dom.Component = (*dom.Element)(nil)
