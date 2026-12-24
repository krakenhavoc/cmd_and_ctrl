package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_trigger_picks_test.go is #7656's three switches: CommanderLosesCounters
// (commander_counters.go), DeclinePutForSpareDrop (put_spare_drop.go) and
// TokenRowsPayLife (token_row_life.go).

// triggerPick is the bot's own trigger, from src, picking one of targets.
func triggerPick(t *testing.T, src protocol.CardView, label string, targets ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{src}, targets...)...),
		withTurn(8, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "pick", Kind: "pick_target", Chooser: seatID(0).String(), Source: src.InstanceID,
			Reason: "target", SharedTargetKey: "oracle|triggered|0|" + label + "|step0",
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1},
		}))
	in := input(0, v)
	for _, c := range targets {
		in.Moves = append(in.Moves, choiceMove(t, 0, "pick", c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	return in
}

func grownCommander(counters int) protocol.CardView {
	return creature(cardID(2), 1, "Commander", 3+counters, 3+counters, func(c *protocol.CardView) {
		c.IsCommander = true
		if counters > 0 {
			c.Counters = map[string]int{"+1/+1": counters}
		}
	})
}

// A destroy trigger takes the commander four counters made a 7/7, not a
// 6/6: the counters do not come back from the command zone.
func TestADestroyTriggerCountsACommandersCounters(t *testing.T) {
	const label = "Lamentation — destroy target creature an opponent controls. You gain 3 life"
	src := creature(cardID(1), 0, "Lamentation", 5, 4)
	other := creature(cardID(3), 2, "Ogre", 6, 6)
	in := triggerPick(t, src, label, grownCommander(4), other)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Commander" {
		t.Errorf("the heuristic chose %q, want the 7/7 commander", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.CommanderLosesCounters = false })
	if got := chose(t, in, decide(t, off, in)); got != "Ogre" {
		t.Errorf("with CommanderLosesCounters off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// Without counters it comes back whole, so #2679's cap still decides.
	in = triggerPick(t, src, label, grownCommander(0), other)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Ogre" {
		t.Errorf("no counters: the heuristic chose %q, want the Ogre", got)
	}
	// Damage is not a removal, so the counters are not counted.
	in = triggerPick(t, src, "Pyrogoyf — that creature deals damage equal to its power to any target", grownCommander(4), other)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Ogre" {
		t.Errorf("a damage trigger: the heuristic chose %q, want the pick unchanged", got)
	}
}

// Hakbal's "you may put a land. If you don't, draw a card", with the
// turn's drop unused and one land in hand: the card, then the land.
func TestAPutTheLandDropMakesIsDeclinedForTheCard(t *testing.T) {
	answer := func(p *heuristic.Policy, played int, step string, put ...protocol.CardView) string {
		c := putChoice("put", "battlefield", put...)
		c.DeclineDraws = 1
		dragon := creature(cardID(9), 0, "Dragon", 6, 6)
		dragon.ManaCost = "{4}{R}{R}"
		hand := append([]protocol.CardView{dragon}, put...)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...), func(p *protocol.PlayerView) {
			p.LandDropsPerTurn, p.LandsPlayedThisTurn = 1, played
		}), newSeat(1)}, withBattlefield(land(cardID(30), 0), land(cardID(31), 0)), withTurn(6, 0, step), withChoice(c))
		if step != "postcombat_main" {
			v.Turn.Upcoming = []protocol.PlannedStepView{{Step: "postcombat_main"}}
		}
		in := input(0, v,
			choiceMove(t, 0, "put", "nothing", ids()),
			choiceMove(t, 0, "put", "land", ids(put[0].InstanceID)),
		)
		return chose(t, in, decide(t, p, in))
	}
	one, two := land(cardID(1), 0), land(cardID(2), 0)
	off := withConfig(func(c *heuristic.Config) { c.DeclinePutForSpareDrop = false })
	if got := answer(heuristic.New(), 0, "declare_attackers", one); got != "nothing" {
		t.Errorf("drop unused: chose %q, want the card", got)
	}
	if got := answer(off, 0, "declare_attackers", one); got != "land" {
		t.Errorf("with DeclinePutForSpareDrop off chose %q; the test no longer shows the difference", got)
	}
	if got := answer(heuristic.New(), 1, "declare_attackers", one); got != "land" {
		t.Errorf("drop used: chose %q, want the land", got)
	}
	if got := answer(heuristic.New(), 0, "declare_attackers", one, two); got != "land" {
		t.Errorf("two lands and one drop: chose %q, want the land", got)
	}
}

// Trading Post's Goat is worth no more for costing a life: a Blood's card
// comes first, and with nothing else to do the Goat is still made.
func TestATokenRowsLifeIsACost(t *testing.T) {
	const goat, card = "Goat", "Blood: draw a card"
	answers := func(a string) *protocol.PurposeView { return &protocol.PurposeView{Answers: &[]string{a}} }
	artifact := func(id, name string, row protocol.ActivatedAbilityView) protocol.CardView {
		return protocol.CardView{InstanceID: id, Name: name, TypeLine: "Artifact", KnownByYou: true,
			Owner: seatID(0).String(), Controller: seatID(0).String(), ActivatedAbilities: []protocol.ActivatedAbilityView{row}}
	}
	post := artifact(cardID(1), "Trading Post", protocol.ActivatedAbilityView{
		Label: "{1}, {T}, Pay 1 life: Create a 0/1 white Goat", TapCost: true, LifeCost: 1, Purpose: answers("makes_blocker")})
	blood := artifact(cardID(2), "Blood", protocol.ActivatedAbilityView{
		Label: "{1}, {T}, Sacrifice this artifact: Draw a card", TapCost: true, SacrificeSelf: true, Purpose: answers("value")})
	v := newView([]protocol.PlayerView{newSeat(0, withLife(32)), newSeat(1)},
		withBattlefield(post, blood), withTurn(10, 0, "precombat_main"))
	goatMove := activateMove(t, 0, post.InstanceID, goat, payLife(1))
	in := input(0, v, passMove(0), goatMove, activateMove(t, 0, blood.InstanceID, card, nil))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != card {
		t.Errorf("the heuristic chose %q, want the card", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.TokenRowsPayLife = false })
	if got := chose(t, in, decide(t, off, in)); got != goat {
		t.Errorf("with TokenRowsPayLife off the heuristic chose %q; the test no longer shows the difference", got)
	}
	in = input(0, v, passMove(0), goatMove)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != goat {
		t.Errorf("with nothing else to do the heuristic chose %q, want the Goat", got)
	}
}
