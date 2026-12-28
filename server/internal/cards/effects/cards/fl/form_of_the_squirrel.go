package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Form of the Squirrel — Enchantment {G} (Unhinged, S82 gap batch f050,
// #6479):
//
//	"As this enchantment enters, create a 1/1 green Squirrel creature token.
//	 You lose the game when that creature leaves the battlefield.
//	 Creatures can't attack you.
//	 You have shroud.
//	 You can't cast spells."
//
// The token is made in the enchantment's own enter hook and linked to it
// (Game.SetLinkedPermanentForEffect, Dance of Many's link), an OBJECT with its
// epoch, so a token that left and a new one that came are not the same. "You
// lose the game when that creature leaves the battlefield" is a trigger on that
// linked object's exit, read from the enchantment as it stood (CR 603.10a):
// its controller loses (CR 104.3). "Creatures can't attack you" is every
// creature's restriction with this enchantment as its source, "you have
// shroud" a player keyword (Solitary Confinement's) and "you can't cast
// spells" a cast restriction on the enchantment's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "4cdea12f-f221-4afa-9a41-21007bbbacc8",
		Name:           "Form of the Squirrel",
		Completeness:   effects.CompletenessFull,
		PlayerKeywords: []string{effects.KeywordShroud},
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			return effects.CreateToken{
				Controller: card.Controller, Template: effects.TokenCard("1/1 green Squirrel"), N: 1,
				Then: game.KeyedTail{Ref: formOfTheSquirrelLink, Player: card.Controller, Source: card.InstanceID},
			}.Apply(ctx)
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, formOfTheSquirrelTokenLeft, "Form of the Squirrel — you lose the game",
				effects.Do(effects.LoseTheGame{})),
		},
		Static: []game.StaticAbility{
			effects.CreaturesMatchingCantAttackYou("Creatures can't attack you.", game.PermanentQuery{Types: []string{"creature"}}),
		},
		CastRestrictions: []game.CastRestriction{{
			Label: "You can't cast spells.",
			Forbids: func(q game.CastQuery) bool {
				return q.Source.Controller == q.Controller
			},
		}},
	})
}

// formOfTheSquirrelLink links the token to the enchantment (the tail's
// Source) once it has entered. An on-disk key: never renamed, never reused.
var formOfTheSquirrelLink = effects.CardTail("then/form-of-the-squirrel-link", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if ref, ok := ctx.Game.PermanentRefForEffect(id); ok {
			ctx.Game.SetLinkedPermanentForEffect(o.Tail.Source, ref)
		}
	}
	return nil
})

// formOfTheSquirrelTokenLeft is "when that creature leaves the battlefield":
// the permanent leaving is the one this enchantment is linked to.
func formOfTheSquirrelTokenLeft(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return source != nil && ev.CardID != uuid.Nil && source.LinkedPermanent.ID == ev.CardID
}
