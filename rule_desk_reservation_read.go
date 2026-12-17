package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// Read responde la lectura de desk_reservation: las reservas del día pedido (por defecto hoy en la zona de la clínica)
// con los nombres de paciente, profesional, servicio, origen, sobrecupo y pago resueltos en el servidor.
func (p *DeskReservation) Read(a crud.CurrentUser, filter *DeskReservation, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	date := ""
	if filter != nil {
		date = filter.Date
	}
	if date == "" {
		date = m.zone.Date(time.NowUnix())
	}
	from, to, err := m.zone.Day(date)
	if err != nil {
		return nil, ErrMissingArgs
	}
	conds := []storage.Condition{
		storage.Gte(Reservation_.ReservationTime, int64(from)),
		storage.Lt(Reservation_.ReservationTime, int64(to)),
	}
	if filter != nil && filter.StaffId != "" {
		conds = append(conds, storage.Eq(Reservation_.StaffIdsnapshot, filter.StaffId))
	}
	if filter != nil && filter.ServiceId != "" {
		conds = append(conds, storage.Eq(Reservation_.ServiceIdsnapshot, filter.ServiceId))
	}
	if filter != nil && filter.Status != "" {
		conds = append(conds, storage.Eq(Reservation_.Status, filter.Status))
	}
	rows, err := m.repoOn(m.store).reservations(conds...)
	if err != nil {
		return nil, err
	}
	// Orden ascendente por hora (inserción: lista acotada al día, sin paquete sort en wasm).
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].ReservationTime < rows[j-1].ReservationTime; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
	list := DeskReservationList{}
	for _, r := range rows {
		item := &DeskReservation{
			Id:              r.Id,
			Date:            date,
			ClientId:        r.ClientId,
			StaffId:         r.StaffIdsnapshot,
			ServiceId:       r.ServiceIdsnapshot,
			Status:          r.Status,
			Origin:          r.Origin,
			Overbooked:      r.Overbooked,
			Paid:            r.PaymentId != "",
			CreatorUserId:   r.CreatorUserId,
			ReservationTime: r.ReservationTime,
			TimeLabel:       m.zone.Clock(time.Unix(r.ReservationTime)),
			DurationMin:     r.DurationMinSnapshot,
			Price:           r.PriceSnapshot,
			Currency:        r.CurrencySnapshot,
			Notes:           r.Notes,
		}
		if name, doc, phone, email, ok, err := m.patients.GetPatient(m.tenantID, r.ClientId); err == nil && ok {
			item.PatientName = name
			item.PatientDocument = doc
			item.PatientPhone = phone
			item.PatientEmail = email
		}
		if name, specialty, _, err := m.staff.StaffCard(m.tenantID, r.StaffIdsnapshot); err == nil {
			item.StaffName = name
			item.Specialty = specialty
		}
		if filter != nil && filter.Specialty != "" && item.Specialty != filter.Specialty {
			continue
		}
		if name, _, _, _, err := m.catalog.ServiceCard(m.tenantID, r.ServiceIdsnapshot); err == nil {
			item.ServiceName = name
		}
		list = append(list, item)
	}
	return &list, nil
}
