---
PLAN: "fix: guardar Status elegido al crear reserva, corregir BookSlot/OpenBookingToSlots y destrabar go.mod + H-ENCOUNTER-01"
EXECUTOR: local
REVIEWER: none
---

> Leer AGENTS.md en la raíz de cada repo antes de cambiar algo.
> **Ejecución local:** cuando pase la verificación final, marcar el paso correspondiente ✅ local en
> `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` y seguir con el siguiente paso. Nunca push, tag ni publicar aquí
> (la publicación va en la puerta del bloque). Nunca `git stash`, `git reset`, `git restore` ni `git checkout -- <archivo>`.

# Destrabar `appointment_booking` y `H-ENCOUNTER-01`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Bloque A).

## Por qué

Tres defectos concretos en `appointment_booking` frenan `gotest` del módulo y la historia `H-ENCOUNTER-01` en `mjosefa-cms`:

1. `go.mod` de `appointment_booking` pide `go mod tidy` (bloqueaba `go test ./tests/...`).
2. En `ui/deskview.go:1369-1372`, `save()` crea `&ab.Reservation{…}` **sin `Status`**, así que el chip
   «Confirmed at desk» (`v.condition`) solo se guardaba al editar (`updateExisting`), nunca al crear una reserva nueva.
3. En `stories/given.go`:
   - `BookSlot` (línea 137) tiene la condición invertida (`if !confirm` pulsa «Pending», pero `v.condition` ya parte en
     `StatusPending`, así que con `confirm == true` nunca pulsa «Confirmed at desk»).
   - `OpenBookingToSlots` (línea 109) busca `clsSelectHeader` con texto `"All services…"`, que desaparece tras la primera
     reserva (la pantalla conserva el servicio elegido; `H-ENCOUNTER-01` reserva dos horas seguidas).
   - Además, `veltylabs/mjosefa-cms/go.mod` tiene `replace` para `appointment_booking` pero no para
     `appointment_booking/stories`.

## APIs usadas (leídas en el árbol local)

| Símbolo | Firma | Archivo |
|---|---|---|
| `DeskView.condition` | `*SignalString` (parte en `ab.StatusPending`) | `ui/deskview.go:222,289` |
| `ab.Reservation.Status` | `string` (`ab.StatusPending`, `ab.StatusConfirmed`) | `definition.go:146` |
| `apptest.Element.Click` | `func (e *Element) Click()` (toma el primer elemento del selector) | `webtyp/apptest/session.go:407` |

## Etapa 1 — `veltylabs/modules/appointment_booking`

1. En `ui/deskview.go`, dentro de `func (v *DeskView) save()` (~línea 1369), agregar `Status: v.condition.Get()`:
   ```go
		in = &ab.Reservation{
			Id: id, ClientId: v.patientID, EmployeeServiceConfigId: offer.OfferId,
			ReservationTime: int64(v.slotUTC), Status: v.condition.Get(), Notes: notes,
		}
   ```
2. En `stories/given.go`:
   - En `OpenBookingToSlots` (~línea 109): reemplazar
     ```go
     ses.Find(clsSelectHeader).WithText(lang.Translate("All services…").String()).Click()
     ```
     por:
     ```go
     ses.Find(clsSelectHeader).Click()
     ```
     (el primer `SelectSearch` del panel es siempre `svcPicker`, el selector de servicio).
   - En `BookSlot` (~líneas 137-139): reemplazar
     ```go
     if !confirm {
         ses.Find(bookingui.NameDeskView.Class(bookingui.PartDeskChip)).WithText(lang.Translate("Pending").String()).Click()
     }
     ```
     por:
     ```go
     if confirm {
         ses.Find(bookingui.NameDeskView.Class(bookingui.PartDeskChip)).WithText(lang.Translate("Confirmed at desk").String()).Click()
     }
     ```
3. Correr `go mod tidy` en `veltylabs/modules/appointment_booking` y en `veltylabs/modules/appointment_booking/stories`.
4. Verificar `gotest` en `veltylabs/modules/appointment_booking` ✅.

## Etapa 2 — `veltylabs/mjosefa-cms`

1. En `veltylabs/mjosefa-cms/go.mod`: agregar
   ```
   replace github.com/veltylabs/appointment_booking/stories => ../modules/appointment_booking/stories
   ```
   y correr `go mod tidy`.

## Etapas

| # | Repo | Resultado |
|---|---|---|
| 1 | `veltylabs/modules/appointment_booking` | `save()` envía `Status`, `OpenBookingToSlots` y `BookSlot` corregidos, `go mod tidy`, `gotest` ✅ |
| 2 | `veltylabs/mjosefa-cms` | `go.mod` apunta a `appointment_booking/stories` local |

## Verificación final

```bash
gotest                                                      # en veltylabs/modules/appointment_booking ✅
grep -n "Status: v.condition.Get()" ui/deskview.go          # → 2 líneas (save y updateExisting)
grep -n "appointment_booking/stories" ../../mjosefa-cms/go.mod # → línea replace presente
```
