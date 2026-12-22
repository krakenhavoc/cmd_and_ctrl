package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_trade_test.go pins #6797 (Config.BlockTradeCosts) and #6796
// (Config.BlockDeathCredits, Config.BlockCommanderDamage) on boards cut
// down from round 11's judged block windows.

// blockTable is a four-seat table with the bot (seat 0) on life, seat 1
// attacking it with the attackers, and the bot's blockers home. Every
// pairing is offered, then "No blocks".
type blockTable struct {
	life      int
	attackers []protocol.CardView
	blockers  []protocol.CardView
	others    []protocol.CardView
	opp       []seatOpt
	cmdr      map[string]int
}

func (b blockTable) decide(t *testing.T, tweak func(*heuristic.Config)) string {
	t.Helper()
	cards := append([]protocol.CardView{}, b.others...)
	for _, a := range b.attackers {
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
	}
	cards = append(cards, b.blockers...)
	me := newSeat(0, withLife(b.life))
	me.CommanderDamage = b.cmdr
	v := newView([]protocol.PlayerView{me, newSeat(1, b.opp...), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	var moves []legal.Move
	var names []string
	for _, a := range b.attackers {
		for _, blk := range b.blockers {
			moves = append(moves, blockMove(t, 0, blk.InstanceID, a.InstanceID))
			names = append(names, "Block "+a.Name+" with "+blk.Name)
		}
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	in := input(0, v, moves...)
	d := decideWith(t, in, tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

func noDeathCredits(c *heuristic.Config) { c.BlockDeathCredits = false }
func noCmdrDamage(c *heuristic.Config)   { c.BlockCommanderDamage = false }

func withRow(c protocol.CardView, label string, dies bool) protocol.CardView {
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: label, Dies: dies})
	return c
}

func asToken(c protocol.CardView) protocol.CardView {
	c.IsToken = true
	return c
}

// w281: Lion Sash (a card) does not trade with a 1/1 Human token at 34.
func TestABlockDoesNotTradeACardForAToken(t *testing.T) {
	b := blockTable{
		life:      34,
		attackers: []protocol.CardView{asToken(creature(cardID(900), 1, "Human", 1, 1))},
		blockers:  []protocol.CardView{withRow(creature(cardID(1), 0, "Lion Sash", 1, 1), "Exile a card from a graveyard", false)},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("chose %q; want No blocks", got)
	}
	// A token for a token is still a trade worth taking.
	b.blockers = []protocol.CardView{asToken(creature(cardID(1), 0, "Soldier", 1, 1))}
	if got := b.decide(t, nil); got != "Block Human with Soldier" {
		t.Fatalf("token for token: chose %q; want the trade", got)
	}
}

// w186: killing Solemn Simulacrum draws its controller a card, so
// Patron of the Arts does not trade with it at 34.
func TestABlockPricesTheAttackersDiesRow(t *testing.T) {
	b := blockTable{
		life:      34,
		attackers: []protocol.CardView{withRow(creature(cardID(900), 1, "Solemn Simulacrum", 2, 2), "Draw a card", true)},
		blockers:  []protocol.CardView{withRow(creature(cardID(1), 0, "Patron of the Arts", 3, 1), "Create a Treasure token", false)},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("chose %q; want No blocks", got)
	}
}

// w255: Sram eats the free Human token rather than trading with Loyal
// Warhound, with the attacking player tapped out.
func TestAFreeKillBeatsACardTrade(t *testing.T) {
	b := blockTable{
		life: 40,
		attackers: []protocol.CardView{
			withRow(creature(cardID(900), 1, "Loyal Warhound", 3, 1, keywords("vigilance")), "Search for a basic Plains", false),
			asToken(creature(cardID(901), 1, "Human", 1, 1)),
		},
		blockers: []protocol.CardView{withRow(creature(cardID(1), 0, "Sram, Senior Edificer", 2, 2), "Draw a card", false)},
	}
	if got := b.decide(t, nil); got != "Block Human with Sram, Senior Edificer" {
		t.Fatalf("chose %q; want the Human", got)
	}
}

// w183: Yawgmoth 2/4 does not block a 3/3 prowess Mentor when the
// attacking player has mana open and cards in hand; with the player
// tapped out it does. (Without prowess the block is free, #7235.)
func TestABlockOnePumpFromDyingRisksATrick(t *testing.T) {
	b := blockTable{
		life:      28,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Stormcatch Mentor", 3, 3, keywords("prowess"))},
		blockers:  []protocol.CardView{withRow(creature(cardID(1), 0, "Yawgmoth, Thran Physician", 2, 4), "Proliferate", false)},
		others:    []protocol.CardView{land(cardID(800), 1), land(cardID(801), 1)},
		opp:       []seatOpt{withHandCount(3)},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("chose %q; want No blocks against open mana", got)
	}
	b.others = []protocol.CardView{land(cardID(800), 1, tapped()), land(cardID(801), 1, tapped())}
	if got := b.decide(t, nil); got == "No blocks" {
		t.Fatal("tapped out: the free block should be taken")
	}
}

// w262: at 30 life a Warrior token chumps Edgar Markov, who has dealt 11
// commander damage and swings for 7.
func TestABlockCountsCommanderDamage(t *testing.T) {
	edgar := creature(cardID(900), 1, "Edgar Markov", 7, 7, commander())
	b := blockTable{
		life:      30,
		attackers: []protocol.CardView{edgar},
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
		cmdr:      map[string]int{edgar.InstanceID: 11},
	}
	if got := b.decide(t, nil); got != "Block Edgar Markov with Warrior" {
		t.Fatalf("chose %q; want the chump", got)
	}
	if got := b.decide(t, noCmdrDamage); got != "No blocks" {
		t.Fatalf("with BlockCommanderDamage off chose %q; want the old No blocks", got)
	}
	b.cmdr = nil
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("no commander damage yet: chose %q; want No blocks", got)
	}
}

// w233: a Soldier token chumps a 10/10 at 62 life when its death sets
// off the bot's Grave Pact and Morbid Opportunist, doubled by Teysa.
func TestABlockerDeathCreditsTheBotsPayoffs(t *testing.T) {
	remove := []string{"remove"}
	pact := protocol.CardView{InstanceID: cardID(10), Name: "Grave Pact", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "each other player sacrifices a creature",
			Purpose: &protocol.PurposeView{DeathPayoff: true, Answers: &remove}}}}
	opportunist := creature(cardID(11), 0, "Morbid Opportunist", 1, 3, tapped())
	opportunist.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card",
		Purpose: &protocol.PurposeView{DeathPayoff: true, Draws: 1}}}
	teysa := creature(cardID(12), 0, "Teysa Karlov", 2, 4, tapped())
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	b := blockTable{
		life:      62,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Taurean Mauler", 10, 10)},
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Soldier", 2, 2))},
		others:    []protocol.CardView{pact, opportunist, teysa, creature(cardID(901), 1, "Grumgully", 3, 3), creature(cardID(902), 2, "Bear", 2, 2), creature(cardID(903), 3, "Bear", 2, 2)},
	}
	if got := b.decide(t, nil); got != "Block Taurean Mauler with Soldier" {
		t.Fatalf("chose %q; want the chump", got)
	}
	if got := b.decide(t, noDeathCredits); got != "No blocks" {
		t.Fatalf("with BlockDeathCredits off chose %q; want the old No blocks", got)
	}
}

