package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8680.go — a triggered closure from #8680 (the data124
// audit) as a Do step that declares its footprint.

// DamageTheCasterEqualToItsPower is "this creature deals damage equal to its
// power to that player", the player who cast the triggering spell (Gleeful
// Arsonist). "Its power" is read as the item resolves (CR 608.2h), and the
// damage names the source object, so a returned source is a new object
// whose power is not the one read (CR 400.7). A source that has left deals
// damage equal to its last-known power (PermanentForEffect); a power of zero
// or less deals none.
//
// Its footprint is game.FootprintDamageCaster with AmountFromSourcePower:
// the check reads the source's power through the layers, so a pump or a
// counter on the source in the same batch still asks, and the check refuses
// an item whose source has left.
type DamageTheCasterEqualToItsPower struct{}

func (DamageTheCasterEqualToItsPower) Apply(ctx *Context) error {
	caster := ctx.Trigger().Event.Actor
	ref, ok := ctx.SourceRef()
	if !ok || caster == uuid.Nil {
		return nil
	}
	source, ok := ctx.SourcePermanent()
	if !ok || source.Power <= 0 {
		return nil
	}
	return DealDamage{SourceObject: &ref, Target: caster, Amount: source.Power}.Apply(ctx)
}

func (DamageTheCasterEqualToItsPower) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageCaster, AmountFromSourcePower: true}, true
}
