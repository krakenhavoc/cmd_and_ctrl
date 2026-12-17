package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6703: a sweep whose amount is a count (Olivia's Wrath's Vampires,
// Showstopping Surprise's target's power) is priced by that count on this
// board. It announces no X, and read as X it removed nothing.

func vampire(id string, controller int, name string, p, t int) protocol.CardView {
	c := creature(id, controller, name, p, t)
	c.TypeLine = "Creature — Vampire Knight"
	return c
}

// sweepCastValue is the value of seat 0 casting c (targeting `target`
// when it is not empty) in its main phase over `bf`, with eight lands.
func sweepCastValue(t *testing.T, cfg heuristic.Config, c protocol.CardView, target string, bf ...protocol.CardView) float64 {
	t.Helper()
	bf = append([]protocol.CardView(nil), bf...)
	for i := range 8 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	params := map[string]any{"instance_id": c.InstanceID, "from_zone": "hand"}
	if target != "" {
		params["targets"] = []map[string]any{{"kind": "card", "id": target}}
	}
	m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast " + c.Name, Source: uuid.MustParse(c.InstanceID), Params: mustJSON(t, params)}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), m)) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("cast not ranked")
	return 0
}

func TestOliviasWrathIsPricedByTheVampiresItCounts(t *testing.T) {
	wrath := sorcery(cardID(1), 0, "Olivia's Wrath", "{4}{B}", &protocol.PurposeView{Sweep: &protocol.SweepView{
		Matches: "creatures", How: "minus", AmountCounted: "subtype_you_control", CountSubtype: "Vampire", SparesSubtype: "Vampire"}})
	opponents := []protocol.CardView{
		creature(cardID(20), 1, "Grizzly Bears", 2, 2), creature(cardID(21), 1, "Hill Giant", 3, 3),
		creature(cardID(22), 2, "Trained Armodon", 3, 3), creature(cardID(23), 3, "Centaur Courser", 3, 3),
	}
	vamps := []protocol.CardView{
		vampire(cardID(10), 0, "Vampire A", 2, 2), vampire(cardID(11), 0, "Vampire B", 2, 2),
		vampire(cardID(12), 0, "Vampire C", 2, 2),
	}
	cfg := heuristic.DefaultConfig()
	with := sweepCastValue(t, cfg, wrath, "", append(vamps, opponents...)...)
	without := sweepCastValue(t, cfg, wrath, "", opponents...)
	if with <= without+1 {
		t.Errorf("three Vampires (kill four opposing creatures) %.2f, none %.2f: the count must price the kills", with, without)
	}
	off := cfg
	off.CountSweeps = false
	if v := sweepCastValue(t, off, wrath, "", append(vamps, opponents...)...); v >= with {
		t.Errorf("CountSweeps off prices the Wrath at %.2f, not below the counted %.2f", v, with)
	}
}

func TestShowstoppingSurpriseIsPricedByItsTargetsPower(t *testing.T) {
	surprise := sorcery(cardID(1), 0, "Showstopping Surprise", "{3}{R}{R}", &protocol.PurposeView{Sweep: &protocol.SweepView{
		Matches: "creatures", How: "damage", AmountCounted: "target_power", SparesTarget: true}})
	big, small := creature(cardID(10), 0, "Big", 5, 5), creature(cardID(11), 0, "Small", 1, 6)
	bf := []protocol.CardView{big, small,
		creature(cardID(20), 1, "Grizzly Bears", 2, 2), creature(cardID(21), 1, "Hill Giant", 3, 3),
		creature(cardID(22), 2, "Trained Armodon", 3, 3), creature(cardID(23), 3, "Craw Wurm", 6, 4),
	}
	cfg := heuristic.DefaultConfig()
	onBig, onSmall := sweepCastValue(t, cfg, surprise, big.InstanceID, bf...), sweepCastValue(t, cfg, surprise, small.InstanceID, bf...)
	if onBig <= onSmall+1 {
		t.Errorf("aimed at the 5-power creature %.2f, at the 1-power one %.2f: the power must size the sweep", onBig, onSmall)
	}
	off := cfg
	off.CountSweeps = false
	if v := sweepCastValue(t, off, surprise, big.InstanceID, bf...); v >= onBig {
		t.Errorf("CountSweeps off prices the Surprise at %.2f, not below the counted %.2f", v, onBig)
	}
}

// Round 11 of #3615: Deluge of Doom counts the card types among the cards
// in its caster's graveyard, Terror Tide the permanent cards there. Read
// as an X of 0, Deluge of Doom was never cast in 13 seat-games of the
// Duskmourn precon table.
func TestGraveyardCountedSweepsArePricedByTheGraveyard(t *testing.T) {
	cases := []struct {
		name, count string
	}{
		{"Deluge of Doom", "card_types_in_your_graveyard"},
		{"Terror Tide", "permanent_cards_in_your_graveyard"},
	}
	opponents := []protocol.CardView{
		creature(cardID(20), 1, "Grizzly Bears", 2, 2), creature(cardID(21), 1, "Hill Giant", 3, 3),
		creature(cardID(22), 2, "Trained Armodon", 3, 3), creature(cardID(23), 3, "Centaur Courser", 3, 3),
	}
	yard := []protocol.CardView{
		creature(cardID(60), 0, "Dead Bear", 2, 2),
		{InstanceID: cardID(61), Name: "Dead Rock", TypeLine: "Artifact"},
		{InstanceID: cardID(62), Name: "Dead Land", TypeLine: "Land"},
		{InstanceID: cardID(63), Name: "Dead Spell", TypeLine: "Sorcery"},
	}
	for _, tc := range cases {
		sweep := sorcery(cardID(1), 0, tc.name, "{2}{B}", &protocol.PurposeView{Sweep: &protocol.SweepView{
			Matches: "creatures", How: "minus", AmountCounted: tc.count}})
		cfg := heuristic.DefaultConfig()
		full := graveyardSweepValue(t, cfg, sweep, yard, opponents)
		empty := graveyardSweepValue(t, cfg, sweep, nil, opponents)
		if full <= empty+1 {
			t.Errorf("%s: a graveyard that kills four opposing creatures %.2f, an empty one %.2f: the count must price the kills", tc.name, full, empty)
		}
	}
}

// graveyardSweepValue is sweepCastValue with `yard` in seat 0's graveyard.
func graveyardSweepValue(t *testing.T, cfg heuristic.Config, c protocol.CardView, yard, bf []protocol.CardView) float64 {
	t.Helper()
	bf = append([]protocol.CardView(nil), bf...)
	for i := range 8 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(c), withGraveyard(yard...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast " + c.Name, Source: uuid.MustParse(c.InstanceID),
		Params: mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand"})}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), m)) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("cast not ranked")
	return 0
}
