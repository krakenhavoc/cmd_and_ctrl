package effects

import "github.com/google/uuid"

// echoingDestroyAllWithTheTargetsName is the body of Echoing Calm and Echoing Ruin:
// destroy the first still-legal target and every other permanent of the same kind
// sharing its post-layer name (CR 611.2c, read as the spell resolves). A target
// that is no longer legal does nothing (CR 608.2b).
func EchoingDestroyAllWithTheTargetsName(ctx *Context, kind CardPredicate) error {
	ctx = ctx.AsGroupMember()
	target, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, id := range S82RprB17SameNameAsTarget(ctx.Game, target) {
		if c, found := ctx.Game.LookupCardForEffect(id); found && kind(ctx.Game, ctx.Controller(), c) {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		if err := (DestroyTarget{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
