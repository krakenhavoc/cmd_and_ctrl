package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f088_helpers.go — shared pieces for GAP7 batch f088, the Sarevok and
// Lulu cards (S82, #6479).

// SarevokPump is the body of the Usurpers' combat trigger: the target creature
// you control gets +X/+0 until end of turn, where X is the number of cards of
// the given types in your graveyard, read once as the ability resolves, and
// gains `keyword` first when it is not empty. A target that has become illegal
// by resolution makes the ability do nothing (CR 608.2b).
func SarevokPump(label, keyword string, cardTypes ...string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		if keyword != "" {
			if err := (GrantKeywordUntilEOT{Target: id, Keywords: []string{keyword}, Label: label}).Apply(ctx); err != nil {
				return err
			}
		}
		x := 0
		if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Graveyard != nil {
			for _, c := range p.Graveyard.Cards {
				for _, t := range cardTypes {
					if c.HasCardType(t) {
						x++
						break
					}
				}
			}
		}
		return BoostUntilEOT{Target: id, Power: x, Label: label}.Apply(ctx)
	}
}

// FlyingAttackersStillThere are the creatures WheneverYouAttackWithOtherFlyers
// filed as "those creatures" that are still the same object on the battlefield
// as the ability resolves (CR 400.7).
func FlyingAttackersStillThere(g *game.Game, item *game.StackItem) []uuid.UUID {
	var out []uuid.UUID
	for _, o := range item.Params.Objects {
		if c, ok := g.LookupCardForEffect(o.ID); ok && c.ObjectEpoch == o.Epoch && OnBattlefield(g, o.ID) {
			out = append(out, o.ID)
		}
	}
	return out
}
