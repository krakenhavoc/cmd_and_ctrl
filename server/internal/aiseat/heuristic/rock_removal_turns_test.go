package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rockBoard is a removal spell in the bot's hand on round `round`, with
// an opponent's tapped Sol Ring and a tapped 2/2 with a +1/+1 counter, and
// the two casts at them (judged-d4271053-510-s3's shape, #8103).
func rockBoard(t *testing.T, round int, aura bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	exile := earlyCard(30, "Banish", "Sorcery", "{1}{W}", func(c *protocol.CardView) { c.TargetMode = "permanent" })
	ring := earlyCard(60, "Sol Ring", "Artifact", "{1}", func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{Label: "Add {C}{C}", TapCost: true, Produced: "{C}{C}"}}
		c.Tapped = true
	})
	bear := creature(cardID(61), 1, "Biomancer", 2, 2, func(c *protocol.CardView) {
		c.Tapped, c.Counters = true, map[string]int{"+1/+1": 1}
	})
	ring.Owner, ring.Controller = seatID(1).String(), seatID(1).String()
	board := append(swamps(4, 40), ring, bear)
	if aura {
		board = append(board, earlyCard(62, "Arc", "Enchantment — Aura", "{2}{W}", func(c *protocol.CardView) {
			c.AttachedTo = &protocol.TargetRefView{Kind: "card", ID: bear.InstanceID}
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Enchanted creature is indestructible and goaded"}}
		}))
	}
	v := earlyBoard(round, []protocol.CardView{exile}, board)
	return v, []legal.Move{passMove(0),
		castMove(t, 0, exile.InstanceID, "Cast Banish at Sol Ring", cardTarget(ring.InstanceID)),
		castMove(t, 0, exile.InstanceID, "Cast Banish at Biomancer", cardTarget(bear.InstanceID))}
}

// rockPick is rockBoard's battlefield with Summon: Yojimbo's chapter I
// asking the bot to pick the exile's target: a pick_target, no hold.
func rockPick(t *testing.T, round int) aiseat.Input {
	t.Helper()
	v, _ := rockBoard(t, round, false)
	v.PendingChoices = append(v.PendingChoices, protocol.PendingChoiceView{
		ID: "chapter", Kind: "pick_target", Chooser: seatID(0).String(), Reason: "exile target artifact, enchantment, or tapped creature an opponent controls",
		PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
	})
	return input(0, v,
		choiceMove(t, 0, "chapter", "exile Sol Ring", map[string]any{"target": cardTarget(cardID(60))}),
		choiceMove(t, 0, "chapter", "exile Biomancer", map[string]any{"target": cardTarget(cardID(61))}))
}

// TestRemovalPricesAnOpposingRockByTheRoundsLeft: on round 4 a chapter's
// exile takes the opponent's Sol Ring over their 2/2
// (Config.RemovalPricesRockTurns, #8103); with the switch off it takes the
// 2/2. From round 8 on, and in a cast that could be held, the rock keeps
// its old price.
func TestRemovalPricesAnOpposingRockByTheRoundsLeft(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.RemovalPricesRockTurns = false })
	for _, tc := range []struct {
		pol   *heuristic.Policy
		name  string
		round int
		want  string
	}{
		{heuristic.New(), "on, round 4", 4, "exile Sol Ring"},
		{heuristic.New(), "on, round 2", 2, "exile Sol Ring"},
		{off, "off, round 4", 4, "exile Biomancer"},
		{heuristic.New(), "on, round 9", 9, "exile Biomancer"},
	} {
		in := rockPick(t, tc.round)
		if got := chose(t, in, decide(t, tc.pol, in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
	// A cast is weighed against holding it: the ring keeps its price there.
	v, moves := rockBoard(t, 4, false)
	if on, was := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, off, v, 1, moves...); on-was > 1e-9 || was-on > 1e-9 {
		t.Errorf("a cast at Sol Ring on round 4: %.2f, %.2f with the switch off; want the same", on, was)
	}
}

// TestRemovalChargesTheBotsOwnAuraOnItsPick: exiling a creature that wears
// the bot's own Aura loses the Aura too, so the pick is worth less than
// the same creature bare; with the switch off the Aura is not read.
func TestRemovalChargesTheBotsOwnAuraOnItsPick(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.RemovalPricesRockTurns = false })
	bare, bm := rockBoard(t, 9, false)
	worn, wm := rockBoard(t, 9, true)
	if b, w := valueOf(t, heuristic.New(), bare, 2, bm...), valueOf(t, heuristic.New(), worn, 2, wm...); w >= b-1e-9 {
		t.Errorf("the 2/2 with the bot's Aura %.2f, bare %.2f; want it lower", w, b)
	}
	if b, w := valueOf(t, off, bare, 2, bm...), valueOf(t, off, worn, 2, wm...); b-w > 1e-9 || w-b > 1e-9 {
		t.Errorf("switch off: the 2/2 with the bot's Aura %.2f, bare %.2f; want the same", w, b)
	}
}
