package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Read responde la lectura de patient_reservation: historial completo de reservas de un paciente
// ordenado de la más reciente a la más antigua, solo con datos de reserva (sin datos clínicos).
func (p *PatientReservation) Read(a crud.CurrentUser, filter *PatientReservation, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	if filter == nil || filter.ClientId == "" {
		return &PatientReservationList{}, nil
	}
	rows, err := m.repoOn(m.store).ListReservationsByClient(filter.ClientId)
	if err != nil {
		return nil, err
	}
	// Más reciente primero (inserción: sin paquete sort en wasm).
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].ReservationTime > rows[j-1].ReservationTime; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
	pName, pDoc, pPhone, pEmail, _, _ := m.patients.GetPatient(m.tenantID, filter.ClientId)
	list := PatientReservationList{}
	for _, r := range rows {
		if filter.ServiceId != "" && r.ServiceIdsnapshot != filter.ServiceId {
			continue
		}
		if filter.StaffId != "" && r.StaffIdsnapshot != filter.StaffId {
			continue
		}
		item := &PatientReservation{
			Id:              r.Id,
			ClientId:        r.ClientId,
			PatientName:     pName,
			PatientDocument: pDoc,
			PatientPhone:    pPhone,
			PatientEmail:    pEmail,
			ReservationTime: r.ReservationTime,
			DateLabel:       m.zone.Date(time.Unix(r.ReservationTime)),
			TimeLabel:       m.zone.Clock(time.Unix(r.ReservationTime)),
			ServiceId:       r.ServiceIdsnapshot,
			DurationMin:     r.DurationMinSnapshot,
			StaffId:         r.StaffIdsnapshot,
			Status:          r.Status,
			Origin:          r.Origin,
			Overbooked:      r.Overbooked,
			Paid:            r.PaymentId != "",
			CreatorUserId:   r.CreatorUserId,
			Notes:           r.Notes,
		}
		if name, specialty, _, err := m.staff.StaffCard(m.tenantID, r.StaffIdsnapshot); err == nil {
			item.StaffName = name
			item.Specialty = specialty
		}
		if filter.Specialty != "" && item.Specialty != filter.Specialty {
			continue
		}
		if name, _, _, _, err := m.catalog.ServiceCard(m.tenantID, r.ServiceIdsnapshot); err == nil {
			item.ServiceName = name
		}
		list = append(list, item)
	}
	return &list, nil
}
