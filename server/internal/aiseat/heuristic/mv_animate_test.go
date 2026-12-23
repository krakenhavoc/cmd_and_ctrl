package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mv_animate_test.go is judged32's Config.PriceManaValueAnimate: Karn,
// the Great Creator's +1 kills an opponent's artifact of mana value 0 as
// a 0/0, and hands any other opponent's artifact a body.

const karnPlusOne = "+1: Until your next turn, up to one target noncreature artifact becomes an artifact creature with power and toughness each equal to its mana value."

func noMVAnimate() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceManaValueAnimate = false
	return heuristic.NewWithConfig(c)
}

func karn(id string) protocol.CardView {
	one := 1
	return protocol.CardView{
		InstanceID: id, Name: "Karn, the Great Creator", TypeLine: "Legendary Planeswalker — Karn",
		ManaCost: "{4}", Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Counters: map[string]int{"loyalty": 6},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: karnPlusOne, SorcerySpeed: true, LoyaltyCost: &one},
		},
	}
}

func opposingArtifact(id, name, cost string) protocol.CardView {
	c := artifactCard(id, name, cost)
	c.Owner, c.Controller = seatID(1).String(), seatID(1).String()
	return c
}

func karnMove(t *testing.T, src string, target *protocol.CardView) legal.Move {
	params := map[string]any{"source_card_id": src, "ability_index": 0, "ref": "own:0"}
	label := "Karn, the Great Creator: " + karnPlusOne
	if target != nil {
		params["targets"] = []map[string]string{{"kind": "card", "id": target.InstanceID}}
		label += " targeting " + target.Name
	}
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src), Params: mustJSON(t, params),
	}
}

func karnInput(t *testing.T, opp ...protocol.CardView) aiseat.Input {
	k := karn(cardID(1))
	board := append([]protocol.CardView{k}, opp...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(board...), withTurn(35, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0), karnMove(t, k.InstanceID, nil)}
	for i := range opp {
		moves = append(moves, karnMove(t, k.InstanceID, &opp[i]))
	}
	return input(0, v, moves...)
}

// judged-00355b0a-1595-s0: Karn's +1 went at an opponent's Sol Ring over
// the Everflowing Chalice it kills as a 0/0.
func TestKarnPlusOneKillsAManaValueZeroArtifact(t *testing.T) {
	in := karnInput(t, opposingArtifact(cardID(2), "Sol Ring", "{1}"),
		opposingArtifact(cardID(3), "Everflowing Chalice", "{0}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Everflowing Chalice" {
		t.Errorf("the heuristic chose %q, want the +1 at Everflowing Chalice, which dies as a 0/0", got)
	}
	if got := chose(t, in, decide(t, noMVAnimate(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Sol Ring" {
		t.Errorf("with the switch off the heuristic chose %q, want the old pick, Sol Ring", got)
	}
}

// judged-c081e0eb-886-s0: with no artifact of mana value 0 to kill, the
// +1 goes at nothing rather than handing an opponent a 2/2 Arcane Signet.
func TestKarnPlusOneTakesNoTargetOverAnOpponentsRock(t *testing.T) {
	in := karnInput(t, opposingArtifact(cardID(2), "Arcane Signet", "{2}"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne {
		t.Errorf("the heuristic chose %q, want the +1 with no target", got)
	}
}
