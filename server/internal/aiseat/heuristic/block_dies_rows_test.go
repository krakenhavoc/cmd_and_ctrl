package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_dies_rows_test.go is Config.BlockLossPaysBack and
// Config.BlockKillPaysBack (block_dies_rows.go, #7141), on boards cut
// down from the judged windows its comment names.

func lossFlat(c *heuristic.Config) { c.BlockLossPaysBack = false }
func killFlat(c *heuristic.Config) { c.BlockKillPaysBack = false }

// diesPaying is c with a dies row that declares p.
func diesPaying(c protocol.CardView, p protocol.PurposeView) protocol.CardView {
	p.Fires = "self_dies"
	c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "When this creature dies", Dies: true, Purpose: &p})
	return c
}

func wantBlock(t *testing.T, b blockTable, off func(*heuristic.Config), on, was string) {
	t.Helper()
	if got := b.decide(t, nil); got != on {
		t.Errorf("chose %q, want %q", got, on)
	}
	if got := b.decide(t, off); got != was {
		t.Errorf("switch off: chose %q, want the old %q", got, was)
	}
}

func TestABlockerThatLeavesTokensTrades(t *testing.T) {
	titan := []protocol.CardView{creature(cardID(900), 1, "Sun Titan", 6, 6)}
	wurm := creature(cardID(1), 0, "Wurmcoil Engine", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"deathtouch", "lifelink"} })
	b := blockTable{life: 29, attackers: titan, blockers: []protocol.CardView{
		diesPaying(wurm, protocol.PurposeView{Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 3, CreatureTokenToughness: 3})}}
	tokensFlat := func(c *heuristic.Config) { c.BlockOwnDeathTokens = false }
	wantBlock(t, b, tokensFlat, "Block Sun Titan with Wurmcoil Engine", "No blocks")
	// A dies row that says nothing of what it makes still pays a card.
	b.blockers = []protocol.CardView{diesPaying(wurm, protocol.PurposeView{})}
	wantBlock(t, b, lossFlat, "No blocks", "No blocks")
}

func TestABlockerThatComesBackTrades(t *testing.T) {
	curiosity := creature(cardID(1), 0, "Enduring Curiosity", 4, 3)
	curiosity.ManaCost = "{2}{U}{U}"
	curiosity.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card"}}
	back := diesPaying(curiosity, protocol.PurposeView{ReturnsSource: "noncreature"})
	b := blockTable{life: 27, blockers: []protocol.CardView{back},
		attackers: []protocol.CardView{asToken(creature(cardID(900), 1, "Elemental", 4, 4))}}
	wantBlock(t, b, lossFlat, "Block Elemental with Enduring Curiosity", "No blocks")
	// A token of it is gone for good, and so is one with no such row.
	plain := curiosity
	for _, blk := range []protocol.CardView{plain, diesPaying(curiosity, protocol.PurposeView{})} {
		b.blockers = []protocol.CardView{blk}
		wantBlock(t, b, lossFlat, "No blocks", "No blocks")
	}
}

func TestABlockerThatWorksFromTheGraveyardTrades(t *testing.T) {
	brawn := creature(cardID(1), 0, "Brawn", 3, 3, func(c *protocol.CardView) { c.Abilities = []string{"trample"} })
	brawn.ManaCost = "{3}{G}"
	brawn.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "While this is in your graveyard"}}
	brawn.Purpose = &protocol.PurposeView{GraveyardTeamWith: "forest"}
	hydra := creature(cardID(900), 1, "Steelbane Hydra", 3, 3)
	hydra.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Enters with counters"}, {Kind: "activated", Label: "Destroy target artifact"}}
	land := func(owner int, kind string) protocol.CardView {
		return protocol.CardView{InstanceID: cardID(50), Name: kind, Owner: seatID(owner).String(), Controller: seatID(owner).String(),
			TypeLine: "Basic Land — " + kind, KnownByYou: true}
	}
	b := blockTable{life: 38, attackers: []protocol.CardView{hydra}, blockers: []protocol.CardView{brawn}, others: []protocol.CardView{land(0, "Forest")}}
	wantBlock(t, b, lossFlat, "Block Steelbane Hydra with Brawn", "No blocks")
	// Without a Forest of the bot's own the clause does nothing.
	for _, l := range []protocol.CardView{land(0, "Swamp"), land(1, "Forest")} {
		b.others = []protocol.CardView{l}
		wantBlock(t, b, lossFlat, "No blocks", "No blocks")
	}
}

func TestAKillThatPaysACardAndATokenIsNotPreferred(t *testing.T) {
	flier := func(c *protocol.CardView) { c.Abilities = []string{"flying"} }
	board := func(p protocol.PurposeView) blockTable {
		clav := diesPaying(creature(cardID(900), 1, "Clavileño", 3, 3), p)
		return blockTable{life: 9,
			attackers: []protocol.CardView{clav, creature(cardID(901), 1, "Kinjalli's Sunwing", 2, 3, flier)},
			blockers:  []protocol.CardView{creature(cardID(1), 0, "Aurelia", 7, 7, flier)}}
	}
	wantBlock(t, board(protocol.PurposeView{Draws: 3}), killFlat,
		"Block Kinjalli's Sunwing with Aurelia", "Block Clavileño with Aurelia")
	// A row that pays one card costs the kill one card, as before.
	wantBlock(t, board(protocol.PurposeView{Draws: 1}), killFlat, "Block Clavileño with Aurelia", "Block Clavileño with Aurelia")
}

func TestAKillWhoseDeathBurnsTheBotIsNotTaken(t *testing.T) {
	rex := diesPaying(creature(cardID(900), 1, "Flaming Tyrannosaurus", 7, 7), protocol.PurposeView{DamageEachOpponentPower: true})
	rex.DamageMarked = 4
	mine := []protocol.CardView{creature(cardID(1), 0, "Bello", 3, 3), asToken(creature(cardID(2), 0, "Thopter", 1, 1))}
	b := blockTable{life: 8, attackers: []protocol.CardView{rex}, blockers: mine}
	wantBlock(t, b, killFlat, "Block Flaming Tyrannosaurus with Thopter", "Block Flaming Tyrannosaurus with Bello")
	// At 40 the seven damage is cheaper than the 7/7.
	b.life = 40
	wantBlock(t, b, killFlat, "Block Flaming Tyrannosaurus with Bello", "Block Flaming Tyrannosaurus with Bello")
}
