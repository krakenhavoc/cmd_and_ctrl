package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lara Croft, Tomb Raider — Legendary Creature — Human Ranger {G}{U}{R},
// 3/4 (Secret Lair Drop, #5462):
//
//	"First strike, reach
//	 Whenever Lara Croft attacks, exile up to one target legendary
//	 artifact card or legendary land card from a graveyard and put a
//	 discovery counter on it. You may play a card from exile with a
//	 discovery counter on it this turn.
//	 Raid — At end of combat on your turn, if you attacked this turn,
//	 create a Treasure token."
//
// The attack trigger exiles the chosen card from any graveyard and, once
// it has really landed in exile, puts a discovery counter on it (CR
// 122.1). Then it grants a STORED standing permission over exile (ADR
// 0066, Xanathar's stored ScopeStanding shape) that lasts until end of
// turn, narrowed by WithCounter "discovery": it is a rule about the cards
// in exile, not a list, so it opens any card there with a discovery
// counter this turn, but only one ("a card") for each trigger
// (CastsLeft), whoever owns it and however the counter got there,
// including a card the trigger did not exile (a counter is a fact about
// the object, CR 122.2, and leaves with it, CR 400.7). It is a play
// permission: a land is played with a land play and at a land's timing
// (CR 305.1), a spell is cast for its own costs and at its own timing.
// With no target chosen the trigger still grants the permission; with a
// chosen target that is illegal as it resolves, it does nothing (CR
// 608.2b).
//
// Raid is an intervening "if" (CR 603.4), read off the turn's attack
// records as the end of combat step begins and again as it resolves.
//
// No simplification.
const laraCroftDiscoveryCounter = "discovery"

func init() {
	raid := effects.CondBoard{
		Name: "you attacked this turn",
		Test: func(ctx *effects.Context) bool { return effects.B18AttackedThisTurn(ctx.Game, ctx.Controller()) },
	}
	effects.Register(effects.Spec{
		OracleID:        "ddfd9dca-c886-4e13-b467-990469c31a61",
		Name:            "Lara Croft, Tomb Raider",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "reach"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverThisAttacks("Lara Croft, Tomb Raider — exile a legendary artifact or land card with a discovery counter; you may play cards with discovery counters this turn",
				laraCroftAttacks),
				effects.TargetCardInGraveyard("up to one target legendary artifact card or legendary land card from a graveyard",
					effects.Legendary(), effects.Or(effects.Artifact(), effects.Land())).WithCount(0, 1)),
			effects.InterveningIf(raid, effects.On(game.EventStepBegan, effects.AllOf(effects.StepBegan(game.StepEndCombat, true), effects.TmcB6YouAttackedThisTurn),
				"Lara Croft, Tomb Raider — Raid: create a Treasure token",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateToken{Template: effects.TreasureToken(), N: 1}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// laraCroftAttacks exiles the chosen card with a discovery counter, then
// grants the turn's permission.
func laraCroftAttacks(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (effects.ExileTarget{
			Target:   t.ID,
			ThenTail: effects.WithCarry(ctx.ItemTail(laraCroftExiled), t.ID),
		}).Apply(ctx); err != nil {
			return err
		}
	}
	g.GrantCastPermissionForEffect(game.CastPermission{
		Player:     item.Controller,
		Zone:       game.ZoneExile,
		Scope:      game.ScopeStanding,
		CastsLeft:  1,
		Filter:     game.PermissionFilter{WithCounter: laraCroftDiscoveryCounter},
		Source:     item.SourceCardID,
		SourceName: "Lara Croft, Tomb Raider",
		Label:      "Play a card from exile with a discovery counter on it this turn (Lara Croft, Tomb Raider)",
	})
	return nil
}

// laraCroftExiled puts the discovery counter on the card once it has
// landed in exile. An on-disk key: never renamed, never reused.
var laraCroftExiled = effects.CardTail("lara-croft-tomb-raider/after-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 1 {
		return nil
	}
	return ctx.Game.AddCounterForEffect(effects.TailCarry0(o), laraCroftDiscoveryCounter, 1)
})
