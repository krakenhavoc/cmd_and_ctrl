package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_mana_test.go — #7150: a cost nothing else of the bot's can use.

const (
	clueLabel = "{2}, Sacrifice this artifact: Draw a card"
	mapLabel  = "{1}, {T}, Sacrifice this artifact: Target creature you control explores"
	idolLabel = "{T}, Pay six {E}: Create a 6/12 colorless Construct artifact creature token with trample. Activate only as a sorcery."
)

func idleManaWaits() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.IdleManaNow = false })
}

func oneShotToken(id, name string, row protocol.ActivatedAbilityView) protocol.CardView {
	c := rock(id, 0, name, "")
	c.TypeLine, c.IsToken, c.ActivatedAbilities = "Token Artifact — "+name, true, []protocol.ActivatedAbilityView{row}
	return c
}

func handSpell(id, name, typeLine, cost string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, KnownByYou: true,
		Owner: seatID(0).String(), Controller: seatID(0).String()}
}

// A Clue is cracked in an opponent's end step before the last one when no
// card in hand and no other ability could use the mana, and kept while one
// could.
func TestClueIsCrackedWithIdleMana(t *testing.T) {
	clue := oneShotToken(cardID(1), "Clue", protocol.ActivatedAbilityView{Index: 0, Label: clueLabel, SacrificeSelf: true, ManaCost: "{2}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}}})
	icy := rock(cardID(2), 0, "Icy Manipulator", "{4}")
	icy.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{1}, {T}: Tap target artifact, creature, or land.", TapCost: true, ManaCost: "{1}"}}
	sorcery := handSpell(cardID(70), "Divination", "Sorcery", "{2}{U}")
	counter := handSpell(cardID(71), "Counterspell", "Instant", "{U}{U}")
	dear := handSpell(cardID(72), "Fact or Fiction", "Instant", "{3}{U}")
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		active int
		step   string
		lands  int
		hand   protocol.CardView
		more   []protocol.CardView
		want   bool
	}{
		{"nothing at instant speed", heuristic.New(), 1, "end", 2, sorcery, nil, true},
		{"switch off", idleManaWaits(), 1, "end", 2, sorcery, nil, false},
		{"a counterspell wants the mana", heuristic.New(), 1, "end", 2, counter, nil, false},
		{"mana for both", heuristic.New(), 1, "end", 4, counter, nil, true},
		{"an instant out of reach before the untap", heuristic.New(), 1, "end", 2, dear, nil, true},
		{"another ability wants the mana", heuristic.New(), 1, "end", 2, sorcery, []protocol.CardView{icy}, false},
		{"not at the end step", heuristic.New(), 1, "begin_combat", 2, sorcery, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bf := append(append(manaLands(tc.lands, 0, 40), clue), tc.more...)
			v := newView([]protocol.PlayerView{newSeat(0, withHand(tc.hand)), newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(bf...), withTurn(6, tc.active, tc.step))
			in := input(0, v, passMove(0), activateMove(t, 0, clue.InstanceID, clueLabel, nil))
			if got := chose(t, in, decide(t, tc.policy, in)) == clueLabel; got != tc.want {
				t.Errorf("cracked the Clue: %v, want %v", got, tc.want)
			}
		})
	}
}

// A Map, which only the bot's main phases may crack, goes before combat
// when no card in hand can use the mana.
func TestMapIsCrackedBeforeCombatWithIdleMana(t *testing.T) {
	m := oneShotToken(cardID(1), "Map", protocol.ActivatedAbilityView{Index: 0, Label: mapLabel, TapCost: true, SacrificeSelf: true, ManaCost: "{1}",
		SorcerySpeed: true, TargetMode: "permanent"})
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	label := "Map: " + mapLabel
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		hand   protocol.CardView
		want   bool
	}{
		{"nothing castable", heuristic.New(), handSpell(cardID(70), "Mimic Vat", "Artifact", "{3}"), true},
		{"switch off", idleManaWaits(), handSpell(cardID(70), "Mimic Vat", "Artifact", "{3}"), false},
		{"an instant to hold up", heuristic.New(), handSpell(cardID(70), "Opt", "Instant", "{U}"), false},
		{"a land still to play", heuristic.New(), land(cardID(70), 0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seat := newSeat(0, withHand(tc.hand))
			seat.LandDropsPerTurn = 1
			if tc.hand.ManaCost != "" {
				seat.LandsPlayedThisTurn = 1
			}
			v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(append(manaLands(1, 0, 40), m, bear)...), withTurn(9, 0, "precombat_main"), withUpcoming("declare_attackers", "postcombat_main", "end"))
			in := input(0, v, passMove(0), activateMove(t, 0, m.InstanceID, label, nil, cardTarget(bear.InstanceID)))
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("cracked the Map: %v, want %v", got, tc.want)
			}
		})
	}
}

