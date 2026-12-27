package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gargantos, the Endbringer — Legendary Creature — Elder God Horror {2}{B}{G},
// 0/0 (Magic: The Gathering — Commander Legends tie-in; MDC, S82 gap batch
// e001, #6479):
//
//	"Deathtouch
//	 Gargantos enters with three +1/+1 counters on him.
//	 At the beginning of your upkeep, double the number of +1/+1 counters on
//	 Gargantos.
//	 Whenever Gargantos deals combat damage to an opponent, he deals that
//	 much damage to each other opponent."
//
// The counters are a self-replacement on its own entry (Kalonian Hydra's
// hook). The upkeep trigger puts as many +1/+1 counters again as it has,
// through AddCounter so a counter doubler applies. The combat trigger fires
// once per combat damage event to an opponent and captures the damaged
// player and the amount by value; the rider deals that amount from Gargantos
// to each other non-eliminated opponent of its controller, in one damage
// instance (CR 608.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "759e7e44-a082-419f-abd3-aabc45c47334",
		Name:            "Gargantos, the Endbringer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters("+1/+1", 3, "Gargantos, the Endbringer: enters with three +1/+1 counters"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourStep(game.StepUpkeep, "Gargantos, the Endbringer — double the +1/+1 counters on it", gargantosDouble),
			effects.OnCombatDamage(gargantosDealtCombatDamageToAnOpponent,
				"Gargantos, the Endbringer — that much damage to each other opponent", gargantosEcho),
		},
	})
}

func gargantosDouble(g *game.Game, item *game.StackItem) error {
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	n := c.Counters["+1/+1"]
	if n <= 0 {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.AddCounter{Target: c.InstanceID, Kind: "+1/+1", N: n}.Apply(ctx.AsGroupMember())
}

func gargantosDealtCombatDamageToAnOpponent(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
	return effects.ThisDealtCombatDamageToAPlayer(ev, source, c, g) && g.IsOpponent(source.Controller, ev.Target)
}

func gargantosEcho(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	damaged, amount := item.Trigger.Event.Target, item.Trigger.Event.Amount
	ctx := effects.NewContext(g, item)
	var victims []uuid.UUID
	effects.EachOpponent(g, ctx.Controller(), func(opp uuid.UUID) bool {
		if opp != damaged {
			victims = append(victims, opp)
		}
		return false
	})
	return g.DamageInstanceForEffect(func() error {
		for _, v := range victims {
			if err := (effects.DealDamage{Source: item.SourceCardID, Target: v, Amount: amount}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}
