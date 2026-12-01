package effects

import "github.com/google/uuid"

// dealt_damage_this_game.go — the reader for the S82 game-long-damage-record
// seam (The Fallen).

// DamageEachOpponentAndPlaneswalkerItHasDamaged is "<this> deals n damage to
// each opponent and planeswalker it has dealt damage to this game": one
// simultaneous damage instance from the ability's source object to each
// opponent of the controller it has dealt damage to, and to each
// planeswalker it has dealt damage to that is still on the battlefield as
// the same object (CR 400.7), from game.DealtDamageThisGameForEffect. The
// source deals it as it last existed if it has left (CR 608.2h); an object
// of the same card that left and came back has dealt damage to nobody.
func DamageEachOpponentAndPlaneswalkerItHasDamaged(ctx *Context, n int) error {
	if n <= 0 {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	players, walkers := ctx.Game.DealtDamageThisGameForEffect(ref)
	opponents := map[uuid.UUID]bool{}
	for _, id := range ctx.Opponents() {
		opponents[id] = true
	}
	return ctx.Game.DamageInstanceForEffect(func() error {
		for _, p := range players {
			if !opponents[p] {
				continue
			}
			if err := ctx.Game.DealDamageFromObjectForEffect(ref, p, n); err != nil {
				return err
			}
		}
		for _, w := range walkers {
			if err := ctx.Game.DealDamageFromObjectForEffect(ref, w, n); err != nil {
				return err
			}
		}
		return nil
	})
}
