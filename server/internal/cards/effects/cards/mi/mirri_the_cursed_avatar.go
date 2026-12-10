package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mirri the Cursed Avatar — Vanguard (MTGO Vanguard, hand -2, life -3):
//
//	"Creatures you control have "{T}: Another target creature gets -1/-1
//	 until end of turn. Put a +1/+1 counter on this creature.""
//
// A static ability of a vanguard (CR 902.7, ADR 0232) granting an activated
// ability to its owner's creatures, through the ordinary grant bundle: each
// creature taps itself (the {T} symbol, so summoning sickness applies) and
// the counter goes on the creature that activated it. No simplification.
func init() {
	const grant = "mirri-the-cursed-avatar/tap-shrink"
	const text = "{T}: Another target creature gets -1/-1 until end of turn. Put a +1/+1 counter on this creature."
	effects.Register(effects.Spec{
		OracleID:     "85c35371-a607-47fb-be61-446fb497dc88",
		Name:         "Mirri the Cursed Avatar",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  grant,
			Text: text,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Cost:    effects.TapCost(),
				Targets: effects.Another(effects.TargetCreature("another target creature")),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
						if err := (effects.BoostUntilEOT{Target: id, Power: -1, Toughness: -1, Label: "Mirri the Cursed Avatar — -1/-1"}).Apply(ctx); err != nil {
							return err
						}
					}
					if !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				},
			}},
		}},
		Static: []game.StaticAbility{effects.Labelled(effects.GrantAbilities(effects.B16CreaturesYouControl, grant), "Creatures you control have \""+text+"\"")},
	})
}
