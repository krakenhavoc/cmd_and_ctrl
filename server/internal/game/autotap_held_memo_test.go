package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_memo_test.go: the held-card judge (#6857) gathers its
// solves' sources through a ManaSourceMemo (#6736), one walk of the board
// per payment instead of one per solve. The answers are the walks'.

// heldMemoBoard is a mixed board: basics of three colours, a painful
// Talisman, an any-colour rock, a Treasure, and a hand of held cards with
// one, two and hybrid pips and a land to play.
func heldMemoBoard(t *testing.T) (*Game, *Player, []uuid.UUID) {
	t.Helper()
	g, p := heldTable(t)
	var ids []uuid.UUID
	for i := range 3 {
		ids = append(ids,
			pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", ""),
			pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", ""))
		if i < 2 {
			ids = append(ids, pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", ""))
		}
	}
	ids = append(ids,
		pushBattlefieldForTest(g, p.ID, "Talisman of Indulgence", "Artifact", testHeldTalisman),
		pushBattlefieldForTest(g, p.ID, "Arcane Signet", "Artifact", testHeldSignet))
	pushHandSpell(p, "Terminate", "Instant", "{B}{R}")
	pushHandSpell(p, "Seal of Cleansing", "Enchantment", "{1}{W}")
	pushHandSpell(p, "Boros Reckoner", "Creature — Minotaur Wizard", "{R/W}{R/W}{R/W}")
	pushHandSpell(p, "Cultivate", "Sorcery", "{2}{G}")
	return g, p, ids
}

// Every held card's answer, for the payment leaving out every single
// source and every pair of sources, is the same through the memo as
// through a fresh walk per solve; and the memo walks once per key.
func TestHeldJudgeThroughTheMemoAnswersAsTheWalks(t *testing.T) {
	g, p, ids := heldMemoBoard(t)
	g.WithWriteLock(func() {
		held := heldCardsFor(g, p.ID, uuid.Nil)
		if len(held) != 4 {
			t.Fatalf("fixture: %d held cards, want 4", len(held))
		}
		lands := landDropColors(g, p.ID)
		var outs []map[uuid.UUID]bool
		outs = append(outs, map[uuid.UUID]bool{})
		for i, a := range ids {
			outs = append(outs, map[uuid.UUID]bool{a: true})
			for _, b := range ids[i+1:] {
				outs = append(outs, map[uuid.UUID]bool{a: true, b: true})
			}
		}
		memo := NewManaSourceMemo(g)
		payableSome, unpayableSome := false, false
		for _, out := range outs {
			walk := &heldJudge{g: g, controller: p.ID, held: held, lands: lands}
			via := &heldJudge{g: g, controller: p.ID, held: held, lands: lands, sources: memo}
			for k, h := range held {
				want, got := walk.payable(h, out), via.payable(h, out)
				if got != want {
					t.Errorf("held card %d with %d sources out: through the memo %v, walking %v", k, len(out), got, want)
				}
				payableSome = payableSome || want
				unpayableSome = unpayableSome || !want
			}
		}
		if !payableSome || !unpayableSome {
			t.Fatalf("fixture: the comparison never saw both answers (payable %v, unpayable %v)", payableSome, unpayableSome)
		}
		if memo.Gathers > 2 || memo.Hits == 0 {
			t.Errorf("memo walked %d times and answered %d, want at most 2 walks (ordinary and costed)", memo.Gathers, memo.Hits)
		}
	})
}
