package lobby

import (
	"net/http"
	"testing"
)

// casual_create_test.go — #8042: POST /games takes the "Casual: any
// card" option (seam S7-32), so a table can be made casual from the
// create form, not only from its Settings panel afterwards.

func TestCreatingATableWithCasualTurnsTheOptionOn(t *testing.T) {
	s := newTableStack(t)
	alice, _ := s.signIn(t, "discord-8042-casual", "Alice")
	code, out, _, raw := s.create(t, alice, createGameRequest{Name: "Casual table", Casual: true})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, raw)
	}
	if !settingsOf(t, s.lobby, out.ID).Casual {
		t.Error("POST /games with casual left the option off")
	}
	code, plain, _, raw := s.create(t, alice, createGameRequest{Name: "Plain table"})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %s", code, raw)
	}
	if settingsOf(t, s.lobby, plain.ID).Casual {
		t.Error("a table created without casual has it on")
	}
}
