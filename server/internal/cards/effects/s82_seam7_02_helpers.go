package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_02_helpers.go — shapes the playtest and Secret Lair planes of
// GAP7 batches f197–f200 (seam S7-02, #6479) share. Append-only.

// PutCounterOnEachMatching is "put a <kind> counter on each <permanent
// matching>" as one instruction: the set is read once, as it resolves
// (CR 608.2h), and every object in it gets N counters of the kind.
type PutCounterOnEachMatching struct {
	Match CardPredicate
	Kind  string
	N     int
}

func (p PutCounterOnEachMatching) Apply(ctx *Context) error {
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, p.Match) {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		if !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (AddCounter{Target: id, Kind: p.Kind, N: p.N}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// TriggeringPlayerCreates is "that player creates <token>" in a trigger
// whose event's actor is the player (an upkeep's active player, a spell's
// caster): the ability is the source's controller's, the token the
// actor's.
func TriggeringPlayerCreates(tmpl game.Card, n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return CreateToken{Controller: TriggeringActor(item), Template: tmpl, N: n}.Apply(NewContext(g, item))
	}
}

// UpToNCardsInYourGraveyard is "up to N target <cards> in your graveyard":
// TargetCardInGraveyard with zero to N picks.
func UpToNCardsInYourGraveyard(label string, n int, preds ...CardPredicate) *game.TargetSpec {
	spec := TargetCardInGraveyard(label, preds...)
	spec.Min, spec.Max = 0, n
	return spec
}
