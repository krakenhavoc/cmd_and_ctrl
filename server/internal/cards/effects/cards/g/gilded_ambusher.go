package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gilded Ambusher — Enchantment Creature — Lizard Glimmer {1}{B}{R}, 4/2
// (Alchemy: Duskmourn, S82 seam S8-08, #6479):
//
//	"Whenever Gilded Ambusher attacks, you may sacrifice another nonland
//	 permanent. When you do, each opponent exiles a nonland, nontoken
//	 permanent they control and a random nonland card from their library,
//	 then Gilded Ambusher deals damage to them equal to the total mana value
//	 of the cards exiled this way."
//
// The sacrifice is the attack trigger's "may" (MaySacrificeOne, another
// nonland permanent); once a permanent has really gone, the reflexive trigger
// is put on the stack (CR 603.12). As it resolves, each opponent, in turn
// order, chooses one of their own nonland, nontoken permanents (a keyed run
// whose every leg is answered by that opponent; one with exactly one has it
// chosen, one with none chooses nothing), and a random nonland card of each
// opponent's library is drawn from the keyed stream. Everything is exiled at
// once; the tail is told what really reached exile (CR 400.7), and each
// opponent is dealt damage by the Ambusher (as it last existed if it has
// left, CR 608.2h) equal to the total mana value of the cards THEY exiled
// this way.
//
// No simplification.
const gildedAmbusherName = "Gilded Ambusher"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "311232a4-b7b7-4c08-a14a-98518ef39af0",
		Name:         gildedAmbusherName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks(gildedAmbusherName+" — you may sacrifice another nonland permanent",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MaySacrificeOne(g, item, gildedAmbusherName+" — sacrifice another nonland permanent?", effects.Nonland(), true, gildedAmbusherSacrificed)
				}),
		},
	})
}

// gildedAmbusherSacrificed raises the reflexive trigger once a permanent has
// really gone. An on-disk key.
var gildedAmbusherSacrificed = effects.RegisterSacrificedOne("prompt-run/gilded-ambusher-sacrifice", func(ctx *effects.Context, _ uuid.UUID) error {
	return effects.WhenYouDo(gildedAmbusherName+" — each opponent exiles a nonland, nontoken permanent they control and a random nonland card from their library; damage equal to their total mana value",
		gildedAmbusherBody).Apply(ctx)
})

// gildedAmbusherBody is the reflexive trigger: each opponent's pick. An
// on-disk key.
var gildedAmbusherBody = game.SimpleDelayedBody("gilded-ambusher/each-opponent-exiles", func(g *game.Game, item *game.StackItem) error {
	nontoken := func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return !c.IsToken() }
	var legs []game.ChooseCardsPrompt
	var only []uuid.UUID
	for _, opp := range gildedAmbusherOpponents(g, item.Controller) {
		ids := effects.PermanentsControlledByMatching(g, opp, effects.And(effects.Nonland(), nontoken))
		switch {
		case len(ids) == 1:
			only = append(only, ids[0])
		case len(ids) > 1:
			legs = append(legs, game.ChooseCardsPrompt{
				Chooser:    opp,
				FromPlayer: opp,
				Source:     item.SourceCardID,
				Question:   gildedAmbusherName + " — choose a nonland, nontoken permanent you control to exile",
				Cards:      ids,
				Min:        1,
				Max:        1,
				Zone:       game.ZoneBattlefield,
				ThenKey:    game.ChooseCardsRunLeg,
			})
		}
	}
	if len(legs) == 0 {
		return gildedAmbusherExile(effects.NewContext(g, item), only)
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, gildedAmbusherChosen, item.SourceCardID, game.RunData{Carry: only})
	return err
})

// gildedAmbusherOpponents is the controller's opponents still in the game,
// in turn order from the active player.
func gildedAmbusherOpponents(g *game.Game, you uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, p := range effects.ApnapPlayers(g) {
		if pl := g.PlayerByIDForEffect(p); g.IsOpponent(you, p) && pl != nil && !pl.Eliminated {
			out = append(out, p)
		}
	}
	return out
}

// gildedAmbusherChosen continues once every opponent has chosen. An on-disk
// key.
var gildedAmbusherChosen = effects.RunThen("prompt-run/gilded-ambusher-chosen", func(ctx *effects.Context, r game.RunDone) error {
	return gildedAmbusherExile(ctx, append(append([]uuid.UUID(nil), r.Carry...), r.Picks().Cards()...))
})

// gildedAmbusherExile adds each opponent's random nonland library card to the
// chosen permanents and exiles them all at once.
func gildedAmbusherExile(ctx *effects.Context, chosen []uuid.UUID) error {
	g := ctx.Game
	ids := append([]uuid.UUID(nil), chosen...)
	for _, opp := range gildedAmbusherOpponents(g, ctx.Controller()) {
		p := g.PlayerByIDForEffect(opp)
		if p == nil || p.Library == nil {
			continue
		}
		var pool []uuid.UUID
		for _, c := range p.Library.Cards {
			if !c.IsLand() {
				pool = append(pool, c.InstanceID)
			}
		}
		ids = append(ids, g.ChooseAtRandomForEffect(game.RandomDraw{Player: ctx.Controller(), Source: ctx.Source()}, pool, 1)...)
	}
	if len(ids) == 0 {
		return nil
	}
	return g.ExileCardsKeyedForEffect(ids, ctx.ItemTail(gildedAmbusherExiled))
}

// gildedAmbusherExiled deals each opponent damage equal to the total mana
// value of the cards they exiled this way: a permanent counts for the
// opponent who controlled it as it left (its pre-move copy), a library card
// for its owner (read where it now is, in exile). An on-disk key.
var gildedAmbusherExiled = effects.CardTail("mass/gilded-ambusher-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	left := map[uuid.UUID]game.Card{}
	for _, c := range g.SimultaneousExitCardsForEffect(o.IDs) {
		left[c.InstanceID] = c
	}
	total := map[uuid.UUID]int{}
	for _, id := range o.IDs {
		c, ok := left[id]
		who := c.Controller
		if !ok {
			if c, ok = g.LookupCardForEffect(id); !ok {
				continue
			}
			who = c.Owner
		}
		if mv, ok := g.ManaValueForEffect(c); ok {
			total[who] += mv
		}
	}
	for _, opp := range gildedAmbusherOpponents(g, ctx.Controller()) {
		if n := total[opp]; n > 0 {
			if err := (effects.DealDamage{Target: opp, Amount: n}).Apply(ctx); err != nil {
				return err
			}
		}
	}
	return nil
})
