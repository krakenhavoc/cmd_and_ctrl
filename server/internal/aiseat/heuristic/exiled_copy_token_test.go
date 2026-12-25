package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exiled_copy_token_test.go is #8194's Config.PriceExiledCopyTokens: Mimic
// Vat's hasty copy of the card under it is worth that copy's attack, not
// the flat token price.

const mimicVatRow = "{3}, {T}: Create a token that's a copy of a card exiled with this artifact. It gains haste. Exile it at the beginning of the next end step."

// vatWindow is the bot's precombat main on turn 14 with Mimic Vat, five
// untapped Swamps and `imprint` exiled with the Vat, an opponent at `life`
// with `blockers`, and the moves: pass, a 1-mana 1/1 cast, or the Vat.
func vatWindow(t *testing.T, life int, imprint protocol.CardView, blockers ...protocol.CardView) aiseat.Input {
	t.Helper()
	vat := protocol.CardView{
		InstanceID: cardID(1), Name: "Mimic Vat", TypeLine: "Artifact",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: mimicVatRow, ManaCost: "{3}", TapCost: true,
			Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, Answers: &[]string{"makes_blocker"}},
		}},
	}
	bf := []protocol.CardView{vat}
	for i := range 5 {
		bf = append(bf, manaLand(cardID(20+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	bf = append(bf, blockers...)
	imprint.ExiledWith = vat.InstanceID
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life))},
		withBattlefield(bf...), withExile(imprint),
		withTurn(14, 0, "precombat_main"),
		withUpcoming("begin_combat", "declare_attackers", "declare_blockers", "combat_damage", "end_combat", "postcombat_main", "end"))
	return input(0, v, passMove(0), activate(t, 0, vat.InstanceID, "Mimic Vat: "+mimicVatRow, nil))
}

func vatValue(t *testing.T, cfg heuristic.Config, in aiseat.Input) float64 {
	t.Helper()
	_, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range tr.Candidates {
		if c.Index == 1 {
			return c.Value
		}
	}
	t.Fatal("the Vat row was not priced")
	return 0
}

func noExiledCopyTokens() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceExiledCopyTokens = false
	return c
}

// A 7/7 under the Vat and an opponent at 9 with no creature: the hasty copy
// is the attack, worth far more than the flat token price.
func TestMimicVatCopiesTheBigImprintToAttack(t *testing.T) {
	big := creature(cardID(40), 0, "End-Raze Forerunners", 7, 7)
	in := vatWindow(t, 9, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != in.Moves[1].Label {
		t.Errorf("the heuristic chose %q, want the Vat's hasty 7/7", got)
	}
	on, off := vatValue(t, heuristic.DefaultConfig(), in), vatValue(t, noExiledCopyTokens(), in)
	if on <= off+1 {
		t.Errorf("the Vat's copy of a 7/7 is %.2f with the switch, %.2f without; want it priced by its attack", on, off)
	}
}

// A 1/1 under the Vat into a 6/6 blocker attacks for nothing: no better
// than the flat price.
func TestMimicVatLeavesASmallImprintIntoABlocker(t *testing.T) {
	small := creature(cardID(40), 0, "Coiling Oracle", 1, 1)
	in := vatWindow(t, 20, small, creature(cardID(30), 1, "Craw Wurm", 6, 6))
	if on := vatValue(t, heuristic.DefaultConfig(), in); on > 0.5 {
		t.Errorf("the Vat's copy of a 1/1 into a 6/6 is %.2f, want no more than the flat token price", on)
	}
}

// A copy that stays (Soul Foundry) is the permanent.
func TestSoulFoundryCopyIsThePermanent(t *testing.T) {
	big := creature(cardID(40), 0, "End-Raze Forerunners", 7, 7)
	in := vatWindow(t, 20, big)
	vat := &in.View.Battlefield.Cards[0]
	vat.Name = "Soul Foundry"
	vat.ActivatedAbilities[0].Label = "{X}, {T}: Create a token that's a copy of the exiled card. X is the mana value of that card."
	in.Moves[1].Label = "Soul Foundry: " + vat.ActivatedAbilities[0].Label
	if on, off := vatValue(t, heuristic.DefaultConfig(), in), vatValue(t, noExiledCopyTokens(), in); on <= off+1 {
		t.Errorf("Soul Foundry's copy of a 7/7 is %.2f with the switch, %.2f without; want it priced as the permanent", on, off)
	}
}
