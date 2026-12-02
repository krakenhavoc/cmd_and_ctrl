package cardsex

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fertile Imagination — Sorcery {2}{G}{G} (Dissension, S82 OLD gap d071, #5598):
//
//	"Choose a card type. Target opponent reveals their hand. Create two 1/1
//	 green Saproling creature tokens for each card of the chosen type revealed
//	 this way. (Artifact, battle, creature, enchantment, instant, kindred, land,
//	 planeswalker, and sorcery are card types.)"
//
// Blood Oath's shape: the caster picks the type as the spell resolves (an
// option pick over the nine card types), the opponent's hand is revealed and
// each card of the type counts (a multi-typed card counts once, CR 205.2a).
// A target that is no longer legal makes the spell do nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8808595b-5d77-4382-ae1e-9609e1da65ef",
		Name:         "Fertile Imagination",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 2, CreatureTokens: 2},
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim := effects.TargetedPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			return effects.PickOption{
				Player:   ctx.Controller(),
				Question: "Fertile Imagination — choose a card type",
				Options:  fertileImaginationTypes,
				ThenKey:  fertileImaginationChosen,
				Carry:    []uuid.UUID{victim},
			}.Apply(ctx)
		},
	})
}

var fertileImaginationTypes = []game.ChoiceOption{
	{Label: "Artifact"}, {Label: "Battle"}, {Label: "Creature"}, {Label: "Enchantment"}, {Label: "Instant"},
	{Label: "Kindred"}, {Label: "Land"}, {Label: "Planeswalker"}, {Label: "Sorcery"},
}

var fertileImaginationChosen = effects.OptionPickThen("option-pick/fertile-imagination-card-type", func(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) == 0 || r.Index < 0 || r.Index >= len(fertileImaginationTypes) {
		return nil
	}
	victim := r.Carry[0]
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil || p.Hand == nil {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	cardType := strings.ToLower(fertileImaginationTypes[r.Index].Label)
	n := 0
	for _, c := range p.Hand.Cards {
		if c.HasCardType(cardType) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: 2 * n}.Apply(ctx)
})
