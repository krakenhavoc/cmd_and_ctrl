package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imprison This Insolent Wretch — Ongoing Scheme (DCI promo, GAP7 batch
// f214, seam S7-19, ADR 0231):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 When you set this scheme in motion, choose an opponent.
//	 Permanents the chosen player controls don't untap during their untap
//	 step.
//	 When the chosen player is attacked or becomes the target of a spell
//	 or ability, abandon this scheme."
//
// The choice is stored on the face-up scheme (Card.ChosenPlayer,
// game.SetSchemeChosenPlayerForEffect); until it is made nobody is
// chosen, so the static holds nothing. The static is an untap-step
// restriction read from the command zone (game/archenemy_sources.go adds
// face-up schemes to that walk). The abandon trigger watches an attack
// declared at the chosen player and a target announced on them (CR 115.3),
// once per declaration or announcement batch; once abandoned the scheme is
// face down and a second trigger abandons nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6a1c24c1-4c6d-4bed-94e4-51321c0586ec",
		Name:         "Imprison This Insolent Wretch",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Imprison This Insolent Wretch — choose an opponent",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ChoosePlayer{
						Among:    effects.Opponents,
						Question: "Imprison This Insolent Wretch — choose an opponent",
						ThenKey:  imprisonThisInsolentWretchChosen,
					}.Apply(effects.NewContext(g, item))
				}),
			effects.OncePerBatch(effects.OnAny([]game.EventKind{game.EventAttack, game.EventBecomesTarget},
				imprisonThisInsolentWretchChosenPlayerHit,
				"Imprison This Insolent Wretch — abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					effects.AbandonThisScheme(g, item)
					return nil
				})),
		},
		UntapStepRestrictions: []game.UntapStepRestriction{{
			Label: "Imprison This Insolent Wretch — permanents the chosen player controls don't untap",
			Restricts: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source.ChosenPlayer != uuid.Nil && target.Controller == source.ChosenPlayer
			},
		}},
	})
}

// imprisonThisInsolentWretchChosen records the chosen opponent on the
// scheme. An on-disk key: never renamed, never reused.
var imprisonThisInsolentWretchChosen = effects.ChoosePlayerThen("option-pick/imprison-this-insolent-wretch-chosen",
	func(ctx *effects.Context, chosen uuid.UUID, _ []uuid.UUID) error {
		if chosen != uuid.Nil {
			ctx.Game.SetSchemeChosenPlayerForEffect(ctx.Source(), chosen)
		}
		return nil
	})

// imprisonThisInsolentWretchChosenPlayerHit is "the chosen player is
// attacked or becomes the target of a spell or ability".
func imprisonThisInsolentWretchChosenPlayerHit(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	chosen := source.ChosenPlayer
	if chosen == uuid.Nil {
		return false
	}
	switch ev.Kind {
	case game.EventAttack:
		return ev.Target == chosen
	case game.EventBecomesTarget:
		return ev.Target == chosen && ev.CardID == uuid.Nil
	}
	return false
}
