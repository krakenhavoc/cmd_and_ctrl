package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mana Conference — Land (Unknown Event playtest, gap7 f062, #6479):
//
//	"When Mana Conference enters the battlefield, each player secretly chooses a
//	 basic land type, then those choices are revealed. Mana Conference gains each
//	 basic land type that received at least one vote. (Basic land types are
//	 Plains, Island, Swamp, Mountain, and Forest.)"
//
// A secret choice round (ADR 0180 amendment): every player, you first and then in
// turn order, names one of the five basic land types and nobody sees another's
// until the last is in. The land then gains every type named at least once, in
// addition to its others, for as long as it is that permanent: one indefinite
// layer-4 add (CR 205.1a), and from each type comes its mana ability (CR 305.6).
// A Conference that has left by the time the choices are revealed gains nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5552e875-f516-463c-b50f-d2cf54332545",
		Name:         "Mana Conference",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Mana Conference — each player secretly chooses a basic land type", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				var asks []game.VoteAsk
				players := append([]uuid.UUID{ctx.Controller()}, effects.OtherPlayersInTurnOrder(g, ctx.Controller())...)
				for _, p := range players {
					asks = append(asks, game.VoteAsk{
						Voter:    p,
						Question: "Mana Conference — secretly choose a basic land type",
					})
				}
				return effects.SecretChoices{
					Question: "Mana Conference — secretly choose a basic land type",
					Words:    []string{"Plains", "Island", "Swamp", "Mountain", "Forest"},
					Asks:     asks,
					Then:     manaConferenceRevealed,
					Carry:    []uuid.UUID{ctx.Source()},
				}.Apply(ctx)
			}),
		},
	})
}

// manaConferenceRevealed gives the land every basic land type that got a vote.
// An on-disk key.
var manaConferenceRevealed = effects.VoteResultThen("secret/mana-conference", func(ctx *effects.Context, r game.VoteResult) error {
	if !effects.OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	var types []string
	for i, o := range r.Options {
		if r.Votes(i) > 0 {
			types = append(types, o.Label)
		}
	}
	if len(types) == 0 {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   ctx.Source(),
		Mods:     []game.Mod{game.AddSubtypesMod(types...)},
		Duration: game.IndefiniteDuration(),
		Label:    "Mana Conference — gains each basic land type that received a vote",
	}.Apply(ctx)
})
