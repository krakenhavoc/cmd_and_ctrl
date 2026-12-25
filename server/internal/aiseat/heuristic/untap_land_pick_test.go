package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_land_pick_test.go — #8008, Config.UntapPickByMana
// (untap_land_pick.go): judged66, seed 6666206, game 429ad12d seq 1824.
// Nissa, Who Shakes the World's +1 untapped Command Tower over Canopy
// Vista, a Forest that taps for {G}{G} under her static, and Llanowar
// Loamspeaker stayed in hand.

const nissaPlusOne = "+1: Put three +1/+1 counters on up to one target noncreature land you control. Untap it. It becomes a 0/0 Elemental creature with vigilance and haste that's still a land."

func nissaPlusOneMove(t *testing.T, src, target string) legal.Move {
	t.Helper()
	params := map[string]any{"source_card_id": src, "ability_index": 0, "targets": []map[string]string{cardTarget(target)}}
	return legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Nissa +1 on " + target, Source: uuid.MustParse(src), Params: mustJSON(t, params)}
}

func TestNissaUntapsTheForestWhoseManaCastsLoamspeaker(t *testing.T) {
	nissa := protocol.CardView{InstanceID: cardID(1), Name: "Nissa, Who Shakes the World", Owner: seatID(0).String(),
		Controller: seatID(0).String(), TypeLine: "Legendary Planeswalker — Nissa", ManaCost: "{3}{G}{G}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: nissaPlusOne}}}
	tower := land(cardID(10), 0)
	tower.Name, tower.TypeLine, tower.Tapped = "Command Tower", "Land", true
	tower.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|G}"}}
	vista := land(cardID(11), 0)
	vista.Name, vista.TypeLine, vista.Tapped = "Canopy Vista", "Land — Forest Plains", true
	vista.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G|W}", TriggerAdds: "{G}"}}
	plains := land(cardID(12), 0)
	plains.Name, plains.TypeLine, plains.Tapped = "Plains", "Basic Land — Plains", true
	plains.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
	loam := creature(cardID(20), 0, "Llanowar Loamspeaker", 1, 3)
	loam.TypeLine, loam.ManaCost = "Creature — Elf Druid", "{1}{G}"

	v := newView([]protocol.PlayerView{newSeat(0, withHand(loam)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(nissa, tower, vista, plains), withTurn(13, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		nissaPlusOneMove(t, nissa.InstanceID, tower.InstanceID),
		nissaPlusOneMove(t, nissa.InstanceID, plains.InstanceID),
		nissaPlusOneMove(t, nissa.InstanceID, vista.InstanceID))

	off := heuristic.DefaultConfig()
	off.UntapPickByMana = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Nissa +1 on "+vista.InstanceID {
		t.Fatalf("switched off, chose the Vista already; the test no longer shows the tie")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Nissa +1 on "+vista.InstanceID {
		t.Errorf("chose %q; want Nissa's +1 on Canopy Vista, whose {G}{G} casts Llanowar Loamspeaker", got)
	}
}
