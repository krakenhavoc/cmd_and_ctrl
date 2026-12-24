package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap34_together_test.go — tap34, #7880. The held-cards judge
// counted each held card payable on its own, so a payment that left one
// Mountain read as well as one that left two beside Lightning Bolt and
// Shock. Its score now also counts how many held cards the sources left
// pay one after another (heldJudge.together), right after the count of
// cards payable alone.

// tap34Board puts the named sources on seat 0's battlefield in order.
// "Elves" is Llanowar Elves and "Simic Signet" tap32's Signet; every
// other name is a land whose type line gives its basic types.
func tap34Board(t *testing.T, g *Game, p *Player, names ...string) map[string][]uuid.UUID {
	t.Helper()
	types := map[string]string{
		"Forest": "Basic Land — Forest", "Mountain": "Basic Land — Mountain", "Island": "Basic Land — Island",
		"Swamp": "Basic Land — Swamp", "Plains": "Basic Land — Plains",
		"Sheltered Thicket": "Land — Mountain Forest", "Volcanic Island": "Land — Island Mountain",
		"Badlands": "Land — Swamp Mountain",
	}
	out := map[string][]uuid.UUID{}
	for _, n := range names {
		var id uuid.UUID
		switch n {
		case "Elves":
			id = tap32Elves(g, p)
		case "Simic Signet":
			id = tap32Signet(g, p)
		default:
			tl, ok := types[n]
			if !ok {
				t.Fatalf("no type line for %q", n)
			}
			id = pushBattlefieldForTest(g, p.ID, n, tl, "")
		}
		out[n] = append(out[n], id)
	}
	return out
}

// tap34CastsAll casts `first` auto-tapped, then each held card in order,
// and fails for each one refused.
func tap34CastsAll(t *testing.T, g *Game, p *Player, first uuid.UUID, held ...uuid.UUID) {
	t.Helper()
	castHeld(t, g, p, first)
	for i, id := range held {
		if err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Errorf("held card %d refused after the first payment: %v", i+1, err)
		}
	}
}

// The filed board: Grizzly Bears {1}{G} beside Lightning Bolt and Shock.
// The Elves and the Forest pay; both Mountains stay.
func TestAutoTapKeepsTwoMountainsForTwoHeldRedCards(t *testing.T) {
	g, p := tap32Table(t)
	b := tap34Board(t, g, p, "Elves", "Forest", "Mountain", "Mountain")
	bolt := pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	shock := pushHandSpell(p, "Shock", "Instant", "{R}")
	bears := pushHandSpell(p, "Grizzly Bears", "Creature — Bear", "{1}{G}")
	castHeld(t, g, p, bears)
	heldUntapped(t, g, map[string]uuid.UUID{"first Mountain": b["Mountain"][0], "second Mountain": b["Mountain"][1]})
	for i, id := range []uuid.UUID{bolt, shock} {
		if err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Errorf("held card %d refused: %v", i+1, err)
		}
	}
}

// {2}{G} beside {R}{G} and {R}: Sheltered Thicket, a Mountain and the
// Swamp pay, so the Forest and two Mountains stay.
func TestAutoTapSpendsTheSwampToKeepTwoMountainsForTwoHeldCards(t *testing.T) {
	g, p := tap32Table(t)
	tap34Board(t, g, p, "Sheltered Thicket", "Mountain", "Forest", "Mountain", "Swamp", "Mountain")
	a := pushHandSpell(p, "Gruul charm", "Instant", "{R}{G}")
	b := pushHandSpell(p, "Shock", "Instant", "{R}")
	tap34CastsAll(t, g, p, pushHandSpell(p, "Cultivate", "Sorcery", "{2}{G}"), a, b)
}

// {2} beside {U} and {2}{U}: Island and Volcanic Island stay.
func TestAutoTapKeepsBothBlueSourcesForTwoHeldBlueCards(t *testing.T) {
	g, p := tap32Table(t)
	tap34Board(t, g, p, "Badlands", "Island", "Swamp", "Sheltered Thicket", "Forest", "Volcanic Island")
	a := pushHandSpell(p, "Opt", "Instant", "{U}")
	b := pushHandSpell(p, "Think Twice's cousin", "Instant", "{2}{U}")
	tap34CastsAll(t, g, p, pushHandSpell(p, "Mind Stone", "Artifact", "{2}"), a, b)
}

// Guard: one held red card. The Forest and a Mountain pay, and the Elves
// stay untapped as before (#6690's Keep).
func TestAutoTapStillKeepsTheElvesForOneHeldRedCard(t *testing.T) {
	g, p := tap32Table(t)
	b := tap34Board(t, g, p, "Elves", "Forest", "Mountain", "Mountain")
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	castHeld(t, g, p, pushHandSpell(p, "Grizzly Bears", "Creature — Bear", "{1}{G}"))
	heldUntapped(t, g, map[string]uuid.UUID{"Elves": b["Elves"][0]})
}

// Guard: two held red cards and one Mountain. No payment keeps both, so
// the Elves stay untapped as before.
func TestAutoTapStillKeepsTheElvesWhenNoPaymentKeepsBothHeldCards(t *testing.T) {
	g, p := tap32Table(t)
	b := tap34Board(t, g, p, "Elves", "Forest", "Mountain", "Island")
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	pushHandSpell(p, "Shock", "Instant", "{R}")
	castHeld(t, g, p, pushHandSpell(p, "Grizzly Bears", "Creature — Bear", "{1}{G}"))
	heldUntapped(t, g, map[string]uuid.UUID{"Elves": b["Elves"][0], "Mountain": b["Mountain"][0]})
}
