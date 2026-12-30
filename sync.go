package appointmentbooking

import (
	"webtyp.com/dbsync"
	"webtyp.com/model"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// SyncTables son las tablas de este módulo que un equipo guarda sin conexión; se copian de nuevo cada día
// (browser.Module.Daily): la agenda de ayer sale del equipo.
// Ejemplo: browser.Module{Offline: …, Daily: appointmentbooking.SyncTables}
var SyncTables = []func() model.Model{
	func() model.Model { return &Reservation{} },
	func() model.Model { return &ReservationChange{} }, // la ficha empieza la atención sin conexión y la anota
}

// SyncRules dice qué baja al equipo de cada persona (D22): las reservas de hoy (en zone) del profesional de esa cuenta;
// quien no es profesional no recibe ninguna.
// Ejemplo: appointmentbooking.SyncRules("t1", zone, staff)
func SyncRules(tenantID string, zone time.Zone, staff UserStaff) []dbsync.Rule {
	return []dbsync.Rule{{
		Model:    SyncTables[0],
		Resource: model.Resource(ReservationModel.Name),
		Scope: func(userID string) ([]storage.Condition, error) {
			staffID, found, from, to, err := todayOf(tenantID, zone, staff, userID)
			if err != nil {
				return nil, err
			}
			if !found {
				return []storage.Condition{storage.Eq(Reservation_.Id, "")}, nil // ninguna fila tiene id vacío
			}
			return []storage.Condition{
				storage.Eq(Reservation_.StaffIdsnapshot, staffID),
				storage.Gte(Reservation_.ReservationTime, int64(from)),
				storage.Lt(Reservation_.ReservationTime, int64(to)),
			}, nil
		},
	}, {
		Model:    SyncTables[1], // el historial no baja al equipo: solo se escribe en él
		Resource: model.Resource(ReservationChangeModel.Name),
		Scope: func(string) ([]storage.Condition, error) {
			return []storage.Condition{storage.Eq(ReservationChange_.Id, "")}, nil
		},
	}}
}

// TodayPatients devuelve los pacientes de la agenda de hoy del profesional de userID (sin repetir): los que su equipo
// copia de client_directory (D22). Ninguno si la cuenta no es de un profesional.
// Ejemplo: ids, err := m.TodayPatients(staff, "u1")
func (m *Module) TodayPatients(staff UserStaff, userID string) ([]string, error) {
	staffID, found, from, to, err := todayOf(m.tenantID, m.zone, staff, userID)
	if err != nil || !found {
		return nil, err
	}
	list, err := m.repoOn(m.store).ListReservationsByStaff(staffID, from, to)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, r := range list {
		if inAgenda(r.Status) && !hasID(ids, r.ClientId) {
			ids = append(ids, r.ClientId)
		}
	}
	return ids, nil
}

// todayOf es el profesional de userID y el día de hoy en zone, [from, to).
func todayOf(tenantID string, zone time.Zone, staff UserStaff, userID string) (staffID string, found bool, from, to time.Unix, err error) {
	staffID, _, _, found, err = staff.StaffByUser(tenantID, userID)
	if err != nil || !found {
		return "", false, 0, 0, err
	}
	from, to, err = zone.Day(zone.Date(time.NowUnix()))
	return staffID, err == nil, from, to, err
}

func hasID(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
