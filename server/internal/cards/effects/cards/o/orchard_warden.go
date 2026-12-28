package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Orchard Warden — Creature — Treefolk Shaman {4}{G}{G}, 4/6 (Morningtide, #5592):
//
//	"Whenever another Treefolk creature you control enters, you may gain life
//	 equal to that creature's toughness."
//
// Righteous Valkyrie's enter watch with GainLifeEqualToSubject over the entering
// creature (its toughness as it is, or as it last existed if it has gone, CR
// 608.2h), optional ("may"); the type is a word of the Warden's text and a
// changeling counts. The Warden itself never triggers it ("another").
//
// No simplification.
func init() {
	const label = "Orchard Warden — gain life equal to that creature's toughness"
	effects.Register(effects.Spec{
		OracleID:     "8afc6147-80b4-4296-a5aa-ce892cefb1a7",
		Name:         "Orchard Warden",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventETB},
				// #9829: the filter as data, for the trigger-order check.
				EntryWatch: game.EntryWatch{Creature: true, YourControl: true, Subtypes: []string{"Treefolk"}},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
					return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Treefolk"))
				},
				Key:    label,
				Effect: effects.Do(effects.GainLifeEqualToSubject{Stat: effects.SubjectToughness}),
			}, label+"?"),
		},
	})
}
