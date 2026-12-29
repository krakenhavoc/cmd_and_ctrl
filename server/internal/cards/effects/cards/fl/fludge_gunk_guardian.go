package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fludge, Gunk Guardian — Legendary Creature — Slug Ooze {3}{B}{G}, 5/5
// (Mystery Booster 2 playtest):
//
//	"Whenever Fludge, Gunk Guardian or another Slug, Ooze, Fungus, or
//	 Mutant enters the battlefield under your control, each opponent
//	 shuffles three Gunk cards into their library. (Gunk is a colorless
//	 sorcery card with no mana cost that has cycling {4}.)"
//
// S82 seam S9-01 (#6479, Q18 (a)): Gunk is the token card its reminder text
// defines, the one Gunk Slug and The Gunky Runner make (DefineGunk), owned
// by the player whose library it is shuffled into. One trigger per entering
// permanent; the subtypes are read through the layered view of the
// permanent that entered.
//
// No simplification.
func init() {
	const oracle = "f281fb62-83d8-4721-b1d1-20aab3e008cf"
	effects.DefineGunk(oracle)
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Fludge, Gunk Guardian",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.On(game.EventETB, fludgeOrAnotherGunkCreatureEntered,
				"Fludge, Gunk Guardian — each opponent shuffles three Gunk cards into their library",
				effects.ShuffleThreeGunkIntoEachOpponentsLibrary), true, "Slug", "Ooze", "Fungus", "Mutant"),
		},
	})
}

// fludgeOrAnotherGunkCreatureEntered is "Whenever Fludge, Gunk Guardian or
// another Slug, Ooze, Fungus, or Mutant enters the battlefield under your
// control".
func fludgeOrAnotherGunkCreatureEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return true
	}
	c, ok := effects.EnteredUnderYourControl(ev, source, g, true)
	if !ok {
		return false
	}
	for _, sub := range []string{"Slug", "Ooze", "Fungus", "Mutant"} {
		if c.HasSubtype(source.TextSubtype(sub)) {
			return true
		}
	}
	return false
}
