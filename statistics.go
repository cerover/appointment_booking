package appointmentbooking

import (
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// Este archivo responde preguntas de gestión sobre la agenda (cuántas citas, a quién, de qué) con tipos planos, para que
// un módulo de informes las use sin importar este. Cuenta la base de datos, no el servidor: los años de historia no se
// leen fila por fila.
//
// Agendada = ocupó la agenda (inAgenda); atendida = COMPLETED; perdida = NO_SHOW. Una cita anulada, vencida o movida no
// cuenta: su hora quedó libre para otra persona.

// PatientBirthdateReader entrega el nacimiento de los pacientes, para contar edades. Es opcional: si PatientDirectory lo
// implementa (client_directory lo hace), se usa solo.
//
// Ejemplo: ids, births, err := patients.PatientBirthdates("t1") // {"p1"}, {"1980-05-02"}
type PatientBirthdateReader interface {
	PatientBirthdates(tenantID string) (patientIDs, birthdates []string, err error)
}

// agendaTotals son las citas de una fila de un informe.
type agendaTotals struct {
	scheduled, attended, missed int64
}

func (t *agendaTotals) add(status string, count int64) {
	if !inAgenda(status) {
		return
	}
	t.scheduled += count
	switch status {
	case StatusCompleted:
		t.attended += count
	case StatusNoShow:
		t.missed += count
	}
}

// inPeriod es la consulta de las reservas de [from, to).
func (m *Module) inPeriod(from, to time.Unix) *orm.QB {
	return m.db.Query(&Reservation{}).
		Where(Reservation_.TenantId).Eq(m.tenantID).
		Where(Reservation_.ReservationTime).Gte(int64(from)).
		Where(Reservation_.ReservationTime).Lt(int64(to))
}

func (m *Module) totalsOf(from, to time.Unix) (agendaTotals, error) {
	var out agendaTotals
	rows, err := m.inPeriod(from, to).CountBy(Reservation_.Status)
	for _, r := range rows {
		out.add(r.Key, r.Count)
	}
	return out, err
}

// AttendanceByYear cuenta las citas agendadas, atendidas y perdidas de cada año de [from, to). Un año sin citas no sale.
//
// Ejemplo: years, scheduled, attended, missed, err := m.AttendanceByYear("t1", from, to) // {2025, 2026}, …
func (m *Module) AttendanceByYear(tenantID string, from, to time.Unix) (years []int64, scheduled, attended, missed []int64, err error) {
	if err := m.own(tenantID); err != nil {
		return nil, nil, nil, nil, err
	}
	first, _, _ := m.localDate(from)
	last, _, _ := m.localDate(to - 1)
	for y := first; y <= last; y++ {
		start, err := m.zone.At(isoDate(y, 1, 1), 0)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		end, err := m.zone.At(isoDate(y+1, 1, 1), 0)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		t, err := m.totalsOf(max(start, from), min(end, to))
		if err != nil {
			return nil, nil, nil, nil, err
		}
		if t.scheduled == 0 {
			continue
		}
		years, scheduled, attended, missed = append(years, int64(y)), append(scheduled, t.scheduled), append(attended, t.attended), append(missed, t.missed)
	}
	return years, scheduled, attended, missed, nil
}

// AttendanceByGroup cuenta las citas de [from, to) por especialidad del profesional.
//
// Ejemplo: groups, scheduled, attended, missed, err := m.AttendanceByGroup("t1", from, to) // {"Odontología"}, …
func (m *Module) AttendanceByGroup(tenantID string, from, to time.Unix) (groups []string, scheduled, attended, missed []int64, err error) {
	members, err := m.membersOf(tenantID, from, to)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	for _, s := range members {
		at := -1
		for i := range groups {
			if groups[i] == s.specialty {
				at = i
				break
			}
		}
		if at < 0 {
			at = len(groups)
			groups, scheduled, attended, missed = append(groups, s.specialty), append(scheduled, 0), append(attended, 0), append(missed, 0)
		}
		scheduled[at] += s.scheduled
		attended[at] += s.attended
		missed[at] += s.missed
	}
	return groups, scheduled, attended, missed, nil
}

// WorkloadByMember entrega, por profesional, sus citas de [from, to) y las horas que sumaron las atendidas.
//
// Ejemplo: names, areas, scheduled, attended, hours, err := m.WorkloadByMember("t1", from, to)
func (m *Module) WorkloadByMember(tenantID string, from, to time.Unix) (names, areas []string, scheduled, attended []int64, attendedHours []float64, err error) {
	members, err := m.membersOf(tenantID, from, to)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	for _, s := range members {
		names, areas = append(names, s.name), append(areas, s.specialty)
		scheduled, attended = append(scheduled, s.scheduled), append(attended, s.attended)
		attendedHours = append(attendedHours, s.minutes/60)
	}
	return names, areas, scheduled, attended, attendedHours, nil
}

type memberTotals struct {
	agendaTotals
	staffID, name, specialty string
	minutes                  float64
}

// membersOf cuenta por profesional, una consulta por estado: la agenda tiene seis y los profesionales son decenas.
func (m *Module) membersOf(tenantID string, from, to time.Unix) ([]memberTotals, error) {
	if err := m.own(tenantID); err != nil {
		return nil, err
	}
	var out []memberTotals
	for _, status := range []string{StatusCompleted, StatusNoShow, StatusBooked, StatusWaiting, StatusInCare, StatusConflicted} {
		rows, err := m.inPeriod(from, to).Where(Reservation_.Status).Eq(status).SumBy(Reservation_.StaffIdsnapshot, Reservation_.DurationMinSnapshot)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			at := -1
			for i := range out {
				if out[i].staffID == r.Key {
					at = i
					break
				}
			}
			if at < 0 {
				name, specialty, _, err := m.staff.StaffCard(tenantID, r.Key)
				if err != nil && !isNotFound(err) {
					return nil, err
				}
				at = len(out)
				out = append(out, memberTotals{staffID: r.Key, name: name, specialty: specialty})
			}
			out[at].add(status, r.Count)
			if status == StatusCompleted {
				out[at].minutes += r.Sum
			}
		}
	}
	return out, nil
}

