package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// issue7974_declarations_test.go pins what #7974 declares, on the judged
// windows' cards and on every card with the same clause.

func specs7974(t *testing.T) map[string]effects.Spec {
	t.Helper()
	out := map[string]effects.Spec{}
	for _, s := range effects.All() {
		out[s.Name] = s
	}
	return out
}

func TestIssue7974SpareSubtypes(t *testing.T) {
	all := specs7974(t)
	const kin = "Insect,Rat,Spider,Squirrel"
	if s := all["Swarmyard Massacre"].Purpose.Sweep; s.Amount != 2 || s.AmountCounted != game.SweepCountSubtypeYouControl ||
		s.CountSubtype != kin || s.SparesSubtype != kin || s.Partial {
		t.Errorf("Swarmyard Massacre's sweep: %+v", s)
	}
	for name, spares := range map[string]string{
		"Whelming Wave": "Kraken,Leviathan,Octopus,Serpent", "Stonehide Ancient": "Dragon", "Rat of God": "Rat",
		"Breath Weapon": "Dragon", "Wakening Sun's Avatar": "Dinosaur",
	} {
		if s := all[name].Purpose.Sweep; s.SparesSubtype != spares || s.Partial {
			t.Errorf("%s: %+v, want it to spare %s and nothing else", name, s, spares)
		}
	}
}
