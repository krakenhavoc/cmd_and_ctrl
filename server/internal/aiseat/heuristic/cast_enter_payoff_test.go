package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_enter_payoff_test.go covers Config.PriceCastEnterPayoffs (#7317's
// first step): a creature spell is worth the bot's own declared
// creature-enter rows that its entry fires.

func castEnterFlat() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceCastEnterPayoffs = false
	return c
}

// enterEngine is an enchantment with a creature_enters row.
func enterEngine(id string, controller int, name string, pp protocol.PurposeView) protocol.CardView {
	pp.Fires = "creature_enters"
	return protocol.CardView{InstanceID: id, Name: name, TypeLine: "Enchantment", ManaCost: "{2}{G}",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(), KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "a creature enters", Purpose: &pp}}}
}

// enterGain is what `board` adds to the cast of c.
func enterGain(t *testing.T, cfg heuristic.Config, c, board protocol.CardView) float64 {
	t.Helper()
	without, _ := castRank(t, cfg, c)
	with, _ := castRank(t, cfg, c, board)
	return with - without
}

func TestACreatureCastCountsTheEnterTriggersItFires(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	w := cfg.Weights
	small := creature(cardID(3), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	big := creature(cardID(3), 0, "Centaur Courser", 3, 3, withCost("{2}{G}"))
	tribute := enterEngine(cardID(2), 0, "Tribute to the World Tree", protocol.PurposeView{Draws: 1, EnteringCounters: 2, DrawsAtPower: 3})
	henge := enterEngine(cardID(2), 0, "The Great Henge", protocol.PurposeView{Draws: 1, EnteringCounters: 1})
	project := enterEngine(cardID(2), 0, "Guardian Project", protocol.PurposeView{Draws: 1})
	hydra := creature(cardID(3), 0, "Hydra", 1, 1, withCost("{2}{G}"))
	hydra.Purpose = &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", Amount: 2}}}
	counter := w.Power + w.Toughness
	for _, tc := range []struct {
		name  string
		c     protocol.CardView
		board protocol.CardView
		want  float64
	}{
		{"Purphoros: 2 damage to each of three opponents", small, purphoros(cardID(2), 0), 6 * cfg.DamageToOpponent},
		{"Guardian Project: a card", small, project, w.Hand},
		{"The Great Henge: a counter and a card", small, henge, w.Hand + counter},
		{"Elemental Bond: a card at power 3", big, elementalBond(cardID(2), 0), w.Hand},
		{"Elemental Bond: nothing at power 2", small, elementalBond(cardID(2), 0), 0},
		{"Elemental Bond: the counters it enters with count", hydra, elementalBond(cardID(2), 0), w.Hand},
		{"Tribute: a card at power 3", big, tribute, w.Hand},
		{"Tribute: two counters below it", small, tribute, 2 * counter},
	} {
		on, off := enterGain(t, cfg, tc.c, tc.board), enterGain(t, castEnterFlat(), tc.c, tc.board)
		if math.Abs(on-off-tc.want) > 1e-9 {
			t.Errorf("%s: the switch adds %.3f, want %.3f", tc.name, on-off, tc.want)
		}
	}
}

// Nothing is added for a spell that is not a creature, for an opponent's
// row, or for a trigger that declares neither form: Coercive Recruiter's is
// limited to Pirates and its row says only what it does to its target.
func TestAnEnterTriggerTheCastDoesNotFireAddsNothing(t *testing.T) {
	bears := creature(cardID(3), 0, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	rock := protocol.CardView{InstanceID: cardID(3), Name: "Mind Stone", TypeLine: "Artifact", ManaCost: "{2}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	recruiter := creature(cardID(2), 0, "Coercive Recruiter", 4, 3)
	recruiter.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Gain control of target creature until end of turn",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}}}
	for _, tc := range []struct {
		name     string
		c, board protocol.CardView
	}{
		{"a noncreature spell", rock, purphoros(cardID(2), 0)},
		{"an opponent's Elemental Bond", bears, elementalBond(cardID(2), 1)},
		{"an opponent's Purphoros", bears, purphoros(cardID(2), 1)},
		{"a once-each-turn row, which may have fired", bears,
			enterEngine(cardID(2), 0, "First Each Turn", protocol.PurposeView{Draws: 1, OncePerTurn: true})},
		{"Coercive Recruiter beside a creature that is no Pirate", bears, recruiter},
	} {
		on, off := enterGain(t, heuristic.DefaultConfig(), tc.c, tc.board), enterGain(t, castEnterFlat(), tc.c, tc.board)
		if math.Abs(on-off) > 1e-9 {
			t.Errorf("%s: the switch adds %.3f, want nothing", tc.name, on-off)
		}
	}
}

// With Elemental Bond out, the 3/3 that draws a card beats the 2/4 flier.
func TestElementalBondPicksTheCreatureThatDraws(t *testing.T) {
	courser := creature(cardID(3), 0, "Centaur Courser", 3, 3, withCost("{2}{G}"))
	flier := creature(cardID(4), 0, "Thought Harvester", 2, 4, withCost("{2}{G}"), keywords("flying"))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(courser, flier)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(lands(3), elementalBond(cardID(2), 0))...), withTurn(5, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, flier.InstanceID, "cast the flier"), castMove(t, 0, courser.InstanceID, "cast the Courser"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "cast the Courser" {
		t.Errorf("chose %q, want the creature that draws", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(castEnterFlat()), in)); got != "cast the flier" {
		t.Fatalf("with PriceCastEnterPayoffs off it chose %q; the test shows nothing", got)
	}
}