// Mana already floating pays for a late rock: it is no Treasure kept for a
// later turn, and the instant it cannot reach does not hold it.
func TestFloatingManaCastsAnIdleRock(t *testing.T) {
	vessel := rock(cardID(70), 0, "Thought Vessel", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}", Label: "Add {C}"})
	pact := handSpell(cardID(71), "Blood Pact", "Instant", "{2}{B}")
	const label = "Cast Thought Vessel"
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		hand   []protocol.CardView
		pool   int
		want   bool
	}{
		{"one floating, one land", heuristic.New(), []protocol.CardView{vessel, pact}, 1, true},
		{"switch off", idleManaWaits(), []protocol.CardView{vessel, pact}, 1, false},
		{"mana for the instant", heuristic.New(), []protocol.CardView{vessel, pact}, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seat := newSeat(0, withHand(tc.hand...))
			seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
			seat.ManaPool = []protocol.ManaPoolRun{{Color: "C", Count: tc.pool}}
			bf := manaLands(9, 0, 40)
			for i := range bf[1:] {
				bf[i+1].Tapped = true
			}
			v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(bf...), withTurn(9, 0, "precombat_main"), withUpcoming("declare_attackers", "postcombat_main", "end"))
			cast := castMove(t, 0, vessel.InstanceID, label)
			cast.Cost = &legal.MoveCost{Mana: "{2}"}
			in := input(0, v, passMove(0), cast)
			if got := chose(t, in, decide(t, tc.policy, in)) == label; got != tc.want {
				t.Errorf("cast the rock: %v, want %v", got, tc.want)
			}
		})
	}
}

// A mana dork that a static shrink kills as it enters is not an idle rock.
func TestIdleManaDoesNotCastADoomedDork(t *testing.T) {
	elf := creature(cardID(70), 0, "Llanowar Elves", 1, 1)
	elf.ManaCost, elf.ManaAbilities = "{G}", []protocol.ManaAbilityView{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
	norn := creature(cardID(80), 1, "Elesh Norn, Grand Cenobite", 4, 7)
	norn.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Creatures your opponents control get -2/-2."}}
	const label = "Cast Llanowar Elves"
	for _, shrunk := range []bool{false, true} {
		seat := newSeat(0, withHand(elf, handSpell(cardID(71), "Beast Within", "Instant", "{2}{G}")))
		seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
		bf := manaLands(9, 0, 40)
		for i := range bf[1:] {
			bf[i+1].Tapped = true
		}
		if shrunk {
			bf = append(bf, norn)
		}
		v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(bf...), withTurn(9, 0, "precombat_main"), withUpcoming("declare_attackers", "postcombat_main", "end"))
		cast := castMove(t, 0, elf.InstanceID, label)
		cast.Cost = &legal.MoveCost{Mana: "{G}"}
		in := input(0, v, passMove(0), cast)
		if got := chose(t, in, decide(t, heuristic.New(), in)) == label; got == shrunk {
			t.Errorf("under the shrink %v: cast the Elves %v", shrunk, got)
		}
	}
}

