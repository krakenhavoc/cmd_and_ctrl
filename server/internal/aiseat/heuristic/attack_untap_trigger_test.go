package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_untap_trigger_test.go pins #8300's Karlach row: under a free
// attack trigger that untaps every attacker (Purpose.ExtraCombatAttackers
// "attacking"), an attack in the turn's first combat keeps no blocker
// home, because each attacker is untapped before blocks.

// karlachBoard is crackBoard at 2 life, where the fliers stay home, with
// a summoning-sick Karlach, Fury of Avernus whose attack row declares
// shape, in the combat numbered ordinal.
func karlachBoard(t *testing.T, shape string, ordinal int) (protocol.CardView, protocol.GameView) {
	t.Helper()
	v, _ := crackBoard(t, 2)
	k := creature(cardID(3), 0, "Karlach, Fury of Avernus", 5, 4)
	k.SummoningSick = true
	k.AbilityRows = []protocol.AbilityRowView{{
		Kind:    "triggered",
		Label:   "Karlach, Fury of Avernus — untap attackers, first strike, additional combat",
		Purpose: &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: shape},
	}}
	v.Battlefield.Cards = append(v.Battlefield.Cards, k)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	v.Turn.Phase = "combat"
	v.Turn.PhaseOrdinal = ordinal
	return k, v
}

func TestKarlachsFirstCombatKeepsNoBlockerHome(t *testing.T) {
	_, v := karlachBoard(t, "attacking", 1)
	_, moves := crackBoard(t, 2)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Attack") {
		t.Fatalf("decided %q (%s); under Karlach the first combat's attackers untap, so the flier attacks", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.PriceExtraCombatRows = false })
	if got := chose(t, in, off); !strings.Contains(got, "Pass") {
		t.Fatalf("switch off: decided %q (%s); want the old hold", got, off.Reason)
	}
}

// In the added combat the intervening if is false: nothing untaps, so the
// fliers stay home again.
func TestKarlachsAddedCombatKeepsItsBlockers(t *testing.T) {
	_, v := karlachBoard(t, "attacking", 2)
	_, moves := crackBoard(t, 2)
	in := input(0, v, moves...)
	if got := chose(t, in, decideWith(t, in, nil)); !strings.Contains(got, "Pass") {
		t.Fatalf("second combat: decided %q; nothing untaps there, so the fliers stay home", got)
	}
}

// A trigger the bot pays for (Hellkite Charger's "attacked") is not a free
// untap, so it keeps its blockers home.
func TestPaidUntapTriggerKeepsItsBlockers(t *testing.T) {
	_, v := karlachBoard(t, "attacked", 1)
	_, moves := crackBoard(t, 2)
	in := input(0, v, moves...)
	if got := chose(t, in, decideWith(t, in, nil)); !strings.Contains(got, "Pass") {
		t.Fatalf("a paid untap: decided %q; want the fliers home", got)
	}
}

// An opponent's Karlach untaps that opponent's attackers, not the bot's.
func TestOpponentsKarlachKeepsTheBotsBlockers(t *testing.T) {
	k, v := karlachBoard(t, "attacking", 1)
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == k.InstanceID {
			v.Battlefield.Cards[i].Controller = seatID(1).String()
			v.Battlefield.Cards[i].Owner = seatID(1).String()
		}
	}
	_, moves := crackBoard(t, 2)
	in := input(0, v, moves...)
	if got := chose(t, in, decideWith(t, in, nil)); !strings.Contains(got, "Pass") {
		t.Fatalf("an opponent's Karlach: decided %q; want the fliers home", got)
	}
}
