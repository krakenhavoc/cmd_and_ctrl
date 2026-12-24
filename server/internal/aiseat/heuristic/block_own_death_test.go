package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_own_death_test.go pins #7636 (Config.BlockOwnDeathTokens,
// Config.BlockCashesCards).

func myWurmcoil(tokens int) protocol.CardView {
	w := creature(cardID(1), 0, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink"))
	w.ManaCost = "{6}"
	pp := &protocol.PurposeView{Fires: "self_dies"}
	if tokens > 0 {
		pp.Tokens, pp.CreatureTokens, pp.CreatureTokenPower, pp.CreatureTokenToughness = tokens, tokens, 3, 3
	}
	w.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create two 3/3 Wurms", Dies: true, Purpose: pp}}
	return w
}

func teysaOf(controller int) protocol.CardView {
	c := creature(cardID(30+controller), controller, "Teysa Karlov", 2, 4, tapped())
	c.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	return c
}

// judged-02de36a7-1645-s1 cut down: under the bot's Teysa, Wurmcoil Engine
// trades with a deathtouch Rat for four Wurms. Without the declared tokens,
// or with the doubler on the other side, it stays home.
func TestWurmcoilBlocksForItsOwnWurms(t *testing.T) {
	rats := creature(cardID(900), 1, "Typhoid Rats", 1, 1, keywords("deathtouch"))
	off := func(c *heuristic.Config) { c.BlockOwnDeathTokens = false }
	for _, tc := range []struct {
		name  string
		wurm  protocol.CardView
		teysa int
		tweak func(*heuristic.Config)
		want  string
	}{
		{"my Teysa", myWurmcoil(2), 0, nil, "Block Typhoid Rats with Wurmcoil Engine"},
		{"switch off", myWurmcoil(2), 0, off, "No blocks"},
		{"no tokens declared", myWurmcoil(0), 0, nil, "No blocks"},
		{"their Teysa", myWurmcoil(2), 1, nil, "No blocks"},
	} {
		b := blockTable{life: 10, attackers: []protocol.CardView{rats}, blockers: []protocol.CardView{tc.wurm},
			others: []protocol.CardView{teysaOf(tc.teysa)}}
		if got := b.decide(t, tc.tweak); got != tc.want {
			t.Errorf("%s: chose %q; want %q", tc.name, got, tc.want)
		}
	}
}

// judged-ef9d7636-1151-s3 cut down: 28 life, three 5/6s attacking leave 13,
// inside their next swing.
func TestACardThatPaysForItselfChumpsBeforeTheNextAttack(t *testing.T) {
	var atks []protocol.CardView
	for i := 0; i < 3; i++ {
		atks = append(atks, creature(cardID(900+i), 1, "Tarmogoyf", 5, 6))
	}
	const treasure = "Create a Treasure token"
	crook := withRow(creature(cardID(1), 0, "Common Crook", 2, 2), treasure, true)
	leader := crook
	leader.IsCommander = true
	off := func(c *heuristic.Config) { c.BlockCashesCards = false }
	for _, tc := range []struct {
		name  string
		life  int
		blk   protocol.CardView
		tweak func(*heuristic.Config)
		want  string
	}{
		{"cashed", 28, crook, nil, "Block Tarmogoyf with Common Crook"},
		{"switch off", 28, crook, off, "No blocks"},
		{"next attack not lethal", 40, crook, nil, "No blocks"},
		{"no dies row", 28, creature(cardID(1), 0, "Grizzly Bears", 2, 2), nil, "No blocks"},
		{"a body its row does not pay for", 28, withRow(creature(cardID(1), 0, "Big Crook", 4, 4), treasure, true), nil, "No blocks"},
		{"my commander", 28, leader, nil, "No blocks"},
	} {
		b := blockTable{life: tc.life, attackers: atks, blockers: []protocol.CardView{tc.blk}}
		if got := b.decide(t, tc.tweak); got != tc.want {
			t.Errorf("%s: chose %q; want %q", tc.name, got, tc.want)
		}
	}
}

// Nested Shambler's row as the catalog now declares it: the 1/1 chumps a
// 10/8 at 24 life; the undeclared row it had stays home.
func TestNestedShamblerChumpsForItsSquirrel(t *testing.T) {
	big := creature(cardID(900), 1, "Colossus", 10, 8)
	const label = "A tapped Squirrel for each point of its power"
	live := withRow(creature(cardID(1), 0, "Nested Shambler", 1, 1), label, true)
	live.AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "self_dies", TokensCounted: "source_power", CreatureTokenPower: 1, CreatureTokenToughness: 1}
	old := withRow(creature(cardID(1), 0, "Nested Shambler", 1, 1), label, false)
	for want, blk := range map[string]protocol.CardView{"Block Colossus with Nested Shambler": live, "No blocks": old} {
		b := blockTable{life: 24, attackers: []protocol.CardView{big}, blockers: []protocol.CardView{blk}}
		if got := b.decide(t, nil); got != want {
			t.Errorf("chose %q; want %q", got, want)
		}
	}
}

// judged-3b87c178-1365-s2 cut down (#7850, Config.BlockOwnDeathTokensFull):
// at 29, Wurmcoil Engine trades with Sun Titan for its two Wurms, counted
// at full worth as an attacker's tokens are. A Wurmcoil whose row makes one
// 1/1 does not, and neither does the Wurmcoil in front of a 1/1 deathtouch
// Rat with no doubler: the Wurms do not pay for a body traded for a Rat.
// Seat 1's tapped Selfless Spirit caps the kill, as it did there.
func TestWurmcoilTradesWithSunTitanForItsWurms(t *testing.T) {
	spirit := creature(cardID(902), 1, "Selfless Spirit", 2, 1, keywords("flying"), tapped())
	spirit.ActivatedAbilities = []protocol.ActivatedAbilityView{{SacrificeSelf: true, Label: "Sacrifice this creature: Creatures you control gain indestructible until end of turn.",
		Purpose: &protocol.PurposeView{Answers: &[]string{"survive"}, Saves: &protocol.SavesView{Matches: "creatures"}}}}
	titan := creature(cardID(900), 1, "Sun Titan", 6, 6, keywords("vigilance"))
	titan.ManaCost = "{4}{W}{W}"
	rats := creature(cardID(901), 1, "Typhoid Rats", 1, 1, keywords("deathtouch"))
	small := myWurmcoil(1)
	small.AbilityRows[0].Purpose.CreatureTokenPower, small.AbilityRows[0].Purpose.CreatureTokenToughness = 1, 1
	off := func(c *heuristic.Config) { c.BlockOwnDeathTokensFull = false }
	for _, tc := range []struct {
		name  string
		atk   protocol.CardView
		wurm  protocol.CardView
		tweak func(*heuristic.Config)
		want  string
	}{
		{"Sun Titan", titan, myWurmcoil(2), nil, "Block Sun Titan with Wurmcoil Engine"},
		{"switch off", titan, myWurmcoil(2), off, "No blocks"},
		{"one 1/1", titan, small, nil, "No blocks"},
		{"a Rat, no doubler", rats, myWurmcoil(2), nil, "No blocks"},
	} {
		b := blockTable{life: 29, attackers: []protocol.CardView{tc.atk}, blockers: []protocol.CardView{tc.wurm}, others: []protocol.CardView{spirit}}
		if got := b.decide(t, tc.tweak); got != tc.want {
			t.Errorf("%s: chose %q; want %q", tc.name, got, tc.want)
		}
	}
}
