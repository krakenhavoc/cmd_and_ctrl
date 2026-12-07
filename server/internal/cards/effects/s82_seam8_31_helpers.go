package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_31_helpers.go — shared pieces of the S8-31 one-offs (costs and
// special actions, #6479).

// Seam831CounterOnCreatureThatDealtYouDamage is "Whenever a creature deals
// damage to you, put a <kind> counter on it." (Snow Mercy's globe counter),
// pinned to the object that dealt the damage (CR 400.7): a creature that has
// since left or come back gets no counter.
func Seam831CounterOnCreatureThatDealtYouDamage(label, kind string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventDealDamage},
		AppliesTo: OldD039CreatureDealtDamageToYou,
		Key:       label,
		Build:     BuildPinnedToEventSource(label),
		Effect: func(g *game.Game, item *game.StackItem) error {
			ref := item.Params.Object
			if ref.ID == uuid.Nil {
				return nil
			}
			c, ok := BattlefieldCardForEffect(g, ref.ID)
			if !ok || c.ObjectEpoch != ref.Epoch {
				return nil
			}
			return AddCounter{Target: ref.ID, Kind: kind, N: 1}.Apply(NewContext(g, item))
		},
	}
}

// Seam831TapAllCreaturesWithCounter taps every creature with a counter of
// the given kind on it, any controller's.
func Seam831TapAllCreaturesWithCounter(kind string) func(*game.Game, *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		var ids []uuid.UUID
		for _, c := range MatchingBattlefield(ctx, Creature()) {
			if c.Counters[kind] > 0 {
				ids = append(ids, c.InstanceID)
			}
		}
		return TapEach(ctx, ids)
	}
}
