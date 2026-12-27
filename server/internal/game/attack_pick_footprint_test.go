package game

import (
	"testing"

	"github.com/google/uuid"
)

// attack_pick_footprint_test.go — #9067: what can change the choice of
// what an entering token attacks (CR 508.4), made as the item resolves.
func TestWhatAnAttackPickConflictsWith(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	walker := pushBattlefieldForTest(g, opp, "Walker", "Legendary Planeswalker — Test", "")
	card := func(id uuid.UUID) *StackItem { return &StackItem{ID: uuid.New(), Controller: me, SourceCardID: id} }
	probe := pushBattlefieldForTest(g, me, "Probe", "Creature — Bear", "")
	g.WithWriteLock(func() {
		c := findBattlefieldCard(g, probe)
		c.Power, c.Toughness = 2, 2
	})
	entry := func(typeLine string) func(*triggerAccess) {
		return func(a *triggerAccess) {
			a.emit(EventETB)
			a.entries = append(a.entries, footprintEntry{controller: opp, typeLine: typeLine})
		}
	}
	for _, tc := range []struct {
		name  string
		other func(a *triggerAccess)
		want  bool
	}{
		{"nothing", func(*triggerAccess) {}, false},
		{"a creature token", entry("Token Creature — Bear"), false},
		{"an unknown card entering", entry(""), true},
		{"a planeswalker entering", entry("Legendary Planeswalker — Test"), true},
		{"a battle entering", entry("Battle — Siege"), true},
		{"damage to a planeswalker it could attack", func(a *triggerAccess) { a.writes[walker] = true }, true},
		{"a card drawn", func(a *triggerAccess) { a.draws[me] = 1 }, true},
		{"a card shown", func(a *triggerAccess) { a.steps = []FootprintStep{{Kind: FootprintScry, N: 1}} }, true},
		{"another player's may", func(a *triggerAccess) { a.optional, a.chooser = true, opp }, true},
		{"my own may", func(a *triggerAccess) { a.optional, a.chooser = true, me }, false},
		{"another player deciding whether to pay", func(a *triggerAccess) { a.steps = []FootprintStep{{Kind: FootprintWardTax}} }, true},
		{"an opponent who could lose", func(a *triggerAccess) { a.life[opp] = lifeDown }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g.WithWriteLock(func() {
				pick, ok := g.triggerAccessForStepsLocked(card(probe), FootprintStep{Kind: FootprintCreateTokenCopyOfTarget, N: 1, TokenAttacking: true}, probe)
				if !ok || !pick.attackPick || !pick.reads[walker] {
					t.Fatalf("the copy is described %v, picks %v and reads the planeswalker %v; want all three", ok, pick.attackPick, pick.reads[walker])
				}
				a := newTriggerAccess(me)
				tc.other(&a)
				eliminable := map[uuid.UUID]bool{opp: a.life[opp] != 0}
				w := g.accessesConflictLocked(&a, &pick, eliminable, func() layerStatics { return g.layerStaticsLocked() })
				if (w.reason != "") != tc.want {
					t.Errorf("conflict %q, want one: %v", w.reason, tc.want)
				}
			})
		})
	}
}

// triggerAccessForStepsLocked is one step's access for an item with one
// card target.
func (g *Game) triggerAccessForStepsLocked(t *StackItem, s FootprintStep, target uuid.UUID) (triggerAccess, bool) {
	a := newTriggerAccess(t.Controller)
	ok := g.addFootprintStepLocked(&a, t, s, []uuid.UUID{target})
	return a, ok
}
