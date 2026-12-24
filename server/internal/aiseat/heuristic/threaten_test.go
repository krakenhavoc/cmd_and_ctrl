package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// threaten_test.go is Config.PriceThreatens (#7025, #7118, threaten.go),
// from the judged Coercive Recruiter windows.

func threatenAsRemoval() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceThreatens = false })
}

const recruiterRow = "Gain control of target creature until end of turn"

func recruiterCard(declared bool) protocol.CardView {
	r := creature(cardID(60), 0, "Coercive Recruiter", 4, 3)
	r.SummoningSick = true
	row := protocol.AbilityRowView{Kind: "triggered", Label: recruiterRow}
	if declared {
		row.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}
	}
	r.AbilityRows = []protocol.AbilityRowView{row}
	return r
}

// recruiterPick is the name the Recruiter's trigger takes from board.
func recruiterPick(t *testing.T, p *heuristic.Policy, declared bool, life int, board ...protocol.CardView) string {
	t.Helper()
	r := recruiterCard(declared)
	choice := cardID(90)
	key := "recruiter|triggered|0|" + recruiterRow + "|step0"
	ids := []string{r.InstanceID}
	for _, c := range board {
		ids = append(ids, c.InstanceID)
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life)), newSeat(2, withLife(life+2))},
		withBattlefield(append([]protocol.CardView{r}, board...)...), withTurn(4, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choice, Kind: "pick_target", Chooser: seatID(0).String(), Source: r.InstanceID,
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: ids}, SharedTargetKey: key,
		}))
	var moves []legal.Move
	for _, c := range append([]protocol.CardView{r}, board...) {
		moves = append(moves, choiceMove(t, 0, choice, c.Name, map[string]any{
			"targets": []map[string]any{{"kind": "card", "id": c.InstanceID}},
		}))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, p, in))
}

// judged-d7889e01-582-s2: the 4-power flyer attacks this turn; Yawgmoth's
// row would eat the bot's own creatures.
func TestThreatenTakesTheAttackerNotTheEngine(t *testing.T) {
	atraxa := creature(cardID(1), 1, "Atraxa", 4, 4, keywords("flying", "vigilance", "deathtouch", "lifelink"))
	engine := creature(cardID(2), 1, "Yawgmoth", 2, 4)
	engine.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0}, {Index: 1}, {Index: 2}}
	for _, declared := range []bool{true, false} {
		if got := recruiterPick(t, heuristic.New(), declared, 32, engine, atraxa); got != "Atraxa" {
			t.Errorf("declared %v: took %q, want Atraxa", declared, got)
		}
	}
}

// judged-ca6e3e44-1515-s3: the untap and the haste do nothing for a
// creature that can already attack; hasting the sick one is the kill.
func TestThreatenHastesTheSickCreatureForTheKill(t *testing.T) {
	behemoth := creature(cardID(1), 0, "Regal Behemoth", 5, 5)
	regisaur := creature(cardID(2), 0, "Raging Regisaur", 4, 4)
	regisaur.SummoningSick = true
	for _, tc := range []struct {
		p    *heuristic.Policy
		want bool
	}{{heuristic.New(), true}, {threatenAsRemoval(), false}} {
		got := recruiterPick(t, tc.p, true, 9, behemoth, regisaur)
		if hasted := got == "Raging Regisaur" || got == "Coercive Recruiter"; hasted != tc.want {
			t.Errorf("took %q, want a summoning-sick creature hasted: %v", got, tc.want)
		}
	}
}

