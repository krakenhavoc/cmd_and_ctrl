package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bind to Secrecy — Instant {U}{B} (Alchemy: New Capenna; S82 GAP8 batch
// g062, seam S8-34, #6479):
//
//	"Choose one —
//	 • Counter target noncreature spell.
//	 • Conjure a duplicate of target creature card in an opponent's
//	   graveyard into your hand. It perpetually gains prismatic.
//	 If there are five or more mana values among cards in your graveyard,
//	 draft a card from Bind to Secrecy's spellbook."
//
// The last sentence follows either mode. Its graveyard is read as it
// resolves (Bind to Secrecy is still on the stack then, so it is not
// counted: SncFiveMVs, the New Capenna rule). The spellbook is the list the
// Wizards card image gallery prints, checked in by S8-34
// (spellbooks_s8_34.go); the duplicate is S7-13 with prismatic (S8-34).
func init() {
	book := effects.CheckSpellbook("Bind to Secrecy")
	effects.Register(effects.Spec{
		OracleID:     "d93fef14-c821-4a65-9e84-f268f777737f",
		Name:         "Bind to Secrecy",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.Mode("Counter target noncreature spell.",
				effects.TargetSpell("target noncreature spell", effects.Noncreature())),
			effects.Mode("Conjure a duplicate of target creature card in an opponent's graveyard into your hand. It perpetually gains prismatic.",
				effects.TargetCardInGraveyard("target creature card in an opponent's graveyard", effects.Creature(), effects.Not(effects.YouOwn()))),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if ts := ctx.LegalTargets(); len(ts) > 0 {
				switch t := ts[0]; {
				case ctx.HasMode(0):
					if err := (effects.CounterTarget{StackID: t.ID}).Apply(ctx); err != nil {
						return err
					}
				case ctx.HasMode(1) && t.Kind == game.TargetCard:
					if _, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, t.ID); err != nil {
						return err
					}
				}
			}
			if !effects.SncFiveMVs(ctx.Game, ctx.Controller()) {
				return nil
			}
			return effects.DraftFromSpellbook{Book: book, Zone: game.ZoneHand}.Apply(ctx)
		},
	})
}
