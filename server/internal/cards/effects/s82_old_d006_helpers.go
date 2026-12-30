package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d006_helpers.go — shapes Torment's gap batch d006 (#5612) prints
// more than once. Its own file, as #231 asks of a batch.

// OldD006Possessed is the whole Spec of a Possessed creature (Aven, Barbarian,
// Centaur, Nomad), the four Torment Horrors:
//
//	"<keyword>
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target
//	 <colour> creature.""
//
// Three threshold effects on the creature itself, each read live on every
// recompute so they come and go with the seventh card: the +1/+1 (layer 7c,
// CR 613.4c), the colour (layer 5, CR 613.1e: black replaces its colours) and
// the granted ability (layer 6, CR 613.1f). The target colour is a word of the
// granted ability's text (CR 612.2).
func OldD006Possessed(oracle, name, keyword, targetColor, targetWord string) Spec {
	grant := "possessed/" + oracle
	return Spec{
		OracleID:        oracle,
		Name:            name,
		Completeness:    CompletenessFull,
		PrintedKeywords: []string{keyword},
		Grants: []AbilityGrant{{
			Key:  grant,
			Text: "{2}{B}, {T}: Destroy target " + targetWord + " creature.",
			Activated: []ActivatedAbility{{
				Label:   "{2}{B}, {T}: Destroy target " + targetWord + " creature.",
				Cost:    Plus(ManaCost("{2}{B}"), TapCost()),
				Targets: TargetCreature("target "+targetWord+" creature", OfColor(targetColor)),
				Purpose: game.Purpose{Answers: game.AnswerRemove, DestroysTarget: true},
				Effect:  DestroyFirstLegalTarget,
			}},
		}},
		Static: OnePrintedEffect("Threshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target "+targetWord+" creature.\"",
			FraThresholdSelfPT(1, 1),
			game.StaticAbility{
				Label: "Is black while there are seven or more cards in your graveyard.",
				Layer: game.Layer5Color,
				AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
					return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					c.Colors = []string{source.TextColor("B")}
				},
				// #9163: the colour row is the one OnePrintedEffect labels.
				GraveyardCount: game.GraveyardCount{Cards: 7},
			},
			GrantAbilities(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
			}, grant),
		),
	}
}

// OldD006ThresholdBeforeLeaving is threshold as a permanent that is leaving
// the battlefield had it (CR 603.10a: a leaves-the-battlefield ability looks
// back to the moment before). The card that left has just joined its owner's
// graveyard, so it is not counted: seven or more OTHER cards in the
// controller's graveyard.
func OldD006ThresholdBeforeLeaving(g *game.Game, ev game.Event, source *game.Card) bool {
	n := B31GraveyardSize(g, source.Controller)
	if p := g.PlayerByIDForEffect(source.Controller); p != nil && p.Graveyard != nil && p.Graveyard.Contains(ev.CardID) {
		n--
	}
	return n >= 7
}
