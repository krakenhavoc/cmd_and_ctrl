package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Favored Enemy — Enchantment {G} (Alchemy Horizons: Baldur's Gate, S82 GAP7
// f085, #6479):
//
//	"As this enchantment enters, note the most prevalent creature type in an
//	 opponent's library.
//	 When this enchantment enters, target creature you control fights up to one
//	 target creature you don't control.
//	 Whenever a creature an opponent controls of the noted type dies, put a
//	 +1/+1 counter on target creature you control."
//
// "An opponent's library" is the controller's pick: with one opponent it is
// theirs, with more the controller is asked as it enters (Rogue Skycaptain's
// choice of an opponent). The type is read once, then, and noted on the
// enchantment (Card.Notes, so a new object notes its own, CR 400.7). The enter
// trigger is Bridgeworks Battle's fight over two clauses, the second "up to
// one". The dies trigger reads the dying creature's types and controller as it
// last existed (CR 603.10a); it triggers only when a type was noted.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "523fbd6b-4d35-40d0-837b-e2b09aa62023",
		Name:         "Favored Enemy",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			var opponents []uuid.UUID
			for _, p := range ctx.Game.Seats {
				if p != nil && !p.Eliminated && ctx.Game.IsOpponent(card.Controller, p.ID) {
					opponents = append(opponents, p.ID)
				}
			}
			switch len(opponents) {
			case 0:
				return nil
			case 1:
				noteFavoredEnemyType(ctx, card.InstanceID, opponents[0])
				return nil
			}
			ctx.Game.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
				Chooser:  card.Controller,
				Among:    opponents,
				Source:   card.InstanceID,
				Question: "Favored Enemy — choose an opponent whose library's most prevalent creature type is noted",
				ThenKey:  favoredEnemyOpponentChosen,
				Carry:    []uuid.UUID{card.Controller},
			})
			return nil
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Favored Enemy — target creature you control fights up to one target creature you don't control",
					effects.DomriFight),
				effects.Clauses(
					effects.TargetCreature("target creature you control", effects.YouControl()),
					effects.TargetCreature("up to one target creature you don't control", effects.YouDontControl()).WithCount(0, 1),
				)),
			effects.Targeting(
				effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					dead, ok := effects.DiedCreature(ev, g)
					if !ok || !g.IsOpponent(source.Controller, effects.LeftUnderControlOf(ev, dead)) {
						return false
					}
					noted, ok := g.PrefixedNoteForEffect(source.InstanceID, favoredEnemyNotePrefix)
					return ok && effects.LeftAsSubtype(ev, dead, noted)
				}, "Favored Enemy — put a +1/+1 counter on target creature you control",
					effects.B36CounterOnChosenAnimal),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}

// favoredEnemyNotePrefix is the note's key on Card.Notes.
const favoredEnemyNotePrefix = "most prevalent creature type: "

// noteFavoredEnemyType notes the most prevalent creature type in `opponent`'s
// library for the enchantment.
func noteFavoredEnemyType(ctx *effects.Context, enchantment, opponent uuid.UUID) {
	if t := effects.MostPrevalentCreatureTypeInLibrary(ctx, opponent); t != "" {
		ctx.Game.SetPrefixedNoteForEffect(enchantment, favoredEnemyNotePrefix, t)
	}
}

// favoredEnemyOpponentChosen is the answer to the opponent question. An
// on-disk key: never renamed, never reused.
var favoredEnemyOpponentChosen = effects.OptionPickThen("option-pick/favored-enemy-opponent", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || r.Option.Player == uuid.Nil {
		return nil
	}
	noteFavoredEnemyType(ctx, r.Source, r.Option.Player)
	return nil
})
