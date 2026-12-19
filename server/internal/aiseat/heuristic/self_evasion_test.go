package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_evasion_test.go is #6809's Config.PriceSelfEvasion: Ghostly
// Pilferer's "Discard a card: This creature can't be blocked this turn."
// priced by the attack it opens.

const pilfererRow = "Discard a card: This creature can't be blocked this turn."

func pilferer(id string, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, "Ghostly Pilferer", 2, 1, opts...)
	c.TypeLine = "Creature — Spirit Rogue"
	answers := []string{"combat_grant"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: pilfererRow,
		Purpose: &protocol.PurposeView{Answers: &answers, Pump: &protocol.PumpView{CantBeBlocked: true}},
	}}
	return c
}

// pilfererWindow is the bot's precombat main with Pilferer able to
// attack an opponent at `life` behind a 3/3, a hand of `hand`, and the
// moves: pass, or Pilferer's row discarding the first card in hand.
func pilfererWindow(t *testing.T, life int, blocker bool, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	pil := pilferer(cardID(1))
	bf := []protocol.CardView{pil}
	for i := range 7 {
		bf = append(bf, land(cardID(20+i), 0))
	}
	if blocker {
		bf = append(bf, creature(cardID(30), 1, "Wall Bear", 3, 3))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(life))},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"))
	act := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Ghostly Pilferer: " + pilfererRow, Source: uuid.MustParse(pil.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": pil.InstanceID, "ability_index": 0, "discard_ids": []string{hand[0].InstanceID}}),
	}
	return input(0, v, passMove(0), act)
}

func noSelfEvasion() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceSelfEvasion = false
	return heuristic.NewWithConfig(c)
}

// An opponent at 2 behind a 3/3: a spare land for an unblockable,
// lethal Pilferer.
func TestGhostlyPilfererDiscardsForTheKill(t *testing.T) {
	in := pilfererWindow(t, 2, true, land(cardID(40), 0))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != in.Moves[1].Label {
		t.Errorf("the heuristic chose %q, want Pilferer made unblockable for the kill", got)
	}
	if got := chose(t, in, decide(t, noSelfEvasion(), in)); got == in.Moves[1].Label {
		t.Errorf("with PriceSelfEvasion off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With no blocker in the way, the evasion adds nothing.
func TestGhostlyPilfererKeepsItsCardWithNothingToSlip(t *testing.T) {
	in := pilfererWindow(t, 2, false, land(cardID(40), 0))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == in.Moves[1].Label {
		t.Errorf("the heuristic chose %q with no blocker, want the card kept", got)
	}
}

// An opponent at 40: two damage is not worth a spell from hand.
func TestGhostlyPilfererKeepsASpellForTwoDamage(t *testing.T) {
	in := pilfererWindow(t, 40, true, creature(cardID(40), 0, "Big Thing", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{4}{G}" }))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == in.Moves[1].Label {
		t.Errorf("the heuristic chose %q at 40 life, want the spell kept", got)
	}
}
