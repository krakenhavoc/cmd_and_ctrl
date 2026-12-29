package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// grant_reach_test.go is Config.GrantsNeedAnAttack, from the endgame1
// games: an attack grant bought for a creature that cannot attack. The
// windows are the beginning of combat, where an evasion grant is made
// (Config.EvasionGrantsWaitForCombat, #9784).

func grantsAnywhere() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.GrantsNeedAnAttack = false })
}

// Seeds 210706 round 8 and 211000 round 9: Merfolk Sovereign's "{T}:
// Target Merfolk creature can't be blocked this turn" aimed at itself taps
// the only creature it helps.
func TestTheBotDoesNotTapASovereignToMakeItselfUnblockable(t *testing.T) {
	sov := creature(cardID(1), 0, "Merfolk Sovereign", 3, 3)
	sov.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{T}: Target Merfolk creature can't be blocked this turn.", TapCost: true,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{CantBeBlocked: true}}}},
	}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(9))},
		withBattlefield(sov, creature(cardID(2), 1, "Their Wall", 4, 4)), withTurn(8, 0, "begin_combat"))
	moves := []legal.Move{passMove(0), activateMove(t, 0, sov.InstanceID, "Merfolk Sovereign: unblockable targeting Merfolk Sovereign", &legal.MoveCost{}, cardTarget(sov.InstanceID))}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("picked %d (%s), want the pass: the {T} taps the Sovereign it makes unblockable", i, why)
	}
	if i, _ := decideOn(t, grantsAnywhere(), v, moves...); i != 1 {
		t.Errorf("with GrantsNeedAnAttack off the bot passed; the test no longer shows the difference")
	}
}

// Seed 210606 round 21: Rogue's Passage on a creature Orzhov Advokist's
// rider bars from the only opponent left.
func TestTheBotDoesNotMakeABarredCreatureUnblockable(t *testing.T) {
	src, mine := cardID(1), cardID(3)
	bear := creature(mine, 0, "Hangarback Walker", 3, 3)
	bear.AttackTargetRestrictions = []protocol.AttackTargetRestrictionView{{Player: seatID(1).String(), Planeswalkers: true, Source: "Orzhov Advokist"}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append(twoPlains(), rogueGranter(src), bear, creature(cardID(2), 1, "Their Wall", 4, 4))...),
		withTurn(21, 0, "begin_combat"))
	moves := []legal.Move{passMove(0), grantMove(t, src, mine)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("picked %d (%s), want the pass: the creature can't attack the one opponent", i, why)
	}
	if i, _ := decideOn(t, grantsAnywhere(), v, moves...); i != 1 {
		t.Errorf("with GrantsNeedAnAttack off the bot passed; the test no longer shows the difference")
	}
}

// taxer is seat 1's Ghostly Prison.
func taxer(id string) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Ghostly Prison", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Enchantment", ManaCost: "{2}{W}", KnownByYou: true}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static",
		Label: "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you."}}
	return c
}

// Seed 211001 rounds 15–20: a grant that spends the mana the attack tax
// needs. Two lands pay the grant's {1}{W} and nothing is left for Ghostly
// Prison's {2}; with four lands the attack is still on.
func TestTheBotDoesNotBuyAGrantItsAttackTaxThenBlocks(t *testing.T) {
	src, mine := cardID(1), cardID(3)
	board := func(lands []protocol.CardView) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(append(lands, rogueGranter(src), creature(mine, 0, "Bear", 3, 3),
				creature(cardID(2), 1, "Their Wall", 4, 4), taxer(cardID(4)))...),
			withTurn(15, 0, "begin_combat"))
	}
	moves := []legal.Move{passMove(0), grantMove(t, src, mine)}
	poor := board(twoPlains())
	if i, why := decideOn(t, heuristic.New(), poor, moves...); i != 0 {
		t.Errorf("picked %d (%s), want the pass: after the grant nothing pays Ghostly Prison's {2}", i, why)
	}
	if i, _ := decideOn(t, grantsAnywhere(), poor, moves...); i != 1 {
		t.Errorf("with GrantsNeedAnAttack off the bot passed; the test no longer shows the difference")
	}
	rich := board(append(twoPlains(), land(cardID(93), 0), land(cardID(94), 0)))
	if i, why := decideOn(t, heuristic.New(), rich, moves...); i != 1 {
		t.Errorf("picked %d (%s), want the grant: two lands are left for the tax", i, why)
	}
}
