package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saiba Syphoner — Creature — Human Ninja {2}{U}{U}, 2/2 (Year of the
// Ninja, Arena Alchemy; #6479):
//
//	"Flash
//	 This spell costs {2} less to cast if there are no instant or sorcery
//	 cards in your hand.
//	 When Saiba Syphoner enters the battlefield, return target instant or
//	 sorcery card from your graveyard to your hand.
//	 If Saiba Syphoner would die, shuffle it into your library instead."
//
// The discount is the Syphoner's own cost modifier (CR 601.2f), asked of the
// caster's hand as the cast is priced, where the Syphoner itself (a creature)
// does not count. The replacement is a self-replacement of its battlefield
// to graveyard move (CR 614.1a, 700.4), the Darksteel Colossus shuffle
// narrowed to dying: a discard from hand or a mill is not dying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d09aecc5-4f78-49f8-b503-677e84e36a6d",
		Name:            "Saiba Syphoner",
		Purpose:         game.Purpose{EntersReturnsToHand: "instant,sorcery", Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLess(2, "This spell costs {2} less to cast if there are no instant or sorcery cards in your hand.",
				saibaSyphonerNoInstantOrSorceryInHand),
		},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Saiba Syphoner — return target instant or sorcery card from your graveyard to your hand", effects.ReturnTargetCardToHand),
				effects.TargetCardInGraveyard("target instant or sorcery card from your graveyard", effects.Or(effects.Instant(), effects.Sorcery()), effects.YouOwn())),
		},
		Replacements: []game.ReplacementEffect{
			effects.ShuffleIntoOwnersLibraryInsteadOfDying("Saiba Syphoner: shuffled into its owner's library instead of dying",
				"If Saiba Syphoner would die, shuffle it into your library instead."),
		},
	})
}

// saibaSyphonerNoInstantOrSorceryInHand is the discount's condition: no
// instant or sorcery card in the caster's hand, read as the cast is priced.
func saibaSyphonerNoInstantOrSorceryInHand(q game.CostQuery) bool {
	if q.Game == nil {
		return false
	}
	p := q.Game.PlayerByIDForEffect(q.Controller)
	if p == nil {
		return false
	}
	for _, c := range p.Hand.Cards {
		if c.InstanceID != q.Card.InstanceID && (c.IsInstant() || c.IsSorcery()) {
			return false
		}
	}
	return true
}
