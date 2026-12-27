package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_tappers_test.go pins Config.CrackBackTapRows (#8716): seed
// 22300403, round 9, the window crack_kills_menace_test.go cuts down,
// with the rows that took the bot's blockers on the opponent's turn.
// Drowner of Hope's "Sacrifice an Eldrazi Scion: Tap target creature"
// had no Scion yet. Satya's attack copy of Drowner made two, and Eldrazi
// Displacer's flicker of the other Drowner two more: four taps for the
// bot's blockers, so one is left, Satya's menace gets through for the
// 21st point, and the swing is "dead anyway" again.

func tapRowsBoard(t *testing.T, scions int, copier, flicker bool) protocol.GameView {
	t.Helper()
	v := menaceCrackBoard(menaceHome()...)
	opp := v.Seats[1].ID
	var fodder []string
	for i := range scions {
		s := creature(cardID(920+i), 1, "Eldrazi Scion", 1, 1)
		s.IsToken = true
		s.TypeLine = "Token Creature — Eldrazi Scion"
		v.Battlefield.Cards = append(v.Battlefield.Cards, s)
		fodder = append(fodder, s.InstanceID)
	}
	for i := range 4 {
		l := land(cardID(930+i), 1)
		l.Tapped = true
		v.Battlefield.Cards = append(v.Battlefield.Cards, l)
	}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Controller != opp {
			continue
		}
		switch c.Name {
		case "Drowner of Hope":
			c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Sacrifice an Eldrazi Scion: Tap target creature.",
				SacrificeLabel: "an Eldrazi Scion", SacrificeOptions: &protocol.LegalTargetsView{Cards: fodder, Min: 1, Max: 1}}}
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create two 1/1 colorless Eldrazi Scions", Enters: true,
				Purpose: &protocol.PurposeView{Tokens: 2, CreatureTokens: 2}}}
		case "Satya, Aetherflux Genius":
			if copier {
				c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a tapped and attacking token copy; you get {E}{E}",
					Purpose: &protocol.PurposeView{Fires: "self_attacks", CopiesCreature: &protocol.CopiesCreatureView{Nontoken: true}}}}
			}
		case "Eldrazi Displacer":
			if flicker {
				c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
					Label:    "{2}{C}: Exile another target creature, then return it to the battlefield tapped under its owner's control.",
					ManaCost: "{2}{C}", Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}}}}
			}
		}
	}
	v.Battlefield.Count = len(v.Battlefield.Cards)
	return v
}

func TestCrackBackCountsTheBlockersOpponentsTapFirst(t *testing.T) {
	in := menaceCrackInput(t, tapRowsBoard(t, 0, true, true))
	if d := decideWith(t, in, nil); !strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): four taps leave one blocker and Satya's 21st point gets through: dead anyway", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CrackBackTapRows = false })
	if strings.Contains(off.Reason, "only out") {
		t.Fatalf("knob off: decided %q (%s); every blocker at home counts, so the crack-back can't kill", chose(t, in, off), off.Reason)
	}
	if heuristic.BaselineConfig().CrackBackTapRows {
		t.Fatal("BaselineConfig must leave CrackBackTapRows off")
	}
}

// With no Scion to sacrifice and none made, the row taps nothing.
func TestCrackBackTapRowNeedsFodder(t *testing.T) {
	in := menaceCrackInput(t, tapRowsBoard(t, 0, false, false))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): no Scion, no tap: two blockers still pair Satya", chose(t, in, d), d.Reason)
	}
}

// Two Scions on the battlefield tap two of five: three are left, two
// pair Satya, and the rest can't kill a bot on 15.
func TestCrackBackTwoTapsLeaveEnough(t *testing.T) {
	in := menaceCrackInput(t, tapRowsBoard(t, 2, false, false))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): two taps leave three blockers: not dead anyway", chose(t, in, d), d.Reason)
	}
	// Four on the battlefield tap four: dead anyway.
	in = menaceCrackInput(t, tapRowsBoard(t, 4, false, false))
	if d := decideWith(t, in, nil); !strings.Contains(d.Reason, "only out") {
		t.Fatalf("decided %q (%s): four Scions tap four of five: dead anyway", chose(t, in, d), d.Reason)
	}
}
