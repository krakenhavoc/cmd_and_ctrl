package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entry_punisher_test.go: #9415, a creature entering under an opponent's
// Blood Seeker at the bot's last life.

// punishRow adds a row to a card.
func punishRow(kind, label string, pv *protocol.PurposeView) cardOpt {
	return func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: kind, Label: label, Purpose: pv})
	}
}

// bloodSeeker is a punisher as the catalog declares it.
func bloodSeeker(n, controller int, anyPlayer bool) protocol.CardView {
	return creature(cardID(n), controller, "Blood Seeker", 1, 1, punishRow("triggered", "That player loses 1 life",
		&protocol.PurposeView{Fires: "opponent_creature_enters", EntererLosesLife: 1, EntererAnyPlayer: anyPlayer}))
}

func freeEntries(c *heuristic.Config) { c.RefuseFatalEntries = false }

const castsIt = "Cast it"

// entryTable is the bot's main phase at `life` with `card` in hand and
// `board` on the battlefield.
func entryTable(t *testing.T, life int, card protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	in := handTable(card, board, withMana(castMove(t, 0, card.InstanceID, castsIt), card.ManaCost), onStep("precombat_main"))
	in.View.Seats[0].Life = life
	return in
}

func tokenSorcery(pv *protocol.PurposeView) protocol.CardView {
	return creature(cardID(20), 0, "Spell", 0, 0, func(c *protocol.CardView) { c.TypeLine, c.Purpose = "Sorcery", pv })
}

func TestNoCreatureCastForTheLastLife(t *testing.T) {
	seeker := bloodSeeker(30, 1, false)
	bear := func(opts ...cardOpt) protocol.CardView { return creature(cardID(20), 0, "Bear", 4, 4, opts...) }
	tokens := func(n int) *protocol.PurposeView { return &protocol.PurposeView{Tokens: n, CreatureTokens: n} }
	mage := creature(cardID(31), 0, "Payoff", 1, 1, punishRow("triggered", "Whenever you cast a spell",
		&protocol.PurposeView{CastPayoff: &protocol.CastPayoffView{DamageEachOpponent: 2}}))
	low := func(in aiseat.Input, life int) aiseat.Input {
		in.View.Seats[1].Life = life
		return in
	}
	for name, tc := range map[string]struct {
		in      aiseat.Input
		refused bool
	}{
		"at 1 life":                       {entryTable(t, 1, bear(), seeker), true},
		"at 2 life":                       {entryTable(t, 2, bear(), seeker), false},
		"at 2 life under two":             {entryTable(t, 2, bear(), seeker, bloodSeeker(32, 2, false)), true},
		"no punisher":                     {entryTable(t, 1, bear()), false},
		"the bot's own":                   {entryTable(t, 1, bear(), bloodSeeker(30, 0, false)), false},
		"the bot's own, on every player":  {entryTable(t, 1, bear(), bloodSeeker(30, 0, true)), true},
		"a creature that makes two":       {entryTable(t, 3, bear(func(c *protocol.CardView) { c.Purpose = tokens(2) }), seeker), true},
		"its enters life gain comes late": {entryTable(t, 1, bear(func(c *protocol.CardView) { c.Purpose = &protocol.PurposeView{LifeGain: 5} }), seeker), true},
		"no creature":                     {entryTable(t, 1, bear(func(c *protocol.CardView) { c.TypeLine = "Artifact" }), seeker), false},
		"two tokens at 2 life":            {entryTable(t, 2, tokenSorcery(tokens(2)), seeker), true},
		"two tokens at 3 life":            {entryTable(t, 3, tokenSorcery(tokens(2)), seeker), false},
		"tokens after a life gain":        {entryTable(t, 1, tokenSorcery(&protocol.PurposeView{Tokens: 1, CreatureTokens: 1, LifeGain: 3}), seeker), false},
		"noncreature tokens":              {entryTable(t, 1, tokenSorcery(&protocol.PurposeView{Tokens: 2}), seeker), false},
		"a Platinum Angel":                {entryTable(t, 1, bear(punishRow("static", "You can't lose the game.", nil)), seeker), false},
		"under a Torpor Orb": {entryTable(t, 1, bear(), seeker,
			creature(cardID(33), 2, "Torpor Orb", 0, 0, punishRow("static", "Creatures entering don't cause abilities to trigger.", nil))), false},
		"a cast trigger kills its controller first": {low(entryTable(t, 1, bear(), seeker, mage), 2), false},
		"a cast trigger that falls short":           {low(entryTable(t, 1, bear(), seeker, mage), 3), true},
	} {
		t.Run(name, func(t *testing.T) {
			on := valueOfMove(t, heuristic.New(), tc.in, 1)
			off := valueOfMove(t, withConfig(freeEntries), tc.in, 1)
			if refused := on != off; refused != tc.refused {
				t.Errorf("cast is worth %.2f with the switch and %.2f without, want refused: %v", on, off, tc.refused)
			}
			if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); tc.refused && got != passIt {
				t.Errorf("chose %q; it is the bot's last life", got)
			}
		})
	}
	in := entryTable(t, 1, bear(), seeker)
	if got := chose(t, in, decide(t, withConfig(freeEntries), in)); got != castsIt {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}

// A creature land and a token-making activation are read as a cast is.
func TestNoFatalLandDropOrToken(t *testing.T) {
	seeker := bloodSeeker(30, 1, false)
	arbor := creature(cardID(20), 0, "Dryad Arbor", 1, 1, func(c *protocol.CardView) { c.TypeLine, c.ManaCost = "Land Creature — Forest Dryad", "" })
	maker := creature(cardID(21), 0, "Maker", 1, 1, func(c *protocol.CardView) {
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: "Make a token", Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1}}}
	})
	for name, m := range map[string]legal.Move{
		"land":  landMove(t, 0, arbor.InstanceID),
		"token": activateMove(t, 0, maker.InstanceID, "Make a token", nil),
	} {
		for _, life := range []int{1, 2} {
			in := handTable(arbor, []protocol.CardView{seeker, maker}, m, onStep("precombat_main"))
			in.View.Seats[0].Life = life
			on, off := valueOfMove(t, heuristic.New(), in, 1), valueOfMove(t, withConfig(freeEntries), in, 1)
			if (on != off) != (life == 1) {
				t.Errorf("%s at %d life: %.2f with the switch, %.2f without", name, life, on, off)
			}
		}
	}
}
