package testsr

import (
	"fmt"
	"maps"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_own_entry_test.go — #7931: a permanent's own plain "enters
// tapped" or "enters with N counters" beside an opponent's "enters tapped"
// is not an order prompt. The engine half is
// game/replacement_order_skips_test.go.

// undeclared runs the test with `strip` applied to a copy of every catalog
// replacement, so the table asks the order the declarations skip.
func undeclared(t *testing.T, strip func(*game.ReplacementEffect)) {
	t.Helper()
	prev := game.CatalogReplacements
	game.CatalogReplacements = func(key string) []game.ReplacementEffect {
		out := append([]game.ReplacementEffect(nil), prev(key)...)
		for i := range out {
			strip(&out[i])
		}
		return out
	}
	t.Cleanup(func() { game.CatalogReplacements = prev })
}

// openOrder is the open order prompt, or nil.
func openOrder(g *game.Game) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceReplacementOrder {
			return c
		}
	}
	return nil
}

func permutations(ids []game.ReplacementEffectID) [][]game.ReplacementEffectID {
	if len(ids) < 2 {
		return [][]game.ReplacementEffectID{ids}
	}
	var out [][]game.ReplacementEffectID
	for i := range ids {
		rest := append(append([]game.ReplacementEffectID(nil), ids[:i]...), ids[i+1:]...)
		for _, p := range permutations(rest) {
			out = append(out, append([]game.ReplacementEffectID{ids[i]}, p...))
		}
	}
	return out
}

type ownEntryCase struct {
	name, typeLine string
	power          int
	mine, theirs   []string
}

// enter puts the permanent onto the battlefield from hand.
func (tc ownEntryCase) enter(t *testing.T) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, n := range tc.mine {
		seedReplacementCard(t, g, n, me.ID)
	}
	for _, n := range tc.theirs {
		seedReplacementCard(t, g, n, opp.ID)
	}
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: tc.name, TypeLine: tc.typeLine, OracleID: catalogOracleOf(t, tc.name),
		Power: tc.power, Toughness: tc.power, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		if _, err := g.PutFromHandOntoBattlefieldForEffect(id, game.HandEntryOptions{Controller: me.ID}); err != nil {
			t.Fatal(err)
		}
	})
	return g, id
}

func entered(g *game.Game, id uuid.UUID) string {
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		return "not on the battlefield"
	}
	return fmt.Sprintf("tapped %v, counters %v", c.Tapped, maps.Clone(c.Counters))
}

