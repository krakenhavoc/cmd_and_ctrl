package game

import (
	"testing"

	"github.com/google/uuid"
)

// #10406 (trig204's audit, seed 204000 turns 14–15): 28 prompts said
// "Something in play could change how these triggers resolve." The board
// held Summon: Yojimbo's "until your next turn, creatures can't attack you
// unless their controller pays {2} for each of those creatures", a game
// record with one ModAttackTax. A tax on attacking or blocking is priced
// only as attackers or blockers are declared, so it leaves the board
// readable; whatever stays opaque names its source.
func TestAttackAndBlockTaxRecordsLeaveTheBoardReadable10406(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	for name, m := range map[string]Mod{
		"Summon: Yojimbo's tax":   AttackTaxMod(me.ID, "{2}"),
		"War Tax's any-defender":  AttackTaxMod(uuid.Nil, "{1}"),
		"Sivitri's life tax":      {Kind: ModAttackTaxLife, Player: me.ID, Amount: 2},
		"War Cadence's block tax": {Kind: ModBlockTaxThisTurn, Amount: 2},
	} {
		g.ScopedEffects = []ScopedEffect{{Scope: ScopeGame, Mods: []Mod{m}, SourceName: "Summon: Yojimbo"}}
		g.mu.Lock()
		card, opaque := g.triggerOrderBoardOpaqueLocked(nil)
		g.mu.Unlock()
		if opaque {
			t.Errorf("%s: the board is opaque (%q)", name, card)
		}
	}
}

func TestAnOpaqueRecordNamesItsSource10406(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	src := pushBattlefieldForTest(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", "")
	charged := []Mod{{Kind: ModPreventDamage, Player: me.ID, Amount: 3}}
	for _, c := range []struct {
		name string
		se   ScopedEffect
		want string
	}{
		{"the source on the battlefield", ScopedEffect{Scope: ScopeGame, Mods: charged, Source: ObjectRef{ID: src}, SourceName: "stale"}, "Zinnia"},
		{"the source gone: its name", ScopedEffect{Scope: ScopeGame, Mods: charged, Source: ObjectRef{ID: uuid.New()}, SourceName: "Holy Day"}, "Holy Day"},
		{"no name: the label's start", ScopedEffect{Scope: ScopeGame, Mods: charged, Label: "Holy Day — prevent the next 3 damage"}, "Holy Day"},
		{"nothing to name", ScopedEffect{Scope: ScopeGame, Mods: charged}, ""},
	} {
		g.ScopedEffects = []ScopedEffect{c.se}
		g.mu.Lock()
		card, opaque := g.triggerOrderBoardOpaqueLocked(nil)
		g.mu.Unlock()
		if !opaque || card != c.want {
			t.Errorf("%s: (%q, %v), want (%q, true)", c.name, card, opaque, c.want)
		}
	}
	g.ScopedEffects = nil
	me.Statics = []PlayerStatic{{Keyword: "shroud", Source: src, Label: "Zinnia — shroud"}}
	g.mu.Lock()
	card, opaque := g.triggerOrderBoardOpaqueLocked(nil)
	g.mu.Unlock()
	if !opaque || card != "Zinnia" {
		t.Errorf("a player static: (%q, %v), want (\"Zinnia\", true)", card, opaque)
	}
	w := triggerOrderWhy{reason: TriggerOrderReasonBoardOpaque, card: "a face-down permanent"}
	g.mu.Lock()
	got := g.triggerOrderSentenceLocked(w, me.ID)
	g.mu.Unlock()
	if want := "A face-down permanent could change how these triggers resolve."; got != want {
		t.Errorf("sentence %q, want %q", got, want)
	}
}
