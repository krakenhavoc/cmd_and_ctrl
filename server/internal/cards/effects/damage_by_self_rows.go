package effects

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// damage_by_self_rows.go: game.DamageWatch.BySelf for a row whose
// condition is one of the catalog's "this deals damage" predicates
// (trig151). Exalted Angel's "whenever this creature deals damage, you gain
// that much life" watches every damage event, so the trigger-order check
// read it as reacting to the damage any batch item deals: two pingers'
// triggers asked beside it. The registry reads the condition the way
// entry_watch_rows.go reads the entry predicates, and never clears a filter
// a card file declared.

var (
	thisDealtDamagePC              = reflect.ValueOf(ThisDealtDamage).Pointer()
	thisDealtDamageToACreaturePC   = reflect.ValueOf(ThisDealtDamageToACreature).Pointer()
	thisDealtDamageToAnOpponentPC  = reflect.ValueOf(ThisDealtDamageToAnOpponent).Pointer()
	thisDealtDamageToAPlayerPC     = reflect.ValueOf(ThisDealtDamageToAPlayer).Pointer()
	snakeUmbraDealtDamageToOpponPC = reflect.ValueOf(SnakeUmbraDealtDamageToOpponent).Pointer()
)

// DamageBySelfOf reports whether row t's condition is one of the "this
// deals damage" predicates, each of which matches only an EventDealDamage
// whose Source is the row's own object, and the row watches damage being
// dealt.
func DamageBySelfOf(t game.TriggeredAbility) bool {
	if t.AppliesTo == nil || len(t.Watches) != 1 || t.Watches[0] != game.EventDealDamage {
		return false
	}
	switch reflect.ValueOf(t.AppliesTo).Pointer() {
	case thisDealtDamagePC, thisDealtDamageToACreaturePC, thisDealtDamageToAnOpponentPC, thisDealtDamageToAPlayerPC, snakeUmbraDealtDamageToOpponPC:
		return true
	}
	return false
}

// classifyDamageBySelf declares BySelf on every triggered row of a
// definition that DamageBySelfOf finds.
func classifyDamageBySelf(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		if DamageBySelfOf(d.Triggered[i]) {
			d.Triggered[i].DamageWatch.BySelf = true
		}
	}
}

// WithDamageBySelf declares on row t that its condition matches only
// damage its own object deals (game.DamageWatch.BySelf), for a row whose
// condition is a closure the registry can't read: The Foretold Soldier's
// "whenever this creature deals damage" (trig184).
// TestDamageBySelfRowsMatchOnlyTheirOwnDamage holds every declared row
// to it. A row that also sees other objects' damage (Syr Carah's
// instants and sorceries) must not declare it.
func WithDamageBySelf(t game.TriggeredAbility) game.TriggeredAbility {
	t.DamageWatch.BySelf = true
	return t
}

// WatchingDamageOfAtLeast declares that a row watching damage being dealt
// sees only an event of at least n damage (game.DamageWatch.AtLeast,
// #10346): Dragonborn Champion's "deals 5 or more damage to a player".
// TestDamageAtLeastRowsMatchOnlyTheirAmount holds every row that declares
// it to it.
func WatchingDamageOfAtLeast(n int, t game.TriggeredAbility) game.TriggeredAbility {
	t.DamageWatch.AtLeast = n
	return t
}
