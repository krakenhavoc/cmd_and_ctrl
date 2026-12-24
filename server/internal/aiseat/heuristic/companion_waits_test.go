package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// companion_waits_test.go covers #6768's Config.CompanionWaits
// (companion_waits.go).

const takeJegantha = "Pay {3}: put Jegantha, the Wellspring into your hand (companion)"

// companionTable is the bot's own main phase on turn 3 with its land drop
// made, `lands` Mountains, Jegantha waiting outside the game, the hand and
// the casts on offer, and an opposing 6/6 flier.
func companionTable(t *testing.T, lands int, hand []protocol.CardView, casts ...legal.Move) aiseat.Input {
	t.Helper()
	jegantha := creature(cardID(50), 0, "Jegantha, the Wellspring", 5, 5)
	jegantha.ManaCost = "{4}{R/G}"
	jegantha.IsCompanion = true
	charged := "{3}"
	jegantha.SpecialActions = []protocol.SpecialActionView{{Kind: "companion", Label: "Put into your hand (companion)", Cost: "{3}", ChargedCost: &charged, Available: true}}
	me := newSeat(0, withHand(hand...))
	me.Companion = &jegantha
	me.LandDropsPerTurn, me.LandsPlayedThisTurn = 1, 1
	demon := creature(cardID(1), 1, "Demon of Fate's Design", 6, 6, keywords("flying"))
	v := newView([]protocol.PlayerView{me, newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{demon}, manaLands(lands, 0, 100)...)...),
		withTurn(3, 0, "postcombat_main"))
	moves := append([]legal.Move{passMove(0)}, casts...)
	moves = append(moves, legal.Move{
		Type: legal.TypeSpecialAction, Player: seatID(0), Kind: legal.KindSpecialAction,
		Label: takeJegantha, Source: uuid.MustParse(jegantha.InstanceID),
		Params: mustJSON(t, map[string]any{"card_id": jegantha.InstanceID, "kind": "companion"}),
	})
	return input(0, v, moves...)
}

// expensive is n cards the bot can't cast yet.
func expensive(n int) []protocol.CardView {
	var out []protocol.CardView
	for i := range n {
		c := creature(cardID(60+i), 0, "Rapacious Dragon", 3, 3, keywords("flying"))
		c.ManaCost = "{4}{R}"
		out = append(out, c)
	}
	return out
}

func eagerCompanion() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CompanionWaits = false })
}

// B 11009, round 3 (judged-42eb26f1-395-s0's cause): seven cards in hand
// and the land drop made, so an eighth is discarded at cleanup.
func TestCompanionWaitsForRoomInHand(t *testing.T) {
	in := companionTable(t, 3, expensive(7))
	if got := chose(t, in, decide(t, eagerCompanion(), in)); got != takeJegantha {
		t.Fatalf("with CompanionWaits off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the companion to wait for room in hand", got, d.Reason)
	}
}

// judged-15cb6502-1068-s3: the {3} counts against a held answer's mana.
func TestCompanionKeepsHeldRemovalMana(t *testing.T) {
	grasp := spell(cardID(20), 0, "Infernal Grasp", "{1}{R}")
	grasp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	cast := castMove(t, 0, grasp.InstanceID, "Grasp the Demon", cardTarget(cardID(1)))
	in := companionTable(t, 3, []protocol.CardView{grasp}, cast)
	if got := chose(t, in, decide(t, eagerCompanion(), in)); got != takeJegantha {
		t.Fatalf("with CompanionWaits off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got == takeJegantha {
		t.Errorf("chose %q (%q), want to keep the held removal's mana", got, d.Reason)
	}
	// With mana for both it takes the companion.
	in = companionTable(t, 5, []protocol.CardView{grasp}, cast)
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != takeJegantha {
		t.Errorf("five lands: chose %q (%q), want the companion beside the held removal", got, d.Reason)
	}
}

// judged-89d511f4-598-s1: a rock the three lands can't also pay for goes
// first; with five lands both fit and nothing changes.
func TestCompanionYieldsToACastItCantBePaidBeside(t *testing.T) {
	signet := spell(cardID(21), 0, "Arcane Signet", "{2}")
	signet.TypeLine = "Artifact"
	signet.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{R}"}}
	cast := castMove(t, 0, signet.InstanceID, "Cast Arcane Signet")
	in := companionTable(t, 3, append(expensive(2), signet), cast)
	if got := chose(t, in, decide(t, eagerCompanion(), in)); got != takeJegantha {
		t.Fatalf("with CompanionWaits off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Arcane Signet" {
		t.Errorf("chose %q (%q), want the Signet first", got, d.Reason)
	}
}

// The guards: spare mana and room in hand still take the companion, from a
// hand of six, from a full hand whose land drop is still to come, and from
// a full hand that has a surplus land to give up.
func TestCompanionIsStillTakenWithSpareMana(t *testing.T) {
	forest := land(cardID(70), 0)
	dropLeft := companionTable(t, 3, append(expensive(6), forest))
	dropLeft.View.Seats[0].LandsPlayedThisTurn = 0
	for name, in := range map[string]aiseat.Input{
		"six in hand":            companionTable(t, 3, expensive(6)),
		"a land still to play":   dropLeft,
		"a surplus land to lose": companionTable(t, 7, append(expensive(6), forest)),
	} {
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != takeJegantha {
			t.Errorf("%s: chose %q (%q), want the companion", name, got, d.Reason)
		}
	}
}

func TestCompanionWaitsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().CompanionWaits {
		t.Error("DefaultConfig: CompanionWaits off")
	}
	if heuristic.BaselineConfig().CompanionWaits {
		t.Error("BaselineConfig: CompanionWaits on")
	}
}
