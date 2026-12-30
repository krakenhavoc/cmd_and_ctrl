package effects

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// any_player_activation.go — "Any player may activate this ability."
// ADR 0106 §1, #1793. The engine half is game/any_player_activation.go.
//
// A card file writes one bit on the row:
//
//	Activated: []ActivatedAbility{{
//	    Label:     "{3}: Xantcha's controller loses 2 life and you draw a card. Any player may activate this ability.",
//	    Cost:      game.AbilityCost{Mana: "{3}"},
//	    AnyPlayer: true,
//	    Purpose:   game.Purpose{Draws: 1, ControllerLosesLife: 2},
//	    Effect:    ...,
//	}},
//
// and writes its effect with the activator as "you" (CR 109.5):
// ctx.Controller is the player who activated it, and
// ctx.SourcePermanent().Controller is "this permanent's controller".
//
// Purpose is optional and is for the bot alone (owner decision 2). On
// an any-player row, set it only when the printed effect plainly helps
// a player who does not control the permanent: a row without one is
// never chosen by a bot reaching across the table, and the bot prices
// another player's row by its Draws and ControllerLosesLife alone.

// checkGrantorOnlyIsGranted refuses GrantorOnly on a card's OWN row
// (ADR 0106 §1 amendment 2026-10-09, #1947): the row's only activator is
// the "you" of the effect that gave it, and a printed row was given by
// nobody, so the flag would open it to no one.
func checkGrantorOnlyIsGranted(name string, i int, ab ActivatedAbility) {
	if ab.GrantorOnly {
		panic(fmt.Sprintf("effects.Register: %q ability %d is GrantorOnly outside an ability grant — only a granted row has a grantor (ADR 0106 §1)", name, i))
	}
}

// checkAnyPlayerAbility is ADR 0106 §1 decision 1's registration guard.
// Each failure is a card file that is wrong in a way no game would show
// until somebody tried it:
//
//   - A {T}, loyalty, crew, sacrifice-this or exert component on an any-player
//     row. No printed card has one, and who may tap or sacrifice
//     another player's permanent is a rule nobody has tested.
//   - A zone other than the battlefield or the stack. MayActivate keeps
//     the CR 108.4a owner rule in every other zone, so the permission
//     would be silently ignored there. The stack is allowed since #1865
//     (ADR 0106 §1 amendment 2026-10-16): a spell has a controller
//     (CR 112.2), and Lightning Storm is any-player.
//
// What the row's Purpose may say is checkActivatedPurpose's (purpose.go):
// ControllerLosesLife here is the controller's life, not the activator's.
func CheckAnyPlayerAbility(name, where string, ab ActivatedAbility) {
	named := 0
	for _, b := range []bool{ab.AnyPlayer, ab.OpponentsOnly, ab.OwnerOnly, ab.GrantorOnly, ab.DefendingPlayerOnly, ab.EnchantedControllerOnly} {
		if b {
			named++
		}
	}
	if named == 0 {
		return
	}
	switch {
	case named > 1:
		panic(fmt.Sprintf("effects.Register: %q %s names more than one of AnyPlayer, OpponentsOnly, OwnerOnly, GrantorOnly and DefendingPlayerOnly (ADR 0106 §1)", name, where))
	case (ab.OpponentsOnly || ab.GrantorOnly || ab.DefendingPlayerOnly || ab.EnchantedControllerOnly) && ab.Purpose != (game.Purpose{Answers: ab.Purpose.Answers}):
		// ADR 0142: Answers alone is allowed — smart autopass reads it
		// for whoever may activate the row.
		panic(fmt.Sprintf("effects.Register: %q %s declares a Purpose on an opponents-only or grantor-only row; the bot never reads one there (ADR 0106 §1 amendments 2026-10-07 and 2026-10-09)", name, where))
	case ab.Cost.Tap:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability with a {T} cost — not modelled (ADR 0106 §1)", name, where))
	case ab.Cost.Loyalty != nil:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player loyalty ability — not modelled (ADR 0106 §1)", name, where))
	case ab.Cost.Crew > 0:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player crew ability — not modelled (ADR 0106 §1)", name, where))
	case ab.Cost.Saddle > 0:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player saddle ability — not modelled (ADR 0106 §1)", name, where))
	case ab.Cost.TapPower > 0:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player tap-creatures-with-total-power ability — not modelled (ADR 0106 §1)", name, where))
	case ab.Cost.SacrificeSelf:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability that sacrifices its source — not modelled (ADR 0106 §1)", name, where))
	case ab.Cost.Exert:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability that exerts its source — not modelled (ADR 0106 §1, ADR 0130 §4)", name, where))
	}
	for _, z := range ab.Zones {
		if z != game.ZoneBattlefield && z != game.ZoneStack {
			panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability that functions from the %s — only the battlefield and the stack are modelled (ADR 0106 §1)",
				name, where, z))
		}
	}
}

// checkAnyPlayerManaAbility is checkAnyPlayerAbility for a MANA ability
// (ADR 0106 §1 amendment 2026-10-16, #1864): the same refusals, for the
// same reason. Who may tap, sacrifice, exert or put a counter on another
// player's permanent is a rule no printed any-player mana ability needs,
// and a hand ability's CR 108.4a owner rule would silently ignore the
// permission.
func CheckAnyPlayerManaAbility(name string, i int, ma ManaAbility) {
	if !ma.AnyPlayer {
		return
	}
	where := fmt.Sprintf("mana ability %d", i)
	switch {
	case ma.Cost.Tap:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability with a {T} cost — not modelled (ADR 0106 §1)", name, where))
	case ma.Cost.Sacrifice:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability that sacrifices its source — not modelled (ADR 0106 §1)", name, where))
	case ma.Cost.Exert:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability that exerts its source — not modelled (ADR 0106 §1)", name, where))
	case ma.Cost.AddCounter != nil:
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability that puts a counter on its source — not modelled (ADR 0106 §1)", name, where))
	case ma.Cost.ExileSelf || slices.ContainsFunc(ma.Zones, func(z game.ZoneKind) bool { return z != game.ZoneBattlefield }):
		panic(fmt.Sprintf("effects.Register: %q %s is an any-player ability off the battlefield — only the battlefield is modelled (ADR 0106 §1)", name, where))
	}
}
