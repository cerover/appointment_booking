package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/time"
)

// La tarea periódica que ejecuta la app cierra lo que ya pasó.
func TestTasks_CloseElapsed(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	tasks := e.mod.Tasks()
	if len(tasks) != 1 {
		t.Fatalf("tasks = %d, want 1", len(tasks))
	}
	e.must(tasks[0].Run(e.at(540) + time.Unix(48*60*60)))
	if got := e.status("r1"); got != ab.StatusNoShow {
		t.Fatalf("status = %q, want %q", got, ab.StatusNoShow)
	}
}
