package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hideaway_pick_test.go covers Config.PriceHideawayPicks (#7147): a
// hideaway hides the card its permanent later plays for free. #3615's
// judged20 saw Evercoat Ursine hide a Mountain over Kalonian Hydra
// (judged-61e186dc-1686-s0) and Woe Strider over Rolling Hamsphere
// (judged-e19d2389-1857-s3).

const hideawayID = "choice-hideaway"

func hideawayPick(t *testing.T, cfg heuristic.Config, reason string, opts ...protocol.CardView) string {
	t.Helper()
	// Three lands and a full hand of spells: the bot is short of mana
	// sources, which is what made the tutor price take the land.
	hand := []protocol.CardView{
		creature(cardID(40), 0, "Hill Giant", 3, 3), creature(cardID(41), 0, "Craw Wurm", 6, 4),
		creature(cardID(42), 0, "Siege Wurm", 5, 5),
	}
	hand[0].ManaCost, hand[1].ManaCost, hand[2].ManaCost = "{3}{R}", "{4}{G}{G}", "{5}{G}{G}"
	v := newView([]protocol.PlayerView{newSeat(0, withLibrary(opts...), withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(3)...),
		withTurn(5, 0, "precombat_main"),
		withChoice(libraryChoice(hideawayID, reason, 1, 1, opts...)))
	var moves []legal.Move
	for _, c := range opts {
		moves = append(moves, choiceMove(t, 0, hideawayID, "choose "+c.Name, ids(c.InstanceID)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func hideawaySearch() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceHideawayPicks = false
	return c
}

func hideawayBasic(id, name string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = name, "Basic Land — "+name
	return c
}

func TestHideawaySwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceHideawayPicks || !heuristic.DefaultConfig().PriceHideawayPicks {
		t.Error("want PriceHideawayPicks on in DefaultConfig and off in BaselineConfig")
	}
}

// The Hydra is hidden, not a basic land, though the bot is short of
// lands. The switch-off difference is pinned by the judged suite
// positions judged-61e186dc-1686-s0 (a Mountain hidden over Kalonian
// Hydra) and judged-e19d2389-1857-s3 (Woe Strider over Rolling
// Hamsphere), which fail with it off.
func TestHideawayHidesTheSpellNotTheLand(t *testing.T) {
	const reason = "Evercoat Ursine — exile one of them face down"
	hydra := creature(cardID(1), 0, "Kalonian Hydra", 4, 4, keywords("trample"))
	hydra.ManaCost = "{3}{G}{G}"
	mountain, forest := hideawayBasic(cardID(2), "Mountain"), hideawayBasic(cardID(3), "Forest")
	if got := hideawayPick(t, heuristic.DefaultConfig(), reason, mountain, forest, hydra); got != "choose Kalonian Hydra" {
		t.Errorf("chose %q, want the Hydra hidden for a free play", got)
	}
}

// Of two spells the dearer free play is hidden: the cheap one stays
// castable from a later draw.
func TestHideawayHidesTheDearerSpell(t *testing.T) {
	const reason = "Evercoat Ursine — exile one of them face down"
	strider := creature(cardID(1), 0, "Woe Strider", 3, 2)
	strider.ManaCost = "{2}{B}"
	wurm := creature(cardID(2), 0, "Baloth", 6, 6)
	wurm.ManaCost = "{5}{G}{G}"
	if got := hideawayPick(t, heuristic.DefaultConfig(), reason, strider, wurm); got != "choose Baloth" {
		t.Errorf("chose %q, want the seven-mana Baloth", got)
	}
}

// Vivien's look is paid for and creature-only, so it keeps the tutor
// price: the switch must not change her pick.
func TestHideawayLeavesVivienAlone(t *testing.T) {
	const reason = "Vivien, Champion of the Wilds — exile one of them face down"
	hydra := creature(cardID(1), 0, "Kalonian Hydra", 4, 4)
	hydra.ManaCost = "{3}{G}{G}"
	mountain, forest := hideawayBasic(cardID(2), "Mountain"), hideawayBasic(cardID(3), "Forest")
	on := hideawayPick(t, heuristic.DefaultConfig(), reason, mountain, forest, hydra)
	off := hideawayPick(t, hideawaySearch(), reason, mountain, forest, hydra)
	if on != off {
		t.Errorf("Vivien's pick changed with the switch: %q on, %q off", on, off)
	}
}
