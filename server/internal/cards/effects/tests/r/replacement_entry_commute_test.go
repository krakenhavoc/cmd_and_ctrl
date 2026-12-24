package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_entry_commute_test.go — #7745: an "enters tapped" effect
// beside an "enters with an additional counter" one, or two of those, give
// the same entry in either order, so the CR 616.1 prompt is not asked. The
// engine half is game/replacement_entry_commute_test.go.

func TestCommutingEntryEffectsAreNotAPrompt(t *testing.T) {
	warrior := game.Card{Name: "Warrior", TypeLine: "Token Creature — Elf Warrior", Power: 1, Toughness: 1}
	cases := []struct {
		name     string
		mine     []string // under the token's controller
		theirs   []string // under an opponent
		tokens   int
		counters int
		tapped   bool
	}{
		{"enters tapped and an extra counter", []string{"Bramblewood Paragon"}, []string{"Authority of the Consuls"}, 1, 1, true},
		{"two extra counters", []string{"Bramblewood Paragon", "Grumgully, the Generous"}, nil, 1, 2, false},
		{"two enters tapped and two extra counters", []string{"Bramblewood Paragon", "Grumgully, the Generous"},
			[]string{"Blind Obedience", "Thalia, Heretic Cathar"}, 1, 2, true},
		{"with a token doubler", []string{"Bramblewood Paragon", "Anointed Procession"}, []string{"Authority of the Consuls"}, 2, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0].ID, g.Seats[1].ID
			for _, n := range tc.mine {
				seedReplacementCard(t, g, n, me)
			}
			for _, n := range tc.theirs {
				seedReplacementCard(t, g, n, opp)
			}
			ids, err := g.CreateTokensForEffect(me, warrior, 1, game.TokenEntryOptions{})
			if err != nil || len(ids) != tc.tokens || replacementOrderPrompts(g) != 0 {
				t.Fatalf("tokens %v, err %v, %d ordering prompts; want %d tokens and none", ids, err, replacementOrderPrompts(g), tc.tokens)
			}
			for _, id := range ids {
				c, ok := g.LookupCardForEffect(id)
				if !ok || c.Tapped != tc.tapped || effectstest.CountersOn(g, id, game.CounterPlusOne) != tc.counters {
					t.Errorf("token tapped %v with %d counters, want tapped %v with %d",
						c.Tapped, effectstest.CountersOn(g, id, game.CounterPlusOne), tc.tapped, tc.counters)
				}
			}
		})
	}
}

// An entry effect that isn't one plain change still asks: Master
// Biomancer's counters are its power, and it makes the creature a Mutant.
// A tapland's own "enters tapped" under Kismet still asking is
// TestAFetchedLandsOwnRowIsTheChoosersAlone.
func TestAnUndeclaredEntryEffectStillPrompts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	seedReplacementCard(t, g, "Master Biomancer", me)
	seedReplacementCard(t, g, "Authority of the Consuls", opp)
	warrior := game.Card{Name: "Warrior", TypeLine: "Token Creature — Elf Warrior", Power: 1, Toughness: 1}
	if _, err := g.CreateTokensForEffect(me, warrior, 1, game.TokenEntryOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := replacementOrderPrompts(g); n != 1 {
		t.Errorf("%d ordering prompts, want 1", n)
	}
}
