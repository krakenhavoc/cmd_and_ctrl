package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_rock_dead_reanimation_test.go is the reanimation half of
// Config.SpareRockWantsOnColor (bot379, spare_rock_dead_reanimation.go), on
// the board of seed 37910302, round 5, seat 2: Deadly Dispute
// in hand beside Zombify and Dread Return, every graveyard empty of
// creature cards, five Swamps, Arcane Signet. The end step before the bot's
// turn. Every card is black and every source makes black, so colorGap
// leaves nothing out and only the reanimation test moves the want.

func reanimationSpell(id, name, cost string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Reanimates: true}}}
	return c
}

// deadReanimationDispute is that board, with `graveyard` in seat 1's
// graveyard, offering a pass and Deadly Dispute sacrificing the Signet.
func deadReanimationDispute(t *testing.T, graveyard ...protocol.CardView) aiseat.Input {
	t.Helper()
	dispute := spell(cardID(20), 0, "Deadly Dispute", "{1}{B}")
	dispute.Purpose = &protocol.PurposeView{Draws: 2, Tokens: 1, Answers: &[]string{"sac_outlet"}}
	zombify := reanimationSpell(cardID(21), "Zombify", "{3}{B}")
	dread := reanimationSpell(cardID(22), "Dread Return", "{2}{B}{B}")
	signet := rampRock(cardID(7), "Arcane Signet", "{2}", "{B}")
	lands := []protocol.CardView{onColorBasic(cardID(1), "Swamp", "{B}"), onColorBasic(cardID(2), "Swamp", "{B}"),
		onColorBasic(cardID(3), "Swamp", "{B}"), onColorBasic(cardID(4), "Swamp", "{B}"), onColorBasic(cardID(5), "Swamp", "{B}")}
	other := newSeat(1)
	other.Graveyard = protocol.ZoneView{Kind: "graveyard", Owner: seatID(1).String(), Count: len(graveyard), Cards: graveyard}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(dispute, zombify, dread)), other, newSeat(2), newSeat(3)},
		withBattlefield(append(lands, signet)...), withTurn(5, 3, "end"))
	return input(0, v, passMove(0),
		legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
			Label: "Cast Deadly Dispute", Source: uuid.MustParse(cardID(20)),
			Params: mustJSON(t, map[string]any{"instance_id": cardID(20), "from_zone": "hand", "sacrifice_ids": []string{cardID(7)}})})
}

func deadReanimationPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SpareRockWantsOnColor = on
	return heuristic.NewWithConfig(cfg)
}

func TestDisputeCashesARockTheTargetlessReanimationCantUse(t *testing.T) {
	in := deadReanimationDispute(t)
	if got := chose(t, in, decide(t, deadReanimationPolicy(false), in)); got != "Pass priority" {
		t.Fatalf("with SpareRockWantsOnColor off the bot chose %q; this board no longer shows the problem", got)
	}
	if got := chose(t, in, decide(t, deadReanimationPolicy(true), in)); got != "Cast Deadly Dispute" {
		t.Errorf("chose %q, want Deadly Dispute: no graveyard holds a creature for Zombify or Dread Return", got)
	}
}

// A creature card in any graveyard, an opponent's included, gives the
// reanimation a target, so it still wants the rock; a noncreature card
// there does not.
func TestARockStaysWantedWhileAGraveyardHoldsACreature(t *testing.T) {
	creature := protocol.CardView{InstanceID: cardID(30), Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true, Power: 2, Toughness: 2}
	in := deadReanimationDispute(t, creature)
	off, on := valueOfMove(t, deadReanimationPolicy(false), in, 1), valueOfMove(t, deadReanimationPolicy(true), in, 1)
	if !nearly(on, off) {
		t.Errorf("SpareRockWantsOnColor moved Deadly Dispute from %.2f to %.2f with a creature card in a graveyard", off, on)
	}
	if got := chose(t, in, decide(t, deadReanimationPolicy(true), in)); got != "Pass priority" {
		t.Errorf("chose %q, want the rock kept for a reanimation with a target", got)
	}
	sorcery := protocol.CardView{InstanceID: cardID(31), Name: "Ponder", TypeLine: "Sorcery", ManaCost: "{U}",
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true}
	in = deadReanimationDispute(t, sorcery)
	if got := chose(t, in, decide(t, deadReanimationPolicy(true), in)); got != "Cast Deadly Dispute" {
		t.Errorf("a Ponder in the graveyard: chose %q, want Deadly Dispute", got)
	}
}