// 54106 A, turn 29: Thassa is no creature under the bot's devotion.
func TestThreatenSkipsAGodBelowDevotion(t *testing.T) {
	thassa := creature(cardID(70), 1, "Thassa, God of the Sea", 5, 5, keywords("indestructible"))
	thassa.ManaCost = "{2}{U}"
	thassa.TypeLine = "Legendary Enchantment Creature — God"
	thassa.Tapped = true
	thassa.Purpose = &protocol.PurposeView{CreatureAtDevotion: &protocol.DevotionGateView{Colors: "U", Threshold: 5}}
	hakbal := creature(cardID(71), 1, "Hakbal", 3, 3)
	if got := recruiterPick(t, heuristic.New(), true, 40, thassa, hakbal); got == thassa.Name {
		t.Errorf("took %q, want a creature that can attack", got)
	}
	if got := recruiterPick(t, threatenAsRemoval(), true, 40, thassa, hakbal); got != "Thassa, God of the Sea" {
		t.Errorf("with PriceThreatens off took %q; the test no longer shows the difference", got)
	}
}

// Act of Treason with nothing to attack after combat is kept.
func TestActOfTreasonWaitsForAnAttack(t *testing.T) {
	act := spell(cardID(20), 0, "Act of Treason", "{2}{R}")
	act.TypeLine = "Sorcery"
	act.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}
	giant := creature(cardID(1), 1, "Giant", 6, 6)
	for step, want := range map[string]string{"precombat_main": "Cast Act of Treason", "postcombat_main": "Pass priority"} {
		v := newView([]protocol.PlayerView{newSeat(0, withHand(act)), newSeat(1, withLife(6))},
			withBattlefield(append([]protocol.CardView{giant}, manaLands(3, 0, 100)...)...), withTurn(6, 0, step))
		in := input(0, v, passMove(0), castMove(t, 0, act.InstanceID, "Cast Act of Treason", cardTarget(giant.InstanceID)))
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != want {
			t.Errorf("%s: chose %q (%q), want %q", step, got, d.Reason, want)
		}
	}
}

// freeOutlet is a seat-0 creature with a free sacrifice row, Viscera
// Seer's shape.
func freeOutlet(id string) protocol.CardView {
	c := creature(id, 0, "Viscera Seer", 1, 1, rows("activated"))
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Sacrifice a creature: Scry 1.", SacrificeLabel: "a creature",
		Purpose: &protocol.PurposeView{Answers: &[]string{"sac_outlet"}},
	}}
	return c
}

// #7712: after combat Act of Treason swings nothing, so it is worth
// casting only as removal: with a free sacrifice outlet on the bot's
// battlefield the stolen Giant need not go back. An outlet still in hand
// is no outlet. With ThreatenBoardOutlets off the hand was read instead.
func TestThreatenIsRemovalBesideAFreeOutletOnTheBattlefield(t *testing.T) {
	act := spell(cardID(20), 0, "Act of Treason", "{2}{R}")
	act.TypeLine = "Sorcery"
	act.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}
	giant := creature(cardID(1), 1, "Giant", 6, 6)
	handOutlet := freeOutlet(cardID(31))
	handOutlet.Controller, handOutlet.Owner = seatID(0).String(), seatID(0).String()
	handOff := withConfig(func(c *heuristic.Config) { c.ThreatenBoardOutlets = false })
	for _, tc := range []struct {
		name    string
		p       *heuristic.Policy
		onBoard bool
		want    string
	}{
		{"outlet on the battlefield", heuristic.New(), true, "Cast Act of Treason"},
		{"outlet in hand", heuristic.New(), false, "Pass priority"},
		{"switch off, outlet on the battlefield", handOff, true, "Pass priority"},
		{"switch off, outlet in hand", handOff, false, "Cast Act of Treason"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			board := append([]protocol.CardView{giant}, manaLands(3, 0, 100)...)
			hand := []protocol.CardView{act}
			if tc.onBoard {
				board = append(board, freeOutlet(cardID(30)))
			} else {
				hand = append(hand, handOutlet)
			}
			v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withLife(30))},
				withBattlefield(board...), withTurn(6, 0, "postcombat_main"))
			in := input(0, v, passMove(0), castMove(t, 0, act.InstanceID, "Cast Act of Treason", cardTarget(giant.InstanceID)))
			d := decide(t, tc.p, in)
			if got := chose(t, in, d); got != tc.want {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, tc.want)
			}
		})
	}
}
