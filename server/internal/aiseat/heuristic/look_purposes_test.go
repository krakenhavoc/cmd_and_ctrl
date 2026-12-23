package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_purposes_test.go covers Config.ReadLookPurposes (#7411): the cards a
// library look offers are priced by what they declare they do.

var lookPurposeFlat = func(c *heuristic.Config) { c.ReadLookPurposes = false }

func TestLookPurposesSwitch(t *testing.T) {
	if heuristic.BaselineConfig().ReadLookPurposes || !heuristic.DefaultConfig().ReadLookPurposes {
		t.Error("want ReadLookPurposes on in DefaultConfig and off in BaselineConfig")
	}
}

// judged-b99ff3f4-1464-s2 (seed 7390510): Evercoat Ursine with the bot far
// ahead on board hides a creature, not the Oversimplify that would exile
// the bot's own board.
func TestHideawayDoesNotHideAWipeOfItsOwnBoard(t *testing.T) {
	wipe := sorcery(cardID(1), 0, "Oversimplify", "{3}{G}{U}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "exile"}})
	crawler := creature(cardID(2), 0, "Scrawling Crawler", 3, 2, withCost("{3}"))
	ch := libraryChoice(hideawayID, "Evercoat Ursine — exile one of them face down", 1, 1, wipe, crawler)
	bf := swamps(6, 40)
	for i := range 6 {
		bf = append(bf, creature(cardID(60+i), 0, "Bear", 3, 3))
	}
	theirs := creature(cardID(70), 1, "Tarmogoyf", 4, 5)
	seats := []protocol.PlayerView{newSeat(0, withLibrary(wipe, crawler)), newSeat(1), newSeat(2)}
	in := tutorPick(t, seats, append(bf, theirs), "precombat_main", ch)
	checkPick(t, in, heuristic.New(), "take Scrawling Crawler")
	checkPick(t, in, withConfig(lookPurposeFlat), "take Oversimplify")

	// Facing the wide board instead, the wipe is the card to hide.
	var opp []protocol.CardView
	for i := range 6 {
		opp = append(opp, creature(cardID(60+i), 1, "Ogre", 5, 5))
	}
	in = tutorPick(t, seats, append(swamps(6, 40), opp...), "precombat_main", ch)
	checkPick(t, in, heuristic.New(), "take Oversimplify")
}

// The switch covers a look alone: a library search's options carried their
// purpose before it, and keep it with the switch off.
func TestASearchKeepsItsPurposesWithTheSwitchOff(t *testing.T) {
	hybrid := removalSpell(cardID(1), "Rapid Hybridization", "{U}", "creature",
		&protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3})
	swords := removalSpell(cardID(2), "Swords to Plowshares", "{W}", "creature",
		&protocol.TargetReturnView{LifeEqualToPower: true})
	konrad := creature(cardID(30), 1, "Syr Konrad, the Grim", 5, 4, withCost("{3}{B}{B}"))
	bf := append(islands(4), konrad)
	for i := range 4 {
		bf = append(bf, manaLand(cardID(50+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	seats := []protocol.PlayerView{newSeat(0, withLibrary(hybrid, swords)), newSeat(1), newSeat(2)}
	for kind, off := range map[string]string{
		"choose_cards":   "take Rapid Hybridization",
		"search_library": "take Swords to Plowshares",
	} {
		ch := libraryChoice("pick", "put one of them into your hand", 1, 1, hybrid, swords)
		ch.Kind = kind
		in := tutorPick(t, seats, bf, "precombat_main", ch)
		checkPick(t, in, heuristic.New(), "take Swords to Plowshares")
		checkPick(t, in, withConfig(lookPurposeFlat), off)
	}
}
