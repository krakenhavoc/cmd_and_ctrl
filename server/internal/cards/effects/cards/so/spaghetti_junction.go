package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spaghetti Junction — Land (Pro Tour / Fall 2025 promo, #6479):
//
//	"{T}: Add {C}.
//	 {4}, {T}: Create a 3/2 colorless Vehicle artifact token with crew 1.
//	 Whenever a Vehicle you control attacks, put a traffic counter on this land.
//	 When this land has eight traffic counters on it, sacrifice it. If you do,
//	 create Atlantakul, a legendary 20/20 colorless Eldrazi creature token with
//	 annihilator 2."
//
// The attack trigger fires once for each attacking Vehicle (CR 603.2c). The
// eight-counter ability is a state trigger (CR 603.8); Atlantakul is made only
// if the sacrifice happened (CR 608.2c "if you do").
//
// No simplification.
func init() {
	const attackLabel = "Spaghetti Junction — put a traffic counter on this land"
	effects.Register(effects.Spec{
		OracleID:     "5219c41d-c25e-41be-ba16-9933b4bc29aa",
		Name:         "Spaghetti Junction",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}: Create a 3/2 colorless Vehicle artifact token with crew 1.",
			Cost:    game.AbilityCost{Mana: "{4}", Tap: true},
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerValue},
			Effect:  effects.Do(effects.CreateToken{Template: effects.VehicleCrew1Token(), N: 1}),
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.AttackDeclaredByYou(ev, source.Controller) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype("Vehicle")
			}, attackLabel, func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: "traffic", N: 1}.Apply(effects.NewContext(g, item))
			}),
			effects.WhenState("Spaghetti Junction — sacrifice it; if you do, create Atlantakul",
				func(_ *game.Game, source *game.Card, _ uuid.UUID) bool { return source.Counters["traffic"] >= 8 },
				effects.SacrificeThisThen("if-it-went/spaghetti-junction-atlantakul", func(ctx *effects.Context) error {
					return effects.CreateToken{Template: effects.TokenCard("20/20 colorless Legendary Eldrazi named Atlantakul with annihilator 2"), N: 1}.Apply(ctx)
				})),
		},
	})
}
