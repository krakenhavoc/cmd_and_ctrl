package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Round 11's seeds 15002 and 15004 (esper-control, turn 1): Hallowed
// Fountain went in tapped beside Bojuka Bog with nothing to cast, so
// the Bog entered tapped on turn 2 and Arcane Signet waited a turn.
func TestIdleTurnPlaysTheTaplandBeforeTheShockland(t *testing.T) {
	fountain := land(cardID(10), 0)
	fountain.Name, fountain.TypeLine = "Hallowed Fountain", "Land — Plains Island"
	fountain.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U}"}}
	fountain.Purpose = &protocol.PurposeView{LandEntry: "pay_life"}
	bog := land(cardID(11), 0)
	bog.Name, bog.TypeLine = "Bojuka Bog", "Land"
	bog.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
	bog.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	signet := artifact(cardID(12), 0, "Arcane Signet")
	signet.ManaCost = "{2}"
	signet.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|B}"}}
	confluence := spell(cardID(13), 0, "Mystic Confluence", "{3}{U}{U}{U}")
	archivist := creature(cardID(14), 0, "Archivist of Oghma", 2, 2, withCost("{1}{W}"))
	hand := []protocol.CardView{fountain, bog, signet, confluence, archivist}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withTurn(1, 0, "precombat_main"))
	// The shockland is offered first and fits the hand's colours better.
	moves := []legal.Move{passMove(0), landMove(t, 0, fountain.InstanceID), landMove(t, 0, bog.InstanceID)}
	in := input(0, v, moves...)
	if d := decide(t, heuristic.New(), in); moves[d.Index].Source.String() != bog.InstanceID {
		t.Fatalf("chose %s (%s), want Bojuka Bog on an idle turn", moves[d.Index].Source, d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.IdleTaplandBeforeShock = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); moves[d.Index].Source.String() != fountain.InstanceID {
		t.Fatalf("with IdleTaplandBeforeShock off chose %s (%s), want the Fountain as before", moves[d.Index].Source, d.Reason)
	}

	// With a one-drop the Fountain's mana buys something: it goes in
	// untapped and the Bog waits.
	one := creature(cardID(15), 0, "One-drop", 1, 1, withCost("{W}"))
	v = newView([]protocol.PlayerView{newSeat(0, withHand(append(hand, one)...)), newSeat(1)}, withTurn(1, 0, "precombat_main"))
	in = input(0, v, moves...)
	if d := decide(t, heuristic.New(), in); moves[d.Index].Source.String() != fountain.InstanceID {
		t.Fatalf("chose %s (%s), want the Fountain for the one-drop", moves[d.Index].Source, d.Reason)
	}
}
