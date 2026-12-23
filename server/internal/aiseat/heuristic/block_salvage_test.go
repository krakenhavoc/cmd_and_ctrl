package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_salvage_test.go pins #7235's second slice (block_salvage.go) on
// boards cut down from judged-0e1a1700-1397-s0 (Sakura-Tribe Elder),
// judged-4945f50a-1980-s1 (Startled Relic Sloth) and
// judged-34cf072f-1598-s2 (Orochi Soul-Reaver). The Elder's attacker is a
// 3/3 here: against the window's 2/2 the block prices at -0.01 (0.24 of
// life saved for 0.25 of body), so that position is still a known miss.

func noSpendsSaves(c *heuristic.Config) { c.BlockSpendsSaves = false }
func noStopsHits(c *heuristic.Config)   { c.BlockStopsHits = false }

func tribeElder() protocol.CardView {
	e := creature(cardID(1), 0, "Sakura-Tribe Elder", 1, 1)
	e.ManaCost = "{1}{G}"
	e.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: "Sacrifice Sakura-Tribe Elder: Search your library for a basic land card.",
		SacrificeSelf: true, Purpose: &protocol.PurposeView{Lands: 1},
	}}
	e.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: e.ActivatedAbilities[0].Label}}
	return e
}

func elderBoard(atk protocol.CardView) blockTable {
	return blockTable{life: 26, attackers: []protocol.CardView{atk}, blockers: []protocol.CardView{tribeElder()}, opp: []seatOpt{withHandCount(3)}}
}

func TestABlockerThatCashesItselfInIsNotLost(t *testing.T) {
	const block = "Block Kaust with Sakura-Tribe Elder"
	b := elderBoard(creature(cardID(900), 1, "Kaust", 3, 3))
	if got := b.decide(t, nil); got != block {
		t.Fatalf("chose %q; want the Elder's free block", got)
	}
	if got := b.decide(t, noSpendsSaves); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
	// Trample: once the Elder is sacrificed all the damage comes through
	// (CR 702.19d).
	if got := elderBoard(creature(cardID(900), 1, "Kaust", 3, 3, keywords("trample"))).decide(t, nil); got != "No blocks" {
		t.Fatalf("trampler: chose %q; want No blocks", got)
	}
	// A body with no such row, or a row that costs mana, is still a chump.
	for _, cost := range []string{"", "{3}"} {
		e := tribeElder()
		if e.ActivatedAbilities[0].ManaCost = cost; cost == "" {
			e.ActivatedAbilities = nil
		}
		b.blockers = []protocol.CardView{e}
		if got := b.decide(t, nil); got != "No blocks" {
			t.Fatalf("row cost %q: chose %q; want no chump", cost, got)
		}
	}
}

// The block is free only because the bot then takes the land.
func TestTheBlockingElderIsSacrificed(t *testing.T) {
	kaust := creature(cardID(900), 1, "Kaust", 3, 3, tapped(), attacking(0))
	elder := tribeElder()
	elder.BlockingTarget = kaust.InstanceID
	v := newView([]protocol.PlayerView{newSeat(0, withLife(26)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(kaust, elder), withTurn(9, 1, "declare_blockers"))
	crack := legal.Move{Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate, Label: "sacrifice the Elder",
		Params: mustJSON(t, map[string]any{"source_card_id": elder.InstanceID, "ability_index": 0})}
	if i, why := decideOn(t, heuristic.New(), v, passMove(0), crack); i != 1 {
		t.Fatalf("picked %d (%s), want the Elder sacrificed", i, why)
	}
}

func resilience(b protocol.CardView, cost string) protocol.CardView {
	s := spell(cardID(50), 0, "Divine Resilience", cost)
	s.TypeLine = "Instant"
	s.TargetMode = "creature"
	s.LegalTargets = &protocol.LegalTargetsView{Cards: []string{b.InstanceID}, Min: 1, Max: 1}
	s.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{
		UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Keywords: []string{"indestructible"}},
	}}}
	return s
}