// w265: Elenda's dies row, doubled by Teysa, makes her trade with a 3/3
// commander at 21.
func TestADiesRowIsDoubledByTeysa(t *testing.T) {
	teysa := creature(cardID(12), 0, "Teysa Karlov", 2, 4, tapped())
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	b := blockTable{
		life:      21,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Grumgully, the Generous", 3, 3, commander())},
		blockers: []protocol.CardView{withRow(creature(cardID(1), 0, "Elenda, the Dusk Rose", 3, 3, keywords("lifelink", "flying")),
			"A lifelink Vampire for each point of her power", true)},
		others: []protocol.CardView{teysa},
	}
	if got := b.decide(t, nil); got != "Block Grumgully, the Generous with Elenda, the Dusk Rose" {
		t.Fatalf("chose %q; want the trade", got)
	}
	if got := b.decide(t, noDeathCredits); got != "No blocks" {
		t.Fatalf("with BlockDeathCredits off chose %q; want the old No blocks", got)
	}
}

// #6791 (Dn-9027): at 53 life with ten 4/4s attacking, 13 life left is
// inside their next swing, so a spare Warrior token chumps; a creature
// card does not, and at 60 against five the token does not.
func TestSpareTokensChumpInsideTheNextAttack(t *testing.T) {
	var atks []protocol.CardView
	for i := 0; i < 10; i++ {
		atks = append(atks, asToken(creature(cardID(900+i), 1, "Vampire", 4, 4)))
	}
	b := blockTable{
		life:      53,
		attackers: atks,
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
	}
	if got := b.decide(t, nil); got != "Block Vampire with Warrior" {
		t.Fatalf("chose %q; want the chump", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockNextAttack = false }); got != "No blocks" {
		t.Fatalf("with BlockNextAttack off chose %q; want the old No blocks", got)
	}
	b.blockers = []protocol.CardView{creature(cardID(1), 0, "Grizzly Bears", 2, 2)}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("a card: chose %q; want No blocks", got)
	}
	b.blockers = []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))}
	b.attackers = atks[:5]
	b.life = 60
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("20 of 60 with 20 power attacking: chose %q; want No blocks", got)
	}
}
