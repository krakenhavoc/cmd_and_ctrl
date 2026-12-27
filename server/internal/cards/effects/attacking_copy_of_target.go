package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// AttackingCopyOfTargetAndEnergy is Satya, Aetherflux Genius's attack
// trigger (#5948): "create a tapped and attacking token that's a copy of
// [the target]. You get N {E}. At the beginning of the next end step,
// <EndStep> that token." With no target, or none still legal, it is the
// energy alone. The token attacks the defending player of the triggering
// attack (CR 506.3c, CR 508.4).
type AttackingCopyOfTargetAndEnergy struct {
	N int
	// Label and EndStep are the delayed trigger's stack copy and body,
	// handed the token.
	Label   string
	EndStep game.BodyRef
}

func (s AttackingCopyOfTargetAndEnergy) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	var copyOf, defender uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			copyOf = t.ID
			break
		}
	}
	if item.Trigger != nil {
		defender = B17DefendingPlayer(g, item.Trigger.Event)
	}
	var created []uuid.UUID
	if copyOf != uuid.Nil && defender != uuid.Nil {
		cursor := B25LastEventSeq(g)
		if err := (CreateTokenCopy{
			Controller: item.Controller,
			Copy:       copyOf,
			N:          1,
			Except: func(tok *game.Card) {
				tok.Tapped = true
				tok.AttackingTarget = defender
			},
		}).Apply(ctx); err != nil {
			return err
		}
		created = B27TokensCreatedByAfter(g, item.Controller, cursor)
	}
	if err := (GetEnergy{N: s.N}).Apply(ctx); err != nil {
		return err
	}
	if len(created) == 0 {
		return nil
	}
	return ScheduleDelayedTrigger{Label: s.Label, Cards: created, Body: s.EndStep}.Apply(ctx)
}

// footprints: the copy, then the energy (#8489). Scheduling the delayed
// trigger emits no event and changes nothing but the table of waiting
// triggers, as ScheduleForTheDeadCard's does; it is ordered on its own
// when it triggers.
func (s AttackingCopyOfTargetAndEnergy) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintCreateTokenCopyOfTarget, N: 1, TokenAttacking: true},
		{Kind: game.FootprintEnergy, N: s.N},
	}, s.N > 0 && s.Label != "" && s.EndStep.Key() != ""
}