// triggerCopyTable is an opponent's upkeep with a trigger of the bot's own
// that declares nothing on the stack, and Strionic Resonator.
func triggerCopyTable(t *testing.T, text string, lands int, hand []protocol.CardView, opposing int, targets ...string) aiseat.Input {
	t.Helper()
	res := rock(cardID(1), 0, "Strionic Resonator", "{2}")
	res.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: "{2}, {T}: Copy target triggered ability you control",
		TapCost: true, ManaCost: "{2}", Purpose: copiesEntry(true)}}
	src := creature(cardID(2), 0, "Illustrious Wanderglyph", 2, 2)
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "A trigger"}}
	bf := append(manaLands(lands, 0, 40), res, src)
	for i := range opposing {
		bf = append(bf, creature(cardID(80+i), 1, "Ogre", 4, 4))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(10, 2, "upkeep"))
	const item = "30000000-0000-0000-0000-000000000001"
	it := protocol.StackItemView{ID: item, Kind: "triggered", Controller: seatID(0).String(), Owner: seatID(0).String(),
		SourceCardID: src.InstanceID, Label: "Illustrious Wanderglyph — a trigger", AbilityText: text}
	for _, id := range targets {
		it.Targets = append(it.Targets, protocol.TargetRefView{Kind: "card", ID: id})
	}
	v.StackItems = []protocol.StackItemView{it}
	return input(0, v, passMove(0), copyRow(t, res, resonatorCopy, item, "{2}"))
}

// The bot copies its own trigger that makes a creature token, or destroys
// a creature with another left, when the mana has no other use.
func TestIdleManaCopiesItsOwnTrigger(t *testing.T) {
	const (
		gnome   = "At the beginning of each upkeep, create a 1/1 colorless Gnome artifact creature token."
		destroy = "When this creature enters, destroy target creature an opponent controls."
	)
	off := withConfig(func(c *heuristic.Config) { c.CopyIdleTriggers = false })
	counter := []protocol.CardView{handSpell(cardID(70), "Counterspell", "Instant", "{U}{U}")}
	ogre := cardID(80)
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		in     aiseat.Input
		want   bool
	}{
		{"a token", heuristic.New(), triggerCopyTable(t, gnome, 3, nil, 0), true},
		{"switch off", off, triggerCopyTable(t, gnome, 3, nil, 0), false},
		{"a counterspell wants the mana", heuristic.New(), triggerCopyTable(t, gnome, 3, counter, 0), false},
		{"a second creature to destroy", heuristic.New(), triggerCopyTable(t, destroy, 3, nil, 2, ogre), true},
		{"nothing else to destroy", heuristic.New(), triggerCopyTable(t, destroy, 3, nil, 1, ogre), false},
		{"a trigger that costs life", heuristic.New(), triggerCopyTable(t, "At the beginning of your upkeep, you lose 1 life and create a 1/1 black Faerie Rogue creature token with flying.", 3, nil, 0), false},
		{"a trigger with no known gain", heuristic.New(), triggerCopyTable(t, "Whenever you cast a spell, scry 1.", 3, nil, 0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := chose(t, tc.in, decide(t, tc.policy, tc.in)) != "Pass priority"; got != tc.want {
				t.Errorf("copied the trigger: %v, want %v", got, tc.want)
			}
		})
	}
}

// Stone Idol Generator makes its 6/12 when nothing else spends the energy.
func TestIdleEnergyIsSpent(t *testing.T) {
	idol := rock(cardID(1), 0, "Stone Idol Generator", "{5}")
	idol.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: idolLabel, TapCost: true, SorcerySpeed: true, EnergyCost: 6,
		Purpose: &protocol.PurposeView{Tokens: 1}}}
	idol.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You get {E}"}, {Kind: "activated", Label: idolLabel}}
	hydra := creature(cardID(2), 0, "Bristling Hydra", 4, 3)
	hydra.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "Pay {E}{E}{E}: Put a +1/+1 counter on this creature. It gains hexproof until end of turn.", EnergyCost: 3}}
	for _, tc := range []struct {
		name   string
		policy *heuristic.Policy
		board  []protocol.CardView
		want   bool
	}{
		{"no other use", heuristic.New(), []protocol.CardView{idol}, true},
		{"switch off", withConfig(func(c *heuristic.Config) { c.IdleEnergyFree = false }), []protocol.CardView{idol}, false},
		{"another energy sink", heuristic.New(), []protocol.CardView{idol, hydra}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seat := newSeat(0)
			seat.Energy = 9
			v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
				withBattlefield(tc.board...), withTurn(8, 0, "postcombat_main"), withUpcoming("end"))
			in := input(0, v, passMove(0), activateMove(t, 0, idol.InstanceID, idolLabel, &legal.MoveCost{Energy: 6}))
			if got := chose(t, in, decide(t, tc.policy, in)) == idolLabel; got != tc.want {
				t.Errorf("made the Construct: %v, want %v", got, tc.want)
			}
		})
	}
}