// slothView is the Sloth's window: decide it with the block offered, or
// after the block with the spell offered.
func slothView(atkPower, atkTough int, cost string, blocked, landTapped bool) protocol.GameView {
	army := asToken(creature(cardID(900), 1, "Goblin Army", atkPower, atkTough, keywords("trample"), tapped(), attacking(0)))
	sloth := creature(cardID(1), 0, "Startled Relic Sloth", 4, 4, keywords("trample", "lifelink"))
	sloth.ManaCost = "{2}{R}{W}"
	if blocked {
		sloth.BlockingTarget = army.InstanceID
	}
	plains := land(cardID(2), 0)
	plains.TypeLine = "Basic Land — Plains"
	plains.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
	plains.Tapped = landTapped
	return newView([]protocol.PlayerView{newSeat(0, withLife(18), withHand(resilience(sloth, cost))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(army, sloth, plains), withTurn(12, 1, "declare_blockers"))
}

func TestAHeldInstantSavesTheBlocker(t *testing.T) {
	blocks := func(v protocol.GameView, tweak func(*heuristic.Config)) bool {
		return decideWith(t, input(0, v, blockMove(t, 0, cardID(1), cardID(900)), finishBlocksMove(0)), tweak).Index == 0
	}
	if !blocks(slothView(4, 2, "{W}", false, false), nil) {
		t.Fatal("no block; want the Sloth in front of the Army")
	}
	if blocks(slothView(4, 2, "{W}", false, false), noSpendsSaves) {
		t.Fatal("switch off: blocked; want the old no block")
	}
	for name, v := range map[string]protocol.GameView{
		"land tapped":           slothView(4, 2, "{W}", false, true),
		"wrong colour":          slothView(4, 2, "{U}", false, false),
		"attacker does not die": slothView(4, 6, "{W}", false, false),
	} {
		if blocks(v, nil) {
			t.Errorf("%s: blocked; want no block", name)
		}
	}
	// And the bot then casts it.
	v := slothView(4, 2, "{W}", true, false)
	if i, why := decideOn(t, heuristic.New(), v, passMove(0), castMove(t, 0, cardID(50), "Divine Resilience", cardTarget(cardID(1)))); i != 1 {
		t.Fatalf("after the block picked %d (%s), want Divine Resilience", i, why)
	}
}

func reaverBoard(typeLine string, blocker protocol.CardView) blockTable {
	r := withRow(creature(cardID(900), 1, "Reaver", 5, 4), "Create a Treasure and manifest the top card of that player's library", false)
	r.TypeLine, r.ManaCost = typeLine, "{5}{B}"
	return blockTable{life: 27, attackers: []protocol.CardView{r}, blockers: []protocol.CardView{blocker}, opp: []seatOpt{withHandCount(4)}}
}

func TestABlockCountsTheHitTriggerItStops(t *testing.T) {
	const ninja = "Creature — Snake Ninja Rogue"
	dragon := creature(cardID(1), 0, "Dragon", 4, 4, keywords("flying"), sick())
	dragon.ManaCost = "{3}{G}"
	dragon.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Can't attack unless defending player controls a creature."}}
	if got := reaverBoard(ninja, dragon).decide(t, nil); got != "Block Reaver with Dragon" {
		t.Fatalf("chose %q; want the trade", got)
	}
	if got := reaverBoard(ninja, dragon).decide(t, noStopsHits); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
	if got := reaverBoard("Creature — Snake Rogue", dragon).decide(t, nil); got != "No blocks" {
		t.Fatalf("no known hit trigger: chose %q; want No blocks", got)
	}
	// A Ninja whose hit row is declared (a halving, priced as life) has no
	// other: its attack trigger is not counted.
	declared := reaverBoard(ninja, dragon)
	declared.attackers[0].AbilityRows = append(declared.attackers[0].AbilityRows, protocol.AbilityRowView{Kind: "triggered",
		Label: "loses half their life", Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", HalvesLife: true}})
	if on, off := declared.decide(t, nil), declared.decide(t, noStopsHits); on != off {
		t.Fatalf("declared hit row: %q with the switch, %q without; want the same", on, off)
	}
	// Never for a chump: a 1/1 dies and the Ninja lives.
	if got := reaverBoard(ninja, creature(cardID(1), 0, "Bear", 1, 1)).decide(t, nil); got != "No blocks" {
		t.Fatalf("chump: chose %q; want No blocks", got)
	}
}