// DemandByService cuenta las atenciones de [from, to) por servicio y su duración media en minutos.
//
// Ejemplo: names, counts, minutes, err := m.DemandByService("t1", from, to) // {"Control"}, {120}, {20}
func (m *Module) DemandByService(tenantID string, from, to time.Unix) (names []string, counts []int64, avgMinutes []int64, err error) {
	if err := m.own(tenantID); err != nil {
		return nil, nil, nil, err
	}
	rows, err := m.inPeriod(from, to).Where(Reservation_.Status).Eq(StatusCompleted).SumBy(Reservation_.ServiceIdsnapshot, Reservation_.DurationMinSnapshot)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, r := range rows {
		name, _, _, _, err := m.catalog.ServiceCard(tenantID, r.Key)
		if err != nil && !isNotFound(err) {
			return nil, nil, nil, err
		}
		names, counts, avgMinutes = append(names, name), append(counts, r.Count), append(avgMinutes, int64(r.Sum)/r.Count)
	}
	return names, counts, avgMinutes, nil
}

// CommunitySummary cuenta las personas distintas atendidas en [from, to): nuevas (nunca antes atendidas), las que
// volvieron, y la edad de cada una al final del período (solo de quien tiene fecha de nacimiento).
//
// Ejemplo: people, newPeople, returning, ages, err := m.CommunitySummary("t1", from, to) // 2, 1, 1, {34, 71}
func (m *Module) CommunitySummary(tenantID string, from, to time.Unix) (uniquePeople, newPeople, returningPeople int64, ages []int64, err error) {
	if err := m.own(tenantID); err != nil {
		return 0, 0, 0, nil, err
	}
	now, err := m.attendedPatients(from, to)
	if err != nil {
		return 0, 0, 0, nil, err
	}
	before, err := m.attendedPatients(0, from)
	if err != nil {
		return 0, 0, 0, nil, err
	}
	uniquePeople = int64(len(now))
	for _, id := range now {
		if _, ok := findSorted(before, id); ok {
			returningPeople++
		}
	}
	if births, ok := m.patients.(PatientBirthdateReader); ok {
		if ages, err = m.agesOf(births, now, to-1); err != nil {
			return 0, 0, 0, nil, err
		}
	}
	return uniquePeople, uniquePeople - returningPeople, returningPeople, ages, nil
}

func (m *Module) agesOf(births PatientBirthdateReader, sortedIDs []string, at time.Unix) ([]int64, error) {
	ids, dates, err := births.PatientBirthdates(m.tenantID)
	if err != nil {
		return nil, err
	}
	y, mo, d := m.localDate(at)
	var ages []int64
	for i, id := range ids {
		if _, ok := findSorted(sortedIDs, id); !ok {
			continue
		}
		born, err := time.ParseDateUTC(dates[i])
		if err != nil {
			continue // sin fecha, o una que no se entiende: no tiene edad que contar
		}
		by, bm, bd, _, _, _ := time.CivilUTC(born)
		age := y - by
		if mo < bm || mo == bm && d < bd {
			age--
		}
		if age >= 0 {
			ages = append(ages, int64(age))
		}
	}
	return ages, nil
}

// attendedPatients son los pacientes atendidos en [from, to), sin repetir y ordenados para findSorted.
func (m *Module) attendedPatients(from, to time.Unix) ([]string, error) {
	rows, err := m.inPeriod(from, to).Where(Reservation_.Status).Eq(StatusCompleted).CountBy(Reservation_.ClientId)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.Key
	}
	return sortedStrings(ids), nil
}

