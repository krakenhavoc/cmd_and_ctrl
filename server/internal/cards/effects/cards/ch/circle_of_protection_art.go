package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Circle of Protection: Art — Enchantment {1}{W} (Unhinged):
//
//	"As this enchantment enters, choose an artist.
//	 {1}{W}: The next time a source of your choice with art by the chosen
//	 artist would deal damage to you this turn, prevent that damage.
//	 {1}{W}: Return this enchantment to its owner's hand."
//
// S82 seam S8-35 (#6479, Q17 (a)): the artist is chosen from the card
// database's illustrators. The shield is Story Circle's chosen-colour row
// with the artist for the colour (game.PermanentQuery.Artist): the source
// is chosen as the ability resolves (CR 609.7a) from the sources whose
// printing credits the artist, and checked again when it would deal the
// damage (CR 615.9). The artist is read as the enchantment last existed if
// it has gone by resolution (CR 608.2h); before one is chosen no source has
// art by "the chosen artist", so nothing is shielded. A token or a copy has
// no printing, so art by no one.
//
// No simplification.
func init() {
	const name = "Circle of Protection: Art"
	effects.Register(effects.Spec{
		OracleID:     "d2b40c9a-e68a-415a-8112-b316b5be057b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseArtistAsEnters(name + " — choose an artist"),
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}{W}: The next time a source of your choice with art by the chosen artist would deal damage to you this turn, prevent that damage.",
				Cost:    effects.ManaCost("{1}{W}"),
				Purpose: effects.PreventsDamageToYou(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					artist := game.ChosenArtistOn(&game.Card{Notes: g.NotesForEffect(ctx.Source())})
					if artist == "" {
						return nil
					}
					shield := effects.PreventNextDamageFromChosenSource(effects.ShieldYou, game.PermanentQuery{Artist: artist}).WithChosenQueries()
					shield.Question = name + " — choose a source with art by " + artist
					shield.Label = name + " — prevent the next damage from a source with art by " + artist
					return shield.Apply(ctx)
				},
			},
			{
				Label:   "{1}{W}: Return this enchantment to its owner's hand.",
				Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
				Cost:    effects.ManaCost("{1}{W}"),
				Effect:  effects.ReturnThisPermanentToOwnersHand,
			},
		},
	})
}
