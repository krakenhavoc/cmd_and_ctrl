package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ainok Strike Leader — Creature — Dog Warrior {1}{W}, 2/2:
//
//	"Whenever you attack with this creature and/or your commander, for
//	 each opponent, create a 1/1 red Goblin creature token that's tapped
//	 and attacking that player.
//	 Sacrifice this creature: Creature tokens you control gain
//	 indestructible until end of turn."
//
// "And/or" is one trigger per attack declaration however many of the
// two attack (OncePerBatch): the batch fires on the first attack event
// naming this creature or a commander its controller owns. The Goblins
// were never declared as attackers, so they trigger nothing that reads
// "whenever a creature attacks" (CR 508.4), and each attacks the
// opponent it was made for, as Adeline's Humans do.
//
// The sacrifice grant is snapshotted at resolution (CR 611.2c): a token
// made afterwards is not indestructible.
//
// No simplification. Mass Casualty deck request (#3245).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c1fda45-09f1-4b58-a487-e11c868e1357",
		Name:         "Ainok Strike Leader",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// Declared as its own attack's trigger. The commander's attack
			// alone fires it too, which the frequency leaves unsaid.
			effects.TriggerWithPurpose(
				effects.OncePerBatch(effects.On(game.EventAttack, thisOrYourCommanderAttacked,
					"Ainok Strike Leader — a tapped and attacking Goblin for each opponent", ainokGoblins)),
				game.Purpose{Fires: game.FiresSelfAttacks, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, PerOpponent: true}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Creature tokens you control gain indestructible until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, Saves: &game.Saves{Matches: game.SweepCreatures, Partial: true}},
			Cost:    game.AbilityCost{SacrificeSelf: true},
			Effect: effects.Do(effects.GrantKeywordUntilEOT{
				Match:    effects.And(effects.Creature(), effects.IsTokenPredicate(), effects.YouControl()),
				Keywords: []string{"indestructible"},
				Label:    "Ainok Strike Leader — indestructible",
			}),
		}},
	})
}

// thisOrYourCommanderAttacked is "whenever you attack with this
// creature and/or your commander": the attacker is the source, or a
// commander the source's controller owns and attacks with.
func thisOrYourCommanderAttacked(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !effects.AttackDeclaredByYou(ev, source.Controller) {
		return false
	}
	if ev.CardID == source.InstanceID {
		return true
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.CommanderForEffect() && c.CommanderPlayer() == source.Controller
}

func ainokGoblins(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, opp := range ctx.Opponents() {
		tmpl := effects.RedGoblinToken()
		tmpl.Tapped = true
		tmpl.AttackingTarget = opp
		if err := (effects.CreateToken{Controller: item.Controller, Template: tmpl, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
