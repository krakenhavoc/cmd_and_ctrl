package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// damage_instead.go — "If damage would be dealt to X, <do something>
// instead" (S82): Dralnu, Lich Lord's "sacrifice that many permanents
// instead", Nefarious Lich's "exile that many cards from your graveyard
// instead". A CR 614.1a replacement, not a prevention effect (CR 615.1a):
// the damage is never dealt, "damage can't be prevented" does not stop
// it, and nothing is announced as prevented (CR 615.13). The replacing
// event is the registered body `Then`, owed with the whole amount the
// event carried ("that many") through the queue a prevention static's
// follow-up uses (game.ReplacementEffect.ThenInstead), once per
// recipient within one damage instance — several sources dealing damage
// to Dralnu at once are one sacrifice of the total — as the instance
// ends, before state-based actions. The body reads "that many" from its
// params' Amount (or ThatDamage).

// ReplaceDamageDealtTo is "If damage would be dealt to <p.To>, <p.Then>
// instead". p.Then is required; p.Damage, p.While and p.From narrow it as
// they narrow a prevention static.
func ReplaceDamageDealtTo(p PreventionStatic) game.ReplacementEffect {
	if p.Then.Key() == "" {
		panic("effects: ReplaceDamageDealtTo without a Then: the Then is what replaces the damage")
	}
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDealDamage},
		// CR 615.1a: "instead" with no "prevent" — not a prevention
		// effect, so CR 615.12 does not stop it.
		Prevention:  false,
		ThenInstead: true,
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			return src != nil && p.applies(ev, g, src)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Then:       p.Then,
		ThenPer:    game.ThenPerRecipient,
		Label:      p.Label,
		RowLabel:   p.rowLabel(),
	}
}
