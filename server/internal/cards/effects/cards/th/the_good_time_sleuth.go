package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Good Time Sleuth — Legendary Creature — Human? {3}{W}{B} 3/3 (unk; S82
// GAP11 seam S11-10, #6479):
//
//	"When The Good Time Sleuth enters, exile the top card of your library
//	 and each nontoken creature you control in a face-down pile, shuffle
//	 that pile, then manifest those cards. Then create a Blood token for each
//	 face-down creature you control. Those creature gain "Sacrifice a Blood:
//	 Turn this creature face up." Secretly choose one of them. As that
//	 creature is turned face up, reveal the choice and it becomes a 5/5
//	 black Demon."
//
// The pile is exiled face down (no one may look, CR 406.3a), then shuffled
// and manifested one card at a time under your control
// (game.ManifestShuffledFromExileForEffect, the twin of Expose the Culprit's
// cloak), the Sleuth itself among them when it is still a nontoken creature
// you control. "Those creature" are the face-down creatures you control
// after the manifest, the ones the Blood tokens were counted from: each
// gains the bundle below with no duration (CR 611.2a, pinned to it). The
// granted ability turns it face up as an effect (CR 708.8); a manifested
// instant or sorcery is revealed and stays face down (CR 701.40g).
//
// The secret choice is a pick only you see, and the answer is data on that
// one face-down object (game.SecretlyBecomesAsTurnedFaceUpForEffect): it
// changes nothing while the creature is face down and never reaches another
// seat. As that creature is turned face up, on any route, the choice is
// revealed and an indefinite effect makes it a 5/5 black Demon (CR 613.4b,
// colour and creature type replaced, CR 205.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     TheGoodTimeSleuthOracleID,
		Name:         "The Good Time Sleuth",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Good Time Sleuth — exile the top card of your library and each nontoken creature you control face down, shuffle, then manifest them", goodTimeSleuthEnters),
		},
		Grants: []effects.AbilityGrant{{
			Key: goodTimeSleuthGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "Sacrifice a Blood: Turn this creature face up.",
				Cost:    game.AbilityCost{SacrificeOther: effects.SacrificeSpec("a Blood", effects.HasSubtype("Blood"))},
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.TurnFaceUp{Targets: []uuid.UUID{item.SourceCardID}}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: "Sacrifice a Blood: Turn this creature face up.",
		}},
	})
}

// TheGoodTimeSleuthOracleID is the card's oracle_id.
const TheGoodTimeSleuthOracleID = "3ee92331-5c48-4941-997b-11229298fca7"

// goodTimeSleuthGrant is the granted turn-face-up ability. An on-disk key.
const goodTimeSleuthGrant = "the-good-time-sleuth/sacrifice-a-blood-turn-face-up"

// goodTimeSleuthEnters exiles the pile face down.
func goodTimeSleuthEnters(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	you := ctx.Controller()
	p := ctx.PlayerByID(you)
	if p == nil {
		return nil
	}
	var pile []uuid.UUID
	if top, err := p.Library.Top(); err == nil {
		pile = append(pile, top.InstanceID)
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.IsCreature() && !c.IsToken() {
			pile = append(pile, c.InstanceID)
		}
	}
	if len(pile) > 0 {
		effects.NotePileOrGuess(ctx)
	}
	return g.ExileCardsFaceDownChosenKeyedForEffect(you, pile, ctx.ItemTail(goodTimeSleuthManifest))
}

// goodTimeSleuthManifest shuffles and manifests the pile, then makes the
// Blood tokens, grants the ability and asks the secret choice. An on-disk
// key.
var goodTimeSleuthManifest = effects.CardTail("then/the-good-time-sleuth-manifest", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	you := ctx.Controller()
	if len(o.IDs) > 0 {
		if _, err := g.ManifestShuffledFromExileForEffect(you, o.IDs); err != nil {
			return err
		}
	}
	var faceDown []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.FaceDownIsPermanent() && c.IsCreature() {
			faceDown = append(faceDown, c.InstanceID)
		}
	}
	if len(faceDown) == 0 {
		return nil
	}
	if err := (effects.CreateToken{Controller: you, Template: effects.BloodToken(), N: len(faceDown)}).Apply(ctx); err != nil {
		return err
	}
	for _, id := range faceDown {
		if err := (effects.GrantAbilitiesFor{
			Target:   id,
			Keys:     []string{goodTimeSleuthGrant},
			Duration: g.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "The Good Time Sleuth — \"Sacrifice a Blood: Turn this creature face up.\"",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  you,
		Source:   ctx.Source(),
		Question: "The Good Time Sleuth — secretly choose one of them (as it is turned face up, it becomes a 5/5 black Demon)",
		Cards:    faceDown,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  goodTimeSleuthChosen,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

// goodTimeSleuthChosen pins the secret to the creature chosen. An on-disk
// key.
var goodTimeSleuthChosen = effects.AskedPick("choose-cards/the-good-time-sleuth-secret", func(ctx *effects.Context, r game.CardsChosen) error {
	if !r.Answered || len(r.Picked) == 0 {
		return nil
	}
	ctx.Game.SecretlyBecomesAsTurnedFaceUpForEffect(r.Picked[0], game.FaceUpBecomes{
		Power:         5,
		Toughness:     5,
		Colors:        []string{"B"},
		CreatureTypes: []string{"Demon"},
		Source:        ctx.Source(),
		Controller:    ctx.Controller(),
		SourceName:    "The Good Time Sleuth",
	})
	return nil
})