func TestAnOwnPlainEntryEffectIsNotAPrompt(t *testing.T) {
	const land = "Land"
	cases := []struct {
		ownEntryCase
		want string
	}{
		{ownEntryCase{"Orzhov Basilica", land, 0, nil, []string{"Thalia, Heretic Cathar"}}, "tapped true, counters map[]"},
		{ownEntryCase{"Festering Thicket", "Land — Swamp Forest", 0, nil, []string{"Kismet"}}, "tapped true, counters map[]"},
		{ownEntryCase{"Temple of Triumph", land, 0, nil, []string{"Kismet", "Thalia, Heretic Cathar"}}, "tapped true, counters map[]"},
		{ownEntryCase{"Goldmire Bridge", "Artifact Land", 0, nil, []string{"Blind Obedience"}}, "tapped true, counters map[]"},
		{ownEntryCase{"Oathsworn Vampire", "Creature — Vampire Knight", 2, nil, []string{"Authority of the Consuls", "Urabrask the Hidden"}}, "tapped true, counters map[]"},
		{ownEntryCase{"Kalonian Hydra", "Creature — Hydra", 0, nil, []string{"Blind Obedience"}}, "tapped true, counters map[+1/+1:4]"},
		{ownEntryCase{"Kalonian Hydra", "Creature — Hydra", 0, nil, []string{"Kinjalli's Sunwing", "Thalia, Heretic Cathar"}}, "tapped true, counters map[+1/+1:4]"},
		// The counters are placed after the entry's own window, so the
		// doubler counts all of them.
		{ownEntryCase{"Kalonian Hydra", "Creature — Hydra", 0, []string{"Doubling Season"}, []string{"Blind Obedience"}}, "tapped true, counters map[+1/+1:8]"},
		{ownEntryCase{"Kalonian Hydra", "Creature — Hydra", 0, []string{"Grumgully, the Generous", "Doubling Season"}, []string{"Blind Obedience"}}, "tapped true, counters map[+1/+1:10]"},
		{ownEntryCase{"Deep Forest Hermit", "Creature — Elf Druid", 1, nil,
			[]string{"Authority of the Consuls", "Imposing Sovereign", "Thalia, Heretic Cathar"}}, "tapped true, counters map[time:3]"},
		{ownEntryCase{"Mossborn Hydra", "Creature — Elemental Hydra", 0, nil, []string{"Authority of the Consuls"}}, "tapped true, counters map[+1/+1:1]"},
		{ownEntryCase{"Arixmethes, Slumbering Isle", "Legendary Creature — Kraken", 12, nil, []string{"Blind Obedience"}}, "tapped true, counters map[slumber:5]"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprint(tc.name, tc.mine, tc.theirs), func(t *testing.T) {
			g, id := tc.enter(t)
			if openOrder(g) != nil || entered(g, id) != tc.want {
				t.Fatalf("prompt %v, %s; want no prompt and %s", openOrder(g) != nil, entered(g, id), tc.want)
			}
			// Every order the prompt would have offered gives that entry.
			undeclared(t, func(r *game.ReplacementEffect) {
				if ownEntryRow(*r) {
					r.Modification = game.ReplacementModification{}
				}
			})
			g, _ = tc.enter(t)
			if openOrder(g) == nil {
				t.Fatal("control: with no declaration nothing is asked either")
			}
			for _, order := range permutations(openOrder(g).ReplacementEffectIDs) {
				g, id := tc.enter(t)
				c := openOrder(g)
				if err := g.ResolveReplacementOrder(c.ID, c.Chooser, order); err != nil {
					t.Fatal(err)
				}
				if got := entered(g, id); openOrder(g) != nil || got != tc.want {
					t.Errorf("order %v: %s, want %s", order, got, tc.want)
				}
			}
		})
	}
}

// An entry with a condition, a question or a count that isn't printed is no
// declared change, and Gond Gate makes even a Guildgate's order matter.
func TestAnOwnEntryEffectThatIsNotPlainStillAsks(t *testing.T) {
	for _, tc := range []ownEntryCase{
		{"Glacial Fortress", "Land", 0, nil, []string{"Kismet"}},
		{"Necroblossom Snarl", "Land", 0, nil, []string{"Kismet"}},
		{"Blood Crypt", "Land — Swamp Mountain", 0, nil, []string{"Kismet"}},
		{"Azorius Guildgate", "Land — Gate", 0, []string{"Gond Gate"}, []string{"Kismet"}},
		{"Kalonian Hydra", "Creature — Hydra", 0, []string{"Master Biomancer"}, []string{"Blind Obedience"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, id := tc.enter(t)
			if openOrder(g) == nil {
				t.Errorf("no order prompt; %s", entered(g, id))
			}
		})
	}
}

// Unleash (Tesak grants it to Dogs) beside "enters tapped" asks its own
// "may" and no order.
func TestUnleashUnderATapEffectAsksOnlyItsMay(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.RiotPush(g, me.ID, "Tesak, Judith's Hellhound", "Legendary Creature — Elemental Dog", unleashTesakOracle, 3, 3, 0)
		seedReplacementCard(t, g, "Blind Obedience", g.Seats[1].ID)
		dog := effectstest.CastCatalogSpell(t, g, "Hound", "Creature — Dog", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
		if openOrder(g) != nil {
			t.Fatal("the order was asked")
		}
		answerUnleash(t, g, yes)
		effectstest.PassPriorityAroundTable(t, g)
		want := "tapped true, counters map[]"
		if yes {
			want = "tapped true, counters map[+1/+1:1]"
		}
		if got := entered(g, dog); got != want {
			t.Errorf("answered %v: %s, want %s", yes, got, want)
		}
	}
}
