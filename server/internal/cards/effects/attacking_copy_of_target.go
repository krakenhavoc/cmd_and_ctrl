package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// AttackingCopyOfTargetAndEnergy is Satya, Aetherflux Genius's attack
// trigger (#5948): "create a tapped and attacking token that's a copy of
// [the target]. You get N {E}. At the beginning of the next end step, …
// that token." With no target, or none still legal, it is the energy
// alone. The card doesn't say what the token attacks, so its controller
// chooses as it resolves (CR 508.4, #9067), offered what the triggering
// creature attacks first; with nothing to attack the token is made and
// attacks nothing (CR 508.4a).
type AttackingCopyOfTargetAndEnergy struct {
	N int
	// Name is the card's name, for the question.
	Name string
	// Then is the rest once the token is made, an AttackingCopyThenEnergy.
	Then game.TailRef
}

// AttackingCopyThenEnergy registers the rest of an
// AttackingCopyOfTargetAndEnergy under `key`, an on-disk identity (never
// renamed, never reused): the energy, then the delayed trigger, labelled
// `label` with the body `endStep`, handed the token. Call it once, from a
// package-level var.
func AttackingCopyThenEnergy(key, label string, endStep game.BodyRef) game.TailRef {
	return AttackingTokensThen(key, func(ctx *Context, created []uuid.UUID, tail game.KeyedTail) error {
		if item := tail.Asked.StackItem(); item != nil {
			ctx = NewContext(ctx.Game, item)
		}
		if err := (GetEnergy{N: tail.N}).Apply(ctx); err != nil {
			return err
		}
		if len(created) == 0 {
			return nil
		}
		return ScheduleDelayedTrigger{Label: label, Cards: created, Body: endStep}.Apply(ctx)
	})
}

func (s AttackingCopyOfTargetAndEnergy) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		tmpl, ok := TokenCopyTemplate(ctx.Game, t.ID)
		if !ok {
			break
		}
		return CreateTokensAttackingYourChoice{
			Template: tmpl,
			Copy:     true,
			N:        1,
			Tapped:   true,
			Prefer:   TriggerAttackTarget(ctx.Item),
			Label:    s.Name,
			Tail:     WithN(ctx.ItemTail(s.Then), s.N),
		}.Apply(ctx)
	}
	return GetEnergy{N: s.N}.Apply(ctx)
}

// footprints: the copy, then the energy (#8489). Scheduling the delayed
// trigger emits no event and changes nothing but the table of waiting
// triggers, as ScheduleForTheDeadCard's does; it is ordered on its own
// when it triggers. The choice of what the token attacks is part of the
// copy's step (#9067).
func (s AttackingCopyOfTargetAndEnergy) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintCreateTokenCopyOfTarget, N: 1, TokenAttacking: true},
		{Kind: game.FootprintEnergy, N: s.N},
	}, s.N > 0 && s.Name != "" && s.Then.Key() != ""
}
