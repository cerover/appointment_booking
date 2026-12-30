package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
)

func TestFSM(t *testing.T) {
	// Valid transitions
	validTests := []struct {
		current  string
		event    string
		expected string
	}{
		{ab.StatusBooked, ab.EventArrive, ab.StatusWaiting},
		{ab.StatusBooked, ab.EventStart, ab.StatusInCare}, // el doctor atiende aunque falte «Llegó»
		{ab.StatusBooked, ab.EventCancel, ab.StatusCancelled},
		{ab.StatusBooked, ab.EventNoShow, ab.StatusNoShow},
		{ab.StatusBooked, ab.EventExpire, ab.StatusExpired},
		{ab.StatusBooked, ab.EventReschedule, ab.StatusRescheduled},
		{ab.StatusBooked, ab.EventConflict, ab.StatusConflicted},
		{ab.StatusWaiting, ab.EventStart, ab.StatusInCare},
		{ab.StatusWaiting, ab.EventCancel, ab.StatusCancelled},
		{ab.StatusInCare, ab.EventComplete, ab.StatusCompleted},
		{ab.StatusNoShow, ab.EventArrive, ab.StatusWaiting}, // recepción corrige
		{ab.StatusNoShow, ab.EventStart, ab.StatusInCare},
		{ab.StatusConflicted, ab.EventCancel, ab.StatusCancelled},
	}

	for _, tc := range validTests {
		t.Run(tc.current+"_"+tc.event, func(t *testing.T) {
			next, err := ab.Transition(tc.current, tc.event)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if next != tc.expected {
				t.Fatalf("expected %s, got %s", tc.expected, next)
			}
		})
	}

	// Invalid transitions
	invalidTests := []struct {
		current string
		event   string
	}{
		{ab.StatusWaiting, ab.EventNoShow},
		{ab.StatusWaiting, ab.EventArrive},
		{ab.StatusInCare, ab.EventCancel},
		{ab.StatusConflicted, ab.EventArrive},
	}

	for _, tc := range invalidTests {
		t.Run("invalid_"+tc.current+"_"+tc.event, func(t *testing.T) {
			_, err := ab.Transition(tc.current, tc.event)
			if err == nil || err.Error() != ab.ErrInvalidTransition.Error() {
				t.Fatalf("expected ab.ErrInvalidTransition, got %v", err)
			}
		})
	}

	// Terminal states
	terminalStates := []string{
		ab.StatusCancelled,
		ab.StatusCompleted,
		ab.StatusExpired,
		ab.StatusRescheduled,
	}

	for _, state := range terminalStates {
		t.Run("terminal_"+state, func(t *testing.T) {
			if !ab.IsTerminal(state) {
				t.Fatalf("expected %s to be terminal", state)
			}

			// Try to apply any event to a terminal state
			_, err := ab.Transition(state, ab.EventArrive)
			if err == nil || err.Error() != ab.ErrInvalidTransition.Error() {
				t.Fatalf("expected ab.ErrInvalidTransition for terminal state %s, got %v", state, err)
			}
		})
	}

	// Non-terminal states
	nonTerminalStates := []string{
		ab.StatusBooked,
		ab.StatusWaiting,
		ab.StatusInCare,
		ab.StatusNoShow,
		ab.StatusConflicted,
	}

	for _, state := range nonTerminalStates {
		t.Run("non_terminal_"+state, func(t *testing.T) {
			if ab.IsTerminal(state) {
				t.Fatalf("expected %s to be non-terminal", state)
			}
		})
	}

	// Invalid state entirely
	t.Run("invalid_state", func(t *testing.T) {
		_, err := ab.Transition("UNKNOWN_STATE", ab.EventArrive)
		if err == nil || err.Error() != ab.ErrInvalidTransition.Error() {
			t.Fatalf("expected ab.ErrInvalidTransition for unknown state, got %v", err)
		}
	})
}
