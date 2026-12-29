package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8513, judged95's seed 9510300 (round 12, esper-control, seq 2243):
// Elspeth, Sun's Champion {4}{W}{W} cast from Underground Sea, Island,
// Plains, Scrubland, Sol Ring and Reflecting Pool, with An Offer You
// Can't Refuse {U} before Swords to Plowshares {W} in hand and Avenger
// of Zendikar on an opponent's board. Only one of the two can be kept
// beside Elspeth. Hand order kept the Island for the Offer, and Elspeth
// spent all three white sources; the Plains is the one to keep, for the
// Swords that holdUp held the mana for.
func TestAHeldSwordsKeepsThePlainsOverAnOfferOfTheSameCost(t *testing.T) {
	sea := dualLand(cardID(1), 0, "Underground Sea", "U", "B")
	island := manaLand(cardID(2), 0, "Island", "Basic Land — Island", "{U}")
	plains := manaLand(cardID(3), 0, "Plains", "Basic Land — Plains", "{W}")
	scrub := dualLand(cardID(4), 0, "Scrubland", "W", "B")
	sol := rock(cardID(5), 0, "Sol Ring", "{1}", protocol.ManaAbilityView{Index: 0, TapCost: true, Produced: "{C}{C}"})
	pool := dualLand(cardID(6), 0, "Reflecting Pool", "W", "U", "B")
	avenger := creature(cardID(20), 1, "Avenger of Zendikar", 5, 5)
	avenger.ManaCost = "{5}{G}{G}"

	offer := spell(cardID(10), 0, "An Offer You Can't Refuse", "{U}")
	offer.TargetMode = "stack_spell"
	swords := removalSpell(cardID(11), "Swords to Plowshares", "{W}", "creature", nil)
	swords.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{avenger.InstanceID}}
	unmaking := removalSpell(cardID(12), "Anguished Unmaking", "{1}{W}{B}", "permanent", nil)
	elspeth := spell(cardID(13), 0, "Elspeth, Sun's Champion", "{4}{W}{W}")
	elspeth.TypeLine = "Legendary Planeswalker — Elspeth"

	v := newView([]protocol.PlayerView{newSeat(0, withHand(offer, swords, unmaking, elspeth)), newSeat(1, withHand(spell(cardID(30), 1, "Hidden", "{1}")))},
		withBattlefield(sea, island, plains, scrub, sol, pool, avenger), withTurn(12, 0, "precombat_main"))

	// #9978 (keep_mana_held_spare.go): the reserve for Swords is Reflecting
	// Pool, which pays Swords or the Offer, so Elspeth taps the Plains.
	if price := keepPrice(t, heuristic.New(), v, elspeth); price(pool.InstanceID) <= 0 || price(pool.InstanceID) <= price(island.InstanceID) {
		t.Errorf("Reflecting Pool priced %.2f, Island %.2f: want the Pool kept for Swords or the Offer",
			price(pool.InstanceID), price(island.InstanceID))
	}
	byWorth := heuristic.DefaultConfig()
	byWorth.ReserveKeepsHeldCard = false
	price := keepPrice(t, heuristic.NewWithConfig(byWorth), v, elspeth)
	if price(plains.InstanceID) <= 0 || price(plains.InstanceID) <= price(island.InstanceID) {
		t.Errorf("Plains priced %.2f, Island %.2f: Elspeth would spend the last white source of the held Swords",
			price(plains.InstanceID), price(island.InstanceID))
	}

	off := byWorth
	off.KeepHeldByWorth = false
	was := keepPrice(t, heuristic.NewWithConfig(off), v, elspeth)
	if was(island.InstanceID) <= was(plains.InstanceID) {
		t.Errorf("KeepHeldByWorth off: Island %.2f, Plains %.2f; want hand order (the Offer's Island kept), the bug this test guards",
			was(island.InstanceID), was(plains.InstanceID))
	}
}
