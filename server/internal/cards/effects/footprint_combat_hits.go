package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_combat_hits.go — the bodies of "whenever this creature deals
// combat damage to a player" abilities that act on the board or on life
// totals, as Do steps that declare their footprints (#8742). Each does
// what the closure it replaces did; game/combat_hit_footprints.go says what
// each declares.

// CounterOnTheDamager is "put N <kind> counters on that creature", for the
// creature that dealt the triggering damage: nothing once it has left the
// battlefield (CR 400.7). Cazur, Ruthless Stalker.
type CounterOnTheDamager struct {
	Kind string
	N    int
}

func (s CounterOnTheDamager) Apply(ctx *Context) error {
	id := ctx.Item.Trigger.Event.Source
	if !OnBattlefield(ctx.Game, id) {
		return nil
	}
	return AddCounter{Target: id, Kind: s.Kind, N: s.N}.Apply(ctx)
}

func (s CounterOnTheDamager) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnDamager, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}

// ThatMuchToEachOtherOpponent is "it deals that much damage to each other
// opponent" (Hydra Omnivore): ThatMuchToEachOpponentButTheOneHit as a step.
type ThatMuchToEachOtherOpponent struct{}

func (ThatMuchToEachOtherOpponent) Apply(ctx *Context) error {
	return ThatMuchToEachOpponentButTheOneHit(ctx.Game, ctx.Item)
}

func (ThatMuchToEachOtherOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageOtherOpponents}, true
}

// TheDamagedPlayerLosesHalfTheirLife is "that player loses half their life,
// rounded up" (Shredder, Shadow Master), for the player the triggering
// damage was dealt to: TriggeringTargetLosesHalfTheirLife as a step.
type TheDamagedPlayerLosesHalfTheirLife struct{}

func (TheDamagedPlayerLosesHalfTheirLife) Apply(ctx *Context) error {
	return TriggeringTargetLosesHalfTheirLife(ctx.Game, ctx.Item)
}

func (TheDamagedPlayerLosesHalfTheirLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamagedPlayerLosesHalfLife}, true
}

// GainControlOfTheDamagedPlayersArtifacts is "gain control of all artifacts
// that player controls" (Hellkite Tyrant): every artifact the player the
// triggering damage was dealt to controls as the ability resolves (CR
// 611.2c), for no stated duration.
type GainControlOfTheDamagedPlayersArtifacts struct {
	Label string
}

func (s GainControlOfTheDamagedPlayersArtifacts) Apply(ctx *Context) error {
	victim := ctx.Item.Trigger.Event.Target
	for _, id := range PermanentsControlledByMatching(ctx.Game, victim, Artifact()) {
		if err := (GainControl{
			Target:     id,
			Controller: ctx.Item.Controller,
			Duration:   game.IndefiniteDuration(),
			Label:      s.Label,
		}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

func (GainControlOfTheDamagedPlayersArtifacts) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintGainControlOfDamagedPlayersArtifacts}, true
}

// RemoveHitCounterDrawAndTreasures is "remove a hit counter from a card
// that player owns in exile. If you do, draw a card and create two Treasure
// tokens" (Mari, the Killing Quill): B24RemoveHitCounterDrawAndTreasures as
// a step. Its footprint is the counter coming off, then the draw and the
// tokens, declared as if they happen: the check describes the first only
// while there is a counter to remove.
type RemoveHitCounterDrawAndTreasures struct{}

func (RemoveHitCounterDrawAndTreasures) Apply(ctx *Context) error {
	return B24RemoveHitCounterDrawAndTreasures(ctx.Game, ctx.Item, ctx.Item.Trigger.Event.Target)
}

func (RemoveHitCounterDrawAndTreasures) footprints() ([]game.FootprintStep, bool) {
	out := []game.FootprintStep{{Kind: game.FootprintRemoveCounterFromDamagedPlayersExile, N: 1, Counter: "hit"}}
	for _, step := range []Applier{DrawCards{N: 1}, CreateToken{Template: TreasureToken(), N: 2}} {
		more, ok := StepFootprints(step)
		if !ok {
			return nil, false
		}
		out = append(out, more...)
	}
	return out, true
}
