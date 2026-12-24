package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kaya, Ghost Haunter — Legendary Planeswalker — Kaya {2}{W}{B}, loyalty 3
// (Mystery Booster 2 playtest, S82 S9-20, #6479):
//
//	"0: Exile Kaya, Ghost Haunter haunting target creature for as long as
//	    that creature remains on the battlefield.
//	 −1: You get an emblem with, "At the beginning of your upkeep, this
//	    emblem deals 3 damage to the owner of target haunted creature."
//	 −2: You get an emblem with, "At the beginning of your upkeep, gain
//	    control of target haunted creature for as long as it remains
//	    haunted.""
//
// The 0 exiles Kaya until the creature leaves the battlefield (ExileUntil
// with UntilLeaves; it returns under its owner's control, CR 610.3c) and
// links it as haunting that creature (CR 702.55b, haunt.go). A creature is
// haunted while a card in exile haunts it as the object it is
// (game.IsHauntedForEffect), whatever card that is. The two emblems are the
// card's first and second (Spec.MoreEmblems). The −2's control lasts while
// the creature stays haunted (game.WhilePinnedIsHaunted).
//
// No simplification.
func init() {
	haunted := effects.TargetCreature("target haunted creature", func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		return g.IsHauntedForEffect(c.InstanceID)
	})
	effects.Register(effects.Spec{
		OracleID:        "a51c0803-cef7-4b8b-aaed-38ded8fae3bd",
		Name:            "Kaya, Ghost Haunter",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		Emblem: &effects.EmblemSpec{
			Label: "Kaya, Ghost Haunter emblem (damage)",
			Text:  "At the beginning of your upkeep, this emblem deals 3 damage to the owner of target haunted creature.",
			Triggered: []game.TriggeredAbility{effects.TriggerDamagingUntargetedPlayer(effects.Targeting(effects.AtYourUpkeep(
				"Kaya, Ghost Haunter emblem — deals 3 damage to the owner of target haunted creature",
				func(g *game.Game, item *game.StackItem) error {
					for _, t := range effects.NewContext(g, item).LegalTargets() {
						if c, ok := g.LookupCardForEffect(t.ID); ok && t.Kind == game.TargetCard {
							return g.DealDamageToPlayerForEffect(item.SourceCardID, c.Owner, 3)
						}
					}
					return nil
				}), haunted))},
		},
		MoreEmblems: []effects.EmblemSpec{{
			Label: "Kaya, Ghost Haunter emblem (control)",
			Text:  "At the beginning of your upkeep, gain control of target haunted creature for as long as it remains haunted.",
			Triggered: []game.TriggeredAbility{effects.Targeting(effects.AtYourUpkeep(
				"Kaya, Ghost Haunter emblem — gain control of target haunted creature for as long as it remains haunted",
				func(g *game.Game, item *game.StackItem) error {
					for _, t := range effects.NewContext(g, item).LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						if d, ok := g.ForAsLongAsPinnedHauntedDuration(t.ID); ok {
							g.GainControlForEffect(item.SourceCardID, t.ID, item.Controller, d, "Kaya, Ghost Haunter emblem — control while haunted")
						}
						return nil
					}
					return nil
				}), haunted)},
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "0: Exile Kaya, Ghost Haunter haunting target creature for as long as that creature remains on the battlefield.",
				Cost:    effects.LoyaltyCost(0),
				Targets: effects.TargetCreature("target creature"),
				Effect:  kayaGhostHaunterExile,
			},
			{
				Label:  "−1: You get an emblem with, \"At the beginning of your upkeep, this emblem deals 3 damage to the owner of target haunted creature.\"",
				Cost:   effects.LoyaltyCost(-1),
				Effect: effects.Do(effects.CreateEmblem{}),
			},
			{
				Label:  "−2: You get an emblem with, \"At the beginning of your upkeep, gain control of target haunted creature for as long as it remains haunted.\"",
				Cost:   effects.LoyaltyCost(-2),
				Effect: effects.Do(effects.CreateEmblem{Variant: 2}),
			},
		},
	})
}

// kayaGhostHaunterExile is the 0: Kaya, still the object that activated it
// (CR 400.7), is exiled until the target leaves the battlefield and haunts
// it. A target gone by resolution means the ability does nothing (CR
// 608.2b).
func kayaGhostHaunterExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if g.AbilitySourceGoneForEffect(item) {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		ref, ok := g.PermanentRefForEffect(t.ID)
		if !ok {
			return nil
		}
		epoch, ok := g.HauntingEpochForEffect(t.ID)
		if !ok {
			return nil
		}
		if err := (effects.ExileUntil{
			Target:      item.SourceCardID,
			UntilLeaves: ref,
			Label:       "Kaya, Ghost Haunter — returns when the creature it haunts leaves the battlefield",
		}).Apply(ctx); err != nil {
			return err
		}
		g.MarkHauntingForEffect(item.SourceCardID, t.ID, epoch)
		return nil
	}
	return nil
}
