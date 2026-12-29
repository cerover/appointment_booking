package tests

import (
	"strings"
	"testing"

	appointmentbooking "github.com/cerover/appointment_booking"
	"webtyp.com/publicsite"
)

func TestOnlineBookingTemplate_DrawsBookingLinkWhenConfigured(t *testing.T) {
	empty := appointmentbooking.OnlineBookingTemplate{}
	if empty.HasContent(publicsite.Section{}, publicsite.Snapshot{}) {
		t.Fatal("HasContent debe ser false sin PublicURL")
	}

	tmpl := appointmentbooking.OnlineBookingTemplate{PublicURL: "https://reservas.clinica.example/agendar"}
	if tmpl.SectionKind() != appointmentbooking.SectionKindOnlineBooking {
		t.Fatalf("SectionKind = %q", tmpl.SectionKind())
	}
	snap := publicsite.Snapshot{
		Brand: publicsite.BrandInfo{Name: "Clínica Demo"},
		Sections: []publicsite.Section{{
			Id:        "sec-book",
			Kind:      appointmentbooking.SectionKindOnlineBooking,
			Title:     "Reserva en línea",
			Subtitle:  "Agenda tu consulta en segundos",
			Body:      "Elige tu **especialidad** y horario.",
			IsVisible: true,
		}},
		Templates: []publicsite.SectionTemplate{tmpl},
	}
	page := publicsite.SiteHTML(snap)
	if !strings.Contains(page, "https://reservas.clinica.example/agendar") || !strings.Contains(page, "<strong>especialidad</strong>") {
		t.Fatalf("el sitio generado no incluye el enlace de reserva ni el texto Markdown")
	}
	if pages := tmpl.Pages(snap); len(pages) != 0 {
		t.Fatalf("Pages = %d, se esperaba 0", len(pages))
	}
}
