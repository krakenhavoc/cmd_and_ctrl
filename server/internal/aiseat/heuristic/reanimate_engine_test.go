package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const whipRowLabel = "{2}{B}{B}, {T}: Return target creature card from your graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end step. If it would leave the battlefield, exile it instead. Activate only as a sorcery."

// whipCard is Whip of Erebos with its rows as the wire shows them (#7901).
func whipCard(id string, controller int) protocol.CardView {
	whip := protocol.CardView{
		InstanceID: id, Name: "Whip of Erebos",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		TypeLine: "Legendary Enchantment Artifact", ManaCost: "{2}{B}{B}", KnownByYou: true,
	}
	reanimate := &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true, ReanimatesForTurn: true}}}
	whip.AbilityRows = []protocol.AbilityRowView{
		{Kind: "static", Label: "Creatures you control have lifelink.", GrantsKeywords: &[]string{"lifelink"}},
		{Kind: "activated", Label: whipRowLabel, Purpose: reanimate},
	}
	whip.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: whipRowLabel, SorcerySpeed: true, TargetMode: "card", Purpose: reanimate}}
	return whip
}

// gearhulk is Noxious Gearhulk, the graveyard card in bot66's seed 6600407.
func gearhulk(id string, owner int) protocol.CardView {
	c := creature(id, owner, "Noxious Gearhulk", 5, 4, keywords("menace"))
	c.ManaCost = "{4}{B}{B}"
	c.TypeLine = "Artifact Creature — Construct"
	return c
}

// whipCastTable is seat 0 in its main phase with Whip of Erebos in hand,
// two creatures out and Noxious Gearhulk in its graveyard (or nothing),
// offered Whip or a vanilla 3/3 for the same mana.
func whipCastTable(t *testing.T, graveyard bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	whip := whipCard(cardID(90), 0)
	bear := creature(cardID(91), 0, "Hill Giant", 3, 3)
	bear.ManaCost = "{3}{B}"
	var yard []protocol.CardView
	if graveyard {
		yard = append(yard, gearhulk(cardID(92), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(whip, bear), withGraveyardCards(yard...)), newSeat(1)},
		withBattlefield(creature(cardID(2), 0, "Elvish Mystic", 1, 1), creature(cardID(3), 0, "Stitcher's Supplier", 1, 1),
			creature(cardID(4), 1, "Their Bear", 2, 2)),
		withTurn(7, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return v, []legal.Move{passMove(0), castMove(t, 0, whip.InstanceID, "Cast Whip of Erebos"), castMove(t, 0, bear.InstanceID, "Cast Hill Giant")}
}

// TestWhipOfErebosIsCast is #7901: Whip was +1.70 on every offer and never
// cast. Its cast now counts half the best creature card in the graveyard
// and the lifelink it gives the bot's creatures.
func TestWhipOfErebosIsCast(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceReanimatingEngines = false
	v, moves := whipCastTable(t, true)
	if got := chose(t, input(0, v, moves...), decide(t, heuristic.NewWithConfig(off), input(0, v, moves...))); got != "Cast Hill Giant" {
		t.Fatalf("with PriceReanimatingEngines off the heuristic chose %q, want Hill Giant: the test shows nothing", got)
	}
	if got := chose(t, input(0, v, moves...), decide(t, heuristic.New(), input(0, v, moves...))); got != "Cast Whip of Erebos" {
		t.Errorf("with Noxious Gearhulk in the graveyard the heuristic chose %q, want Whip of Erebos", got)
	}

	// With nothing to return, only the lifelink is left.
	empty, emptyMoves := whipCastTable(t, false)
	on := heuristic.New()
	withYard, withoutYard := castValue(t, on, v, moves, 1), castValue(t, on, empty, emptyMoves, 1)
	if withYard <= withoutYard {
		t.Errorf("Whip's cast is %.2f with Noxious Gearhulk in the graveyard and %.2f without; want more with it", withYard, withoutYard)
	}
	if base := castValue(t, heuristic.NewWithConfig(off), empty, emptyMoves, 1); withoutYard <= base {
		t.Errorf("Whip's cast with an empty graveyard is %.2f, %.2f with the switch off; want its team lifelink counted", withoutYard, base)
	}
}

// whipActivateTable is seat 0 with Whip of Erebos out and a vanilla 6/6
// in its graveyard, in step, offered the return or a pass.
func whipActivateTable(t *testing.T, step string) (protocol.GameView, []legal.Move) {
	t.Helper()
	whip := whipCard(cardID(90), 0)
	big := creature(cardID(92), 0, "Craw Wurm", 6, 4)
	big.ManaCost = "{4}{G}{G}"
	v := newView([]protocol.PlayerView{newSeat(0, withHandCount(0), withGraveyardCards(big)), newSeat(1)},
		withBattlefield(whip), withTurn(7, 0, step))
	v.Turn.PriorityHolder = 0
	return v, []legal.Move{passMove(0), activateMove(t, 0, whip.InstanceID, "Whip of Erebos: "+whipRowLabel+" targeting Craw Wurm", nil, cardTarget(big.InstanceID))}
}

// TestWhipReturnIsForTheTurn: Whip's return is exiled at the next end
// step, so after combat a vanilla creature brought back does nothing.
// Priced as the permanent it would keep, the bot whipped it anyway.
func TestWhipReturnIsForTheTurn(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.PriceReanimatingEngines = false
	v, moves := whipActivateTable(t, "postcombat_main")
	offVal, onVal := castValue(t, heuristic.NewWithConfig(off), v, moves, 1), castValue(t, heuristic.New(), v, moves, 1)
	if onVal >= offVal {
		t.Errorf("after combat Whip's return of Craw Wurm is %.2f, %.2f with the switch off; want it priced below the permanent it is not", onVal, offVal)
	}
	if got := chose(t, input(0, v, moves...), decide(t, heuristic.New(), input(0, v, moves...))); got != "Pass priority" {
		t.Errorf("after combat the heuristic chose %q, want a pass: Craw Wurm would be exiled at the end step having done nothing", got)
	}
	pre, preMoves := whipActivateTable(t, "precombat_main")
	if got := chose(t, input(0, pre, preMoves...), decide(t, heuristic.New(), input(0, pre, preMoves...))); got == "Pass priority" {
		t.Errorf("before combat, with an open opponent, the heuristic passed; want the hasty Craw Wurm returned to attack")
	}
}
