package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const kickCopyReflection = "491dc110-b459-412e-8a0b-45e5744ee8d1"

// kickCopyReflect casts a creature spell and, in response, Mystic Reflection on
// `onto`, and returns the creature that entered as a copy.
func kickCopyReflect(t *testing.T, g *game.Game, name, oracle string, params game.CastSpellParams, onto uuid.UUID) game.Card {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.HandCardFull(me, name, "Creature — Elemental", "{X}{G}", oracle, nil)
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.CastCatalogSpell(t, g, "Mystic Reflection", "Instant", kickCopyReflection, effectstest.CardTarget(onto))
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(id)
	if want, _ := g.LookupCardForEffect(onto); !ok || c.Name != want.Name {
		t.Fatalf("%s entered as %q, want %q", name, c.Name, want.Name)
	}
	return c
}

// CR 607.5: "for each time it was kicked" on the copied card is not linked to
// the bargain cost of the card this was.
func TestABargainedCreatureEnteringAsAKickerCreatureWasNotKicked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	food := effectstest.B12Permanent(g, me.ID, "Food", "Token Artifact — Food")
	wolfbriar := effectstest.PushCatalogPermanent(g, me.ID, "Wolfbriar Elemental", "Creature — Elemental", effectstest.WolfbriarOracle, false)
	c := kickCopyReflect(t, g, "Diminisher Witch", "c2283655-f6b8-4399-ba1f-68a7107f9485",
		game.CastSpellParams{OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{food}}, wolfbriar)
	if n := game.CardKickedTimes(c); n != 0 {
		t.Errorf("the copy was kicked %d times, want 0", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wolf" {
			t.Error("a Wolf was made for a bargain")
		}
	}
}

// CR 616.1f: the card's own "if this creature was kicked, it enters with a
// counter" is not on the permanent once it enters as something else. The copied
// card's clause applies instead, with the spell's X (CR 107.3m).
func TestACreatureEnteringAsACopyLosesItsOwnCastCounters(t *testing.T) {
	const skeleton, hangarback, ballista = "712d7eb4-4044-4852-a5da-57635d3086b0", "dde55256-5259-44e7-a267-fca45a7f0d04", "4b515bb0-f275-4400-8032-3173b799ab40"
	for _, tc := range []struct {
		name, oracle string
		params       game.CastSpellParams
		onto, copied string
		want         int
	}{
		{"Urborg Skeleton", skeleton, game.CastSpellParams{OptionalCosts: []int{0}}, "Bear", "", 0},
		{"Urborg Skeleton", skeleton, game.CastSpellParams{OptionalCosts: []int{0}}, "Another Skeleton", skeleton, 0},
		{"Hangarback Walker", hangarback, game.CastSpellParams{XValue: 2}, "Bear", "", 0},
		{"Hangarback Walker", hangarback, game.CastSpellParams{XValue: 2}, "Walking Ballista", ballista, 2},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		onto := effectstest.B12Push(g, g.Seats[g.Turn.ActiveSeat].ID, tc.onto, "Creature — Bear", tc.copied, 2, 2)
		c := kickCopyReflect(t, g, tc.name, tc.oracle, tc.params, onto)
		if got := c.Counters[game.CounterPlusOne]; got != tc.want {
			t.Errorf("%s entering as %s has %d +1/+1 counters, want %d", tc.name, tc.onto, got, tc.want)
		}
	}
}

func TestTheTokenOfACopiedKickedSpellLosesItsOwnCountersUnderEssenceOfTheWild(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id, err := effectstest.CastWithOptionalCosts(t, g, "Urborg Skeleton", "Creature — Skeleton", "712d7eb4-4044-4852-a5da-57635d3086b0", nil, []int{0}, nil)
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.CastCatalogSpell(t, g, "Double Major", "Instant", effectstest.OracleDoubleMajor, effectstest.CardTarget(id))
	effectstest.B12Push(g, g.Seats[g.Turn.ActiveSeat].ID, "Essence of the Wild", "Creature — Avatar", "9d105f83-583d-438b-8f26-b39e818ed295", 6, 6)
	effectstest.PassPriorityAroundTable(t, g)
	tokens, cards := effectstest.CopiesOnBattlefield(g, "Essence of the Wild")
	if len(tokens) != 1 || len(cards) != 2 {
		t.Fatalf("%d tokens and %d cards are Essences, want 1 and 2", len(tokens), len(cards))
	}
	for _, c := range append(tokens, cards...) {
		if len(c.Counters) != 0 {
			t.Errorf("an Essence (token=%v) entered with %v", c.IsToken(), c.Counters)
		}
	}
}