// DailyActivityDays son los días de [from, to) con atenciones y cuántas, el más reciente primero.
//
// Ejemplo: days, counts, err := m.DailyActivityDays("t1", from, to) // {"2026-12-29"}, {41}
func (m *Module) DailyActivityDays(tenantID string, from, to time.Unix) (isoDates []string, attendedCounts []int64, err error) {
	if err := m.own(tenantID); err != nil {
		return nil, nil, err
	}
	for end := to; end > from; {
		start, _, err := m.zone.Day(m.zone.Date(end - 1))
		if err != nil {
			return nil, nil, err
		}
		n, err := m.inPeriod(max(start, from), end).Where(Reservation_.Status).Eq(StatusCompleted).Count()
		if err != nil {
			return nil, nil, err
		}
		if n > 0 {
			isoDates, attendedCounts = append(isoDates, m.zone.Date(start)), append(attendedCounts, n)
		}
		end = start
	}
	return isoDates, attendedCounts, nil
}

// DailySettlementVisits son las atenciones de un día por hora, con el valor que tenía cada una al reservarla (0 = la
// reserva no lo guardó). staffID vacío = las de todos los profesionales.
//
// Ejemplo: hours, patients, services, staffIDs, staffNames, amounts, currency, err := m.DailySettlementVisits("t1", "2026-12-29", "")
func (m *Module) DailySettlementVisits(tenantID, isoDate, staffID string) (hours, patients, services, staffIDs, staffNames []string, amounts []float64, currency string, err error) {
	fail := func(err error) ([]string, []string, []string, []string, []string, []float64, string, error) {
		return nil, nil, nil, nil, nil, nil, "", err
	}
	if err := m.own(tenantID); err != nil {
		return fail(err)
	}
	from, to, err := m.zone.Day(isoDate)
	if err != nil {
		return fail(ErrMissingArgs)
	}
	conds := []storage.Condition{
		storage.Gte(Reservation_.ReservationTime, int64(from)),
		storage.Lt(Reservation_.ReservationTime, int64(to)),
		storage.Eq(Reservation_.Status, StatusCompleted),
	}
	if staffID != "" {
		conds = append(conds, storage.Eq(Reservation_.StaffIdsnapshot, staffID))
	}
	err = m.store.ReadAll(func() model.Model { return &Reservation{} },
		crud.Query{Conditions: conds, Order: []storage.Order{storage.Asc(Reservation_.ReservationTime)}},
		func(row model.Model) {
			r := row.(*Reservation)
			hours, amounts = append(hours, m.zone.Clock(time.Unix(r.ReservationTime))), append(amounts, r.PriceSnapshot)
			patients, services, staffIDs = append(patients, r.ClientId), append(services, r.ServiceIdsnapshot), append(staffIDs, r.StaffIdsnapshot)
			if r.CurrencySnapshot != "" {
				currency = r.CurrencySnapshot
			}
		})
	if err != nil {
		return fail(err)
	}
	// Los nombres se buscan después de cerrar la lectura: otra consulta dentro de ella pediría una segunda conexión.
	for i := range hours {
		name, _, _, _, _, err := m.patients.GetPatient(tenantID, patients[i])
		if err != nil {
			return fail(err)
		}
		patients[i] = name
		service, _, _, _, err := m.catalog.ServiceCard(tenantID, services[i])
		if err != nil && !isNotFound(err) {
			return fail(err)
		}
		services[i] = service
		staffName, _, _, err := m.staff.StaffCard(tenantID, staffIDs[i])
		if err != nil && !isNotFound(err) {
			return fail(err)
		}
		staffNames = append(staffNames, staffName)
	}
	return hours, patients, services, staffIDs, staffNames, amounts, currency, nil
}

func (m *Module) localDate(u time.Unix) (year, month, day int) {
	year, month, day, _, _, _ = time.CivilUTC(m.dayKey(u))
	return year, month, day
}

func isoDate(year, month, day int) string { return fmt.Sprintf("%04d-%02d-%02d", year, month, day) }

// sortedStrings ordena por mezcla: son decenas de miles de ids, y este paquete también compila para el navegador, donde
// no entran sort ni map.
func sortedStrings(in []string) []string {
	if len(in) < 2 {
		return in
	}
	a, b := sortedStrings(in[:len(in)/2]), sortedStrings(in[len(in)/2:])
	out := make([]string, 0, len(in))
	for len(a) > 0 && len(b) > 0 {
		if a[0] <= b[0] {
			out, a = append(out, a[0]), a[1:]
		} else {
			out, b = append(out, b[0]), b[1:]
		}
	}
	return append(append(out, a...), b...)
}

func findSorted(sorted []string, want string) (int, bool) {
	lo, hi := 0, len(sorted)
	for lo < hi {
		mid := (lo + hi) / 2
		if sorted[mid] < want {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, lo < len(sorted) && sorted[lo] == want
}
