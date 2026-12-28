package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_pick_mass_test.go — #9138: with a mass return in hand, every
// creature card Entomb puts into the graveyard is one more creature back.

var massAsBackup = func(c *heuristic.Config) { c.GraveyardPickMassReturn = false }

// massYard is the graveyard of seed 25520003's turn 13: a big body and
// three smaller creatures already binned.
func massYard() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(20), 0, "Wurmcoil Engine", 6, 6, withCost("{6}"), withAbilities("deathtouch", "lifelink")),
		creature(cardID(21), 0, "Butcher of Malakir", 5, 4, withCost("{5}{B}{B}"), withAbilities("flying")),
		creature(cardID(22), 0, "Midnight Reaper", 3, 2, withCost("{2}{B}")),
	}
}

func massOptions() []protocol.CardView {
	dreadReturn := sorcery(cardID(1), 0, "Dread Return", "{2}{B}{B}", reanimateBack)
	dreadReturn.CastsFromGraveyard = true
	dreadReturn.AlternativeCosts = []protocol.AlternativeCostView{{Key: "flashback", Label: "Flashback—Sacrifice three creatures"}}
	sheoldred := creature(cardID(2), 0, "Sheoldred, the Apocalypse", 4, 5, withCost("{2}{B}{B}"), withAbilities("deathtouch"))
	return []protocol.CardView{dreadReturn, sheoldred}
}

// Seed 25520003, turn 13: Living Death in hand, Entomb took Dread Return
// (5.96) over Sheoldred (1.97), a creature Living Death would bring back
// beside the four already there.
func TestEntombFeedsTheMassReturnInHand(t *testing.T) {
	hand := []protocol.CardView{livingDeath(cardID(30))}
	in := searchToYard(t, "Entomb — put a card into your graveyard", massYard(), hand, nil, massOptions()...)
	checkPick(t, in, heuristic.New(), "take Sheoldred, the Apocalypse")
	checkPick(t, in, withConfig(massAsBackup), "take Dread Return")
}

// What must not change: a targeted reanimation in hand returns one
// creature, so the smaller body is still a backup and the second return
// is the pick.
func TestEntombKeepsBackupsForATargetedReturn(t *testing.T) {
	hand := []protocol.CardView{sorcery(cardID(30), 0, "Reanimate", "{B}", reanimateBack)}
	in := searchToYard(t, "Entomb — put a card into your graveyard", massYard(), hand, nil, massOptions()...)
	want := chose(t, in, decide(t, withConfig(massAsBackup), in))
	checkPick(t, in, heuristic.New(), want)
}
