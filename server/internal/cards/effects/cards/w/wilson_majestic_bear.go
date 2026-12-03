package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wilson, Majestic Bear — Legendary Creature — Bear Warrior {1}{G}{G}, 5/5
// (Alchemy: Baldur's Gate, S82 GAP7 f115, #6479):
//
//	"Reach, trample
//	 Ward {2}
//	 {1}{G}{G}, Exile Wilson from your graveyard: Target creature you
//	 control perpetually gets +1/+1 and gains reach, trample, and ward {2}.
//	 Activate only as a sorcery."
//
// Ward {2} is the Ward trigger (Wilson, Refined Grizzly's). The graveyard
// ability exiles this card as a cost and, as it resolves, puts three
// perpetual changes on the target's card: +1/+1 (S7-04), reach and trample
// (Card.PerpetualKeywords) and ward {2}, a bundle this card registers (ADR
// 0093) that gives the creature the ward trigger wherever it is a permanent.
//
// No simplification.
const wilsonMajesticWard = "wilson-majestic-bear/ward"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "c03efa9a-8107-4e2b-bf76-4924e491ade7",
		Name:            "Wilson, Majestic Bear",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "trample"},
		Grants: []effects.AbilityGrant{{
			Key:       wilsonMajesticWard,
			Triggered: []game.TriggeredAbility{effects.Ward(effects.WardMana("{2}"), "Wilson, Majestic Bear — ward {2}")},
			Text:      "Ward {2}",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Wilson, Majestic Bear — ward {2}"),
		},
		Activated: []effects.ActivatedAbility{
			effects.Gap7WilsonGraveyardAbility("{1}{G}{G}, Exile Wilson from your graveyard: Target creature you control perpetually gets +1/+1 and gains reach, trample, and ward {2}. Activate only as a sorcery.", "{1}{G}{G}",
				func(g *game.Game, id uuid.UUID) error {
					if err := g.PerpetuallyModifyForEffect(id, "Wilson, Majestic Bear", game.ModifyPTMod(1, 1), game.GrantAbilitiesMod(wilsonMajesticWard)); err != nil {
						return err
					}
					if err := g.GainKeywordPerpetuallyForEffect(id, "reach"); err != nil {
						return err
					}
					return g.GainKeywordPerpetuallyForEffect(id, "trample")
				}),
		},
	})
}
