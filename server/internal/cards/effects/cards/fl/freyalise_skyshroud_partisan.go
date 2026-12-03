package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Freyalise, Skyshroud Partisan — Legendary Planeswalker — Freyalise
// {1}{G}{G}, loyalty 4 (Alchemy: Jumpstart 2021, S82 GAP7 f116, #6479):
//
//	"+1: Untap up to one target Elf. That Elf and a random Elf creature
//	 card in your hand perpetually get +1/+1.
//	 −1: Seek an Elf card.
//	 −6: Conjure a card named Regal Force onto the battlefield."
//
// The +1 untaps the target Elf (if any) and its card perpetually gets +1/+1
// (S7-04); then one Elf creature card in your hand, picked at random from
// the keyed stream (a hand with none picks nothing), perpetually gets the
// same. The −1 is a seek (S7-03) of an Elf card: a random Elf card from the
// library into the hand. The −6 conjures a real Regal Force onto the
// battlefield under your control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "318f6f35-3e5b-4397-a9d1-2f830b08e07e",
		Name:            "Freyalise, Skyshroud Partisan",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Untap up to one target Elf. That Elf and a random Elf creature card in your hand perpetually get +1/+1.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetCreature("up to one target Elf", elfCard).WithCount(0, 1),
				Effect:  effects.Gap7F116FreyaliseUntap,
			},
			{
				Label:  "−1: Seek an Elf card.",
				Cost:   effects.LoyaltyCost(-1),
				Effect: effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool { return c.HasSubtypeWord("Elf") }}),
			},
			{
				Label:  "−6: Conjure a card named Regal Force onto the battlefield.",
				Cost:   effects.LoyaltyCost(-6),
				Effect: effects.Do(effects.CheckConjure("Freyalise, Skyshroud Partisan", effects.Conjure{Names: []string{"Regal Force"}, Zone: game.ZoneBattlefield})),
			},
		},
	})
}

// elfCard is "Elf", read through the card's text so a text-changing effect
// reaches it (CR 612.2).
func elfCard(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasSubtypeWord("Elf") }
