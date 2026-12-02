package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d097_helpers.go — helpers shared by the cards of gap batch d097
// (Time Spiral, #5596).

// AtYourUpkeepSacrificeAnotherOrSevenDamage is "At the beginning of your
// upkeep, sacrifice a creature other than this creature. If you can't, this
// creature deals 7 damage to you." (Lord of the Pit, Liege of the Pit). The
// choice is made as the trigger resolves; "if you can't" is the edict finding
// nothing to offer (no other creature, or none that can be sacrificed, CR
// 701.21a), and then the source deals 7 damage to its controller, as it last
// existed if it has left (CR 608.2h).
func AtYourUpkeepSacrificeAnotherOrSevenDamage(name string) game.TriggeredAbility {
	return AtYourUpkeep(name+" — sacrifice a creature other than this creature; if you can't, it deals 7 damage to you",
		func(g *game.Game, item *game.StackItem) error {
			source := item.SourceCardID
			return g.PlayerSacrificesThenKeyedForEffect(source, item.Controller,
				SacrificeSpec("a creature other than this creature", Creature(), NotSelf(source)),
				name+" — sacrifice a creature other than this creature", 1,
				lordOfThePitCouldntSacrifice, []uuid.UUID{item.Controller})
		})
}

// lordOfThePitCouldntSacrifice is "If you can't, this creature deals 7 damage
// to you": the run's answer says the controller sacrificed nothing, whether
// there was no other creature to offer or none could be sacrificed. An on-disk
// key: never renamed, never reused.
var lordOfThePitCouldntSacrifice = game.RegisterPromptRunThen("prompt-run/lord-of-the-pit-cant-sacrifice", func(g *game.Game, r game.RunDone) error {
	if len(r.Carry) == 0 || r.Sacrifices().Sacrificed(r.Carry[0]) {
		return nil
	}
	return DealDamage{Source: r.Source, Target: r.Carry[0], Amount: 7}.Apply(KeyedContext(g, r.Carry[0], r.Source))
})

// TargetSpellOrPermanentBecomesColorless is Moonlace's whole effect: "Target
// spell or permanent becomes colorless." With no stated duration (CR 611.2a)
// it lasts indefinitely: a record pinned to the spell on the stack (carried to
// the permanent a permanent spell becomes, CR 400.7a), or one pinned to the
// permanent. A target that is gone or no longer legal does nothing (CR 608.2b).
func TargetSpellOrPermanentBecomesColorless(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if g.StackItemForEffect(t.ID) != nil {
			g.SetSpellColorsForEffect(ctx.Source(), t.ID, nil, game.IndefiniteDuration(), "Moonlace — colorless")
			return nil
		}
		return ScopedEffectFor{
			Target:   t.ID,
			Mods:     []game.Mod{game.SetColorsMod()},
			Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
			Label:    "Moonlace — colorless",
		}.Apply(ctx)
	}
	return nil
}
