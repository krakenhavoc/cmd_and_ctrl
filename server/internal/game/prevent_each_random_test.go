package game

import (
	"testing"

	"github.com/google/uuid"
)

// Mod.EachRandomUpTo (Tornellan Protector, S82 S9-20) is preventFromSource's
// alone, and never beside a charge or a to-and-by pin.
func TestEachRandomUpToIsPreventFromSourcesAlone(t *testing.T) {
	ok := Mod{Kind: ModPreventFromSource, Player: uuid.New(), EachRandomUpTo: 3}
	if p := nextFromSourceModProblem(ok); p != "" {
		t.Fatalf("a sound shield was refused: %s", p)
	}
	for name, m := range map[string]Mod{
		"negative":        {Kind: ModPreventFromSource, Player: uuid.New(), EachRandomUpTo: -1},
		"with a charge":   {Kind: ModPreventFromSource, Objects: []ObjectRef{{ID: uuid.New()}}, Amount: 2, EachRandomUpTo: 3},
		"to and by":       {Kind: ModPreventFromSource, AndDealtBy: true, EachRandomUpTo: 3},
		"on another kind": {Kind: ModPreventNextFromSource, Objects: []ObjectRef{{ID: uuid.New()}}, EachRandomUpTo: 3},
		"on a non-shield": {Kind: ModPreventDamage, Amount: 2, EachRandomUpTo: 3},
	} {
		if nextFromSourceModProblem(m) == "" {
			t.Errorf("%s: accepted", name)
		}
	}
	g := newActiveGame(t)
	g.WithWriteLock(func() {
		if g.PreventDamageFromSourceThisTurnForEffect(DamageShield{ProtectPlayer: g.Seats[0].ID, Amount: 2, EachRandomUpTo: 3}) {
			t.Error("a shield with a charge and a random amount was registered")
		}
		if !g.PreventDamageFromSourceThisTurnForEffect(DamageShield{ProtectPlayer: g.Seats[0].ID, EachRandomUpTo: 3}) {
			t.Error("a random-amount shield over a player was refused")
		}
	})
}
