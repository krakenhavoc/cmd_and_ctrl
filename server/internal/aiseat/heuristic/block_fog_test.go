package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_fog_test.go pins Config.BlockHeldFog (block_fog.go) on boards cut
// down from blocks1's blind audit: Zinnia chumped Cordial Vampire at 6
// life facing 25, and the bot then cast Riot Control, which prevented
// all of it (seed 142009, t10w05; the same in 142403 and 142406).

// riotControl is a held "prevent" shield, as the catalog declares Riot
// Control.
func riotControl(id string) protocol.CardView {
	c := spell(id, 0, "Riot Control", "{2}{W}")
	a := []string{"prevent"}
	c.Purpose = &protocol.PurposeView{Answers: &a}
	return c
}

// fogBlock decides seat 0's first block at life, facing the attackers,
// with the blockers home, hand in hand and lands untapped lands.
func fogBlock(t *testing.T, life, lands int, hand []protocol.CardView, attackers, blockers []protocol.CardView, tweak func(*heuristic.Config)) string {
	t.Helper()
	var cards []protocol.CardView
	for i := 0; i < lands; i++ {
		cards = append(cards, land(cardID(700+i), 0))
	}
	for _, a := range attackers {
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
	}
	cards = append(cards, blockers...)
	me := newSeat(0, withLife(life), withHand(hand...))
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	var moves []legal.Move
	var names []string
	for _, a := range attackers {
		for _, b := range blockers {
			moves = append(moves, blockMove(t, 0, b.InstanceID, a.InstanceID))
			names = append(names, "Block "+a.Name+" with "+b.Name)
		}
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	d := decideWith(t, input(0, v, moves...), tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

func chumpUnderFog(c *heuristic.Config) { c.BlockHeldFog = false }

// The lethal swing is not chumped while Riot Control is held with the
// mana for it; it is without the mana, without the card, and with the
// switch off.
func TestAHeldFogKeepsTheChumpHome(t *testing.T) {
	zinnia := creature(cardID(1), 0, "Zinnia, Valley's Voice", 3, 4)
	zinnia.IsCommander = true
	atk := []protocol.CardView{creature(cardID(900), 1, "Cordial Vampire", 25, 25)}
	blk := []protocol.CardView{zinnia}
	fog := []protocol.CardView{riotControl(cardID(50))}
	if got := fogBlock(t, 6, 3, fog, atk, blk, nil); got != "No blocks" {
		t.Fatalf("Riot Control held with 3 lands: chose %q; want No blocks", got)
	}
	if got := fogBlock(t, 6, 3, fog, atk, blk, chumpUnderFog); got != "Block Cordial Vampire with Zinnia, Valley's Voice" {
		t.Fatalf("switch off: chose %q; want the chump", got)
	}
	if got := fogBlock(t, 6, 2, fog, atk, blk, nil); got != "Block Cordial Vampire with Zinnia, Valley's Voice" {
		t.Fatalf("Riot Control held with 2 lands: chose %q; want the chump", got)
	}
	if got := fogBlock(t, 6, 3, nil, atk, blk, nil); got != "Block Cordial Vampire with Zinnia, Valley's Voice" {
		t.Fatalf("no Fog: chose %q; want the chump", got)
	}
}

// Under the Fog a block is still taken for what it kills, while what is
// left stays lethal; a block that ends the lethal is not, since the Fog
// would not come.
func TestAHeldFogStillKillsButKeepsTheLethal(t *testing.T) {
	wall := creature(cardID(1), 0, "Wall", 3, 5)
	fog := []protocol.CardView{riotControl(cardID(50))}
	atk := []protocol.CardView{
		creature(cardID(900), 1, "Wurm", 8, 8),
		creature(cardID(901), 1, "Bear", 2, 2),
	}
	if got := fogBlock(t, 6, 3, fog, atk, []protocol.CardView{wall}, nil); got != "Block Bear with Wall" {
		t.Fatalf("6 life, 10 coming: chose %q; want the free kill of the Bear (8 still lethal)", got)
	}
	if got := fogBlock(t, 9, 3, fog, atk, []protocol.CardView{wall}, nil); got != "No blocks" {
		t.Fatalf("9 life, 10 coming: chose %q; want No blocks (the Bear block leaves 8, and no Fog)", got)
	}
}

func fogIgnoresCantCast(c *heuristic.Config) { c.HeldFogReadsCantCast = false }

// judged25 (judged-06a555c0-1995-s1, seed 262502): Riot Control held
// under the attacker's Dragonlord Dromoka ("your opponents can't cast
// spells during your turn") is stamped cant_cast and never comes. At 26
// life facing 33 in the air the bot blocked nothing; Zinnia on the
// non-trampling Ur-Dragon leaves it on 3.
func TestAFogTheTableStopsCastingIsNoFog(t *testing.T) {
	zinnia := creature(cardID(1), 0, "Zinnia, Valley's Voice", 1, 3)
	zinnia.IsCommander = true
	atk := []protocol.CardView{
		creature(cardID(900), 1, "The Ur-Dragon", 10, 10),
		creature(cardID(901), 1, "Teval, Arbiter of Virtue", 6, 6),
		creature(cardID(902), 1, "Dragonlord Dromoka", 5, 7),
		creature(cardID(903), 1, "Neriv, Crackling Vanguard", 4, 4),
		creature(cardID(904), 1, "Dragonlord Atarka", 8, 8),
	}
	blk := []protocol.CardView{zinnia}
	rc := riotControl(cardID(50))
	rc.CantCast = "Dragonlord Dromoka — your opponents can't cast spells during your turn."
	fog := []protocol.CardView{rc}
	if got := fogBlock(t, 26, 3, fog, atk, blk, nil); got != "Block The Ur-Dragon with Zinnia, Valley's Voice" {
		t.Fatalf("Riot Control stamped cant_cast: chose %q; want Zinnia on the Ur-Dragon", got)
	}
	if got := fogBlock(t, 26, 3, fog, atk, blk, fogIgnoresCantCast); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want No blocks, as before judged25", got)
	}
}
