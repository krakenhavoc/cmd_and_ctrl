package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_piece_first_test.go — #7576: on a turn whose swing already kills
// a seat, a deferred development cast no longer takes the window's other
// casts with it, and creature tokens count Purphoros's enter damage.

func withoutConfig(edit func(*heuristic.Config)) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	edit(&cfg)
	return heuristic.NewWithConfig(cfg)
}

// The 7740207 window in small: the swing kills the seat at 5, a plain
// 4/4 is the window's best cast and waits for the second main phase, and
// a hasty Goblin beside it is cast before combat while the 4/4 can
// still be paid for after it.
func TestHasteCreatureGoesBeforeTheDeferredCast(t *testing.T) {
	ogre := devCreature(cardID(1), "Hill Giant Elder", "{4}", 4, 4)
	gob := devCreature(cardID(2), "Raging Goblin", "{R}", 1, 1, keywords("haste"))
	v := developBoard(ogre, gob)
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast Hill Giant Elder"),
		castMove(t, 0, cardID(2), "Cast Raging Goblin"),
	}
	off := withoutConfig(func(c *heuristic.Config) { c.DeferCastsKillPiece = false })
	if i, why := decideOn(t, off, v, moves...); i != 0 || !strings.Contains(why, "Hill Giant Elder waits for the second main phase") {
		t.Fatalf("switch off: chose %q (%s), want the pass that defers the 4/4", moves[i].Label, why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "adds to the kill") {
		t.Fatalf("chose %q (%s), want the hasty Goblin before combat", moves[i].Label, why)
	}

	// When the Goblin's mana is the 4/4's, nothing changes: the 4/4
	// keeps its second main phase.
	ogre.ManaCost = "{5}"
	v = developBoard(ogre, gob)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Errorf("chose %q (%s), want the pass: the Goblin would strand the deferred cast", moves[i].Label, why)
	}
}

func enterPurphoros(id string) protocol.CardView {
	p := creature(id, 0, "Purphoros, God of the Forge", 6, 5)
	p.TypeLine = "Legendary Enchantment Creature — God"
	p.Colors = []string{"R"}
	p.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}}}
	p.Restrictions = []string{"cant_attack"}
	return p
}

// Krenko's Command's two Goblins under Purphoros are 4 damage to each
// opponent: a kill at a seat on 4 with nothing that can attack.
func TestEnteringTokensCountPurphoros(t *testing.T) {
	cmd := spell(cardID(1), 0, "Krenko's Command", "{1}{R}")
	cmd.TypeLine = "Sorcery"
	cmd.Colors = []string{"R"}
	cmd.Purpose = &protocol.PurposeView{Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 1, CreatureTokenToughness: 1}
	board := append(mountains(3, 40), enterPurphoros(cardID(30)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cmd)), newSeat(1, withLife(4)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Krenko's Command")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); !strings.Contains(why, "lethal line") {
		t.Fatalf("two tokens under Purphoros into a seat at 4 is a kill: %s", why)
	}
	off := withoutConfig(func(c *heuristic.Config) { c.KillCountsEnterTokens = false })
	if _, why := decideOn(t, off, v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("KillCountsEnterTokens off: tokens are not counted: %s", why)
	}
	// At 5 the two tokens fall short.
	v.Seats[1].Life = 5
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("4 damage into 5 is no kill: %s", why)
	}
}

// The token cast is a piece of the kill, so DevelopAfterKill no longer
// keeps it for after the swing (the 7740607 window).
func TestTokenCastUnderPurphorosIsNotDeferred(t *testing.T) {
	cmd := spell(cardID(1), 0, "Krenko's Command", "{1}{R}")
	cmd.TypeLine = "Sorcery"
	cmd.Colors = []string{"R"}
	cmd.Purpose = &protocol.PurposeView{Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 1, CreatureTokenToughness: 1}
	v := developBoard(cmd)
	v.Battlefield.Cards = append(v.Battlefield.Cards, enterPurphoros(cardID(30)))
	v.Battlefield.Count = len(v.Battlefield.Cards)
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Krenko's Command")}
	off := withoutConfig(func(c *heuristic.Config) { c.KillCountsEnterTokens = false })
	if _, why := decideOn(t, off, v, moves...); !strings.Contains(why, "second main phase") {
		t.Fatalf("switch off: want the deferral, got %s", why)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %q (%s), want Krenko's Command before combat", moves[i].Label, why)
	}
}

func TestKillPieceSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	d, b := heuristic.DefaultConfig(), heuristic.BaselineConfig()
	if !d.DeferCastsKillPiece || !d.KillCountsEnterTokens {
		t.Error("DefaultConfig should turn both #7576 switches on")
	}
	if b.DeferCastsKillPiece || b.KillCountsEnterTokens {
		t.Error("BaselineConfig should leave both #7576 switches off")
	}
}
