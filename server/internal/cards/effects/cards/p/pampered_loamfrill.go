package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pampered Loamfrill — Creature — Lizard {G}, 1/1 (Alchemy: Tarkir:
// Dragonstorm; S82 GAP7 batch f187, #6479):
//
//	"Deathtouch
//	 Renew — {1}{G}, Exile this card from your graveyard: Conjure a
//	 duplicate of another target creature card in your graveyard onto the
//	 top of your library. The duplicate perpetually gets +1/+1 and gains
//	 deathtouch. Activate only as a sorcery."
//
// Renew is renew.go's shape (a sorcery-speed ability from the graveyard
// whose cost exiles the card). The duplicate (S7-13) is the target's
// printed card and perpetual changes, conjured on top of its controller's
// library; then it perpetually gets +1/+1 and gains deathtouch (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8a8c2b0b-3172-48d6-be6f-69410a552139",
		Name:            "Pampered Loamfrill",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Activated: []effects.ActivatedAbility{effects.Renew("{1}{G}",
			"Conjure a duplicate of another target creature card in your graveyard onto the top of your library. The duplicate perpetually gets +1/+1 and gains deathtouch.",
			effects.Another(effects.TargetCardInGraveyard("another target creature card in your graveyard", effects.YouOwn(), effects.Creature())),
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneLibrary, ctx.Tail(pamperedLoamfrillConjured), t.ID)
				return err
			})},
	})
}

// pamperedLoamfrillConjured is "The duplicate perpetually gets +1/+1 and
// gains deathtouch", told the duplicate once it has landed. An on-disk key.
var pamperedLoamfrillConjured = effects.CardTail("s82-gap7-f187/pampered-loamfrill-conjured", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
		if err := ctx.Game.GainKeywordPerpetuallyForEffect(id, "deathtouch"); err != nil {
			return err
		}
	}
	return nil
})
