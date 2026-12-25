package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sandbox Black Market — Plane — Schoolyard (Unknown Event playtest, S82
// GAP8 g002, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, exile
//	 target nontoken creature an opponent controls. You may cast that card
//	 without paying its mana cost.
//	 Whenever chaos ensues, exile all creatures. Starting with you, each
//	 player may cast a creature card exiled with this plane without paying
//	 its mana cost."
//
// A plane (ADR 0216 §6). The first ability is one trigger with two
// conditions (WhenYouPlaneswalkToThisAndAtYourUpkeep); the exile is linked to
// the plane object (CR 607.2a) and the planar controller is then offered a
// free cast of that card during the resolution (CR 608.2g,
// OfferResolutionCastForEffect), the permission lapsing as priority passes:
// a card not cast stays in exile, still linked to the plane. The chaos
// ability exiles every creature with the same link (a token ceases to exist),
// then each living player in turn order from the planar controller is offered
// one free cast of a creature card exiled with this plane, judged afresh for
// each player, so a card the previous player cast is no longer there.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "62485453-020a-4b2a-9426-b10d43e2532a",
		Name:         "Sandbox Black Market",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Sandbox Black Market — exile target nontoken creature an opponent controls; you may cast that card without paying its mana cost",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.ExileTarget{Target: id, Linked: true, ThenTail: ctx.ItemTail(sandboxCastExiled)}.Apply(ctx)
					}),
				effects.TargetCreature("target nontoken creature an opponent controls",
					effects.And(effects.OpponentControls(), effects.Not(effects.IsTokenPredicate())))),
			effects.TriggerWithSweep(effects.WheneverChaosEnsues("Sandbox Black Market — exile all creatures; starting with you, each player may cast a creature card exiled with this plane without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					link, ok := ctx.SourceRef()
					if !ok {
						return nil
					}
					return g.ExileLinkedKeyedForEffect(link, ctx.CreatureIDs(), ctx.ItemTail(sandboxChaosExiled))
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile}),
		},
	})
}

// sandboxPermission is the free cast during resolution: {0}, any timing,
// lapsing when priority passes with the card still in exile.
func sandboxPermission(g *game.Game, player, source uuid.UUID) game.CastPermission {
	return effects.FreeCastSpell{}.On(game.CastPermission{
		Player:      player,
		Zone:        game.ZoneExile,
		Duration:    g.UntilEndOfTurnDuration(),
		Cost:        "{0}",
		AltCostKey:  game.AltCostKeyGrantedCost,
		Timing:      game.TimingFlash,
		CastOnly:    true,
		LapseOnPass: game.LapseStaysInExile,
		Source:      source,
		SourceName:  "Sandbox Black Market",
		Label:       "Sandbox Black Market — cast it without paying its mana cost",
	})
}

// sandboxCastExiled is "You may cast that card without paying its mana cost",
// once the exile has settled. An on-disk key: never renamed, never reused.
var sandboxCastExiled = effects.CardTail("sandbox-black-market/cast-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	perm := sandboxPermission(ctx.Game, ctx.Controller(), ctx.Source())
	ctx.Game.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      ctx.Controller(),
		Source:       ctx.Source(),
		Reason:       "Sandbox Black Market",
		Cards:        o.IDs[:1],
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it in exile",
	})
	return nil
})

// sandboxChaosExiled starts the round of free casts once the creatures have
// been exiled: every living player in turn order from the planar controller.
// An on-disk key.
var sandboxChaosExiled = effects.CardTail("sandbox-black-market/chaos-exiled", func(ctx *effects.Context, _ game.TailOutcome) error {
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var pool []uuid.UUID
	for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		if c.IsCreature() && !c.IsToken() {
			pool = append(pool, c.InstanceID)
		}
	}
	return sandboxOfferTo(ctx.Game, ctx.Source(), ctx.Controller(), uuid.Nil, pool)
})

// sandboxOfferTo offers the player after `last` in turn order from `controller`
// (the controller itself when `last` is nil) a free cast of a creature card
// among `pool` that is still in exile; the next player follows once that is
// answered. The Carry is [controller, player offered, pool...].
func sandboxOfferTo(g *game.Game, source, controller, last uuid.UUID, pool []uuid.UUID) error {
	seats := effects.LivingSeatsStartingWith(g, controller)
	next := 0
	if last != uuid.Nil {
		next = len(seats)
		for i, id := range seats {
			if id == last {
				next = i + 1
			}
		}
	}
	for ; next < len(seats); next++ {
		var left []uuid.UUID
		for _, id := range pool {
			if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
				left = append(left, id)
			}
		}
		if len(left) == 0 {
			return nil
		}
		player := seats[next]
		perm := sandboxPermission(g, player, source)
		if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
			Chooser:      player,
			Source:       source,
			Reason:       "Sandbox Black Market",
			Cards:        left,
			Permission:   &perm,
			Keyword:      game.MayCastKeywordFreeCast,
			AcceptLabel:  "Cast it free",
			DeclineLabel: "Leave them in exile",
			Then:         sandboxNextPlayer,
			Carry:        append([]uuid.UUID{controller, player}, left...),
		}) {
			return nil
		}
	}
	return nil
}

// sandboxNextPlayer is the offer's answer: the next player in turn order is
// offered a cast. An on-disk key.
var sandboxNextPlayer game.ChooseCardsThen

func init() {
	sandboxNextPlayer = game.RegisterChooseCardsThen("choose-cards/sandbox-black-market-next-player", func(g *game.Game, r game.CardsChosen) error {
		if len(r.Carry) < 2 {
			return nil
		}
		return sandboxOfferTo(g, r.Source, r.Carry[0], r.Carry[1], r.Carry[2:])
	})
}
