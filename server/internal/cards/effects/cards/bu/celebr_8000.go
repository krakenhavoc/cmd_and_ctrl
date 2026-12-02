package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Celebr-8000 — Artifact Creature — Clown Robot {5}, 3/3 (Unfinity, S82
// gap7 batch f023):
//
//	"At the beginning of combat on your turn, roll two six-sided dice. For
//	 each result of 1, this creature gets +1/+1 until end of turn. For each
//	 other result, it gains the indicated ability until end of turn. If you
//	 rolled doubles, it also gains double strike until end of turn.
//	 • 2 — menace
//	 • 3 — vigilance
//	 • 4 — lifelink
//	 • 5 — flying
//	 • 6 — indestructible"
//
// Each kept die is read in turn: every 1 is its own +1/+1, so two 1s are
// +2/+2 and doubles of 1 also give double strike. Dice an effect made it
// ignore never happened (CR 706.6) and are not here.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "058f74f6-eeed-4ee8-8574-f95fea8d8f14",
		Name:         "Celebr-8000",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Celebr-8000 — roll two six-sided dice: each 1 is +1/+1, other results grant abilities; doubles also double strike",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 2, Then: celebr8000Rolled}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var celebr8000Rolled = effects.CardTail("dice/celebr-8000", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	self := ctx.Source()
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, self); !ok {
		return nil
	}
	abilities := map[int]string{2: "menace", 3: "vigilance", 4: "lifelink", 5: "flying", 6: "indestructible"}
	ones := 0
	var grant []string
	for _, r := range o.Rolls {
		if r == 1 {
			ones++
		} else if kw, ok := abilities[r]; ok {
			grant = append(grant, kw)
		}
	}
	if len(o.Rolls) == 2 && o.Rolls[0] == o.Rolls[1] {
		grant = append(grant, "double strike")
	}
	if ones > 0 {
		if err := (effects.BoostUntilEOT{Target: self, Power: ones, Toughness: ones, Label: "Celebr-8000 — +1/+1 for each 1 until end of turn"}).Apply(ctx); err != nil {
			return err
		}
	}
	if len(grant) > 0 {
		return effects.GrantKeywordUntilEOT{Target: self, Keywords: grant, Label: "Celebr-8000 — gains the indicated abilities until end of turn"}.Apply(ctx)
	}
	return nil
})
