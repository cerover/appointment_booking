package ui

import "webtyp.com/time"

// dayIndex da la fecha local de muchos instantes sin consultar la zona horaria por cada uno: pedir la fecha cuesta
// una consulta de huso, y una agenda trae miles de horas que caen en pocos días. Recuerda el rango del último día
// resuelto y solo vuelve a la zona cuando un instante sale de él.
type dayIndex struct {
	zone     time.Zone
	date     string
	from, to time.Unix
}

func (d *dayIndex) of(u time.Unix) string {
	if d.date != "" && u >= d.from && u < d.to {
		return d.date
	}
	date := d.zone.Date(u)
	from, to, err := d.zone.Day(date)
	if err != nil {
		return date
	}
	d.date, d.from, d.to = date, from, to
	return date
}
