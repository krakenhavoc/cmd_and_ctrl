package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Seek Bolas's Counsel — Sorcery {U}{B}{R} (Commander Masters 2 playtest, S82 seam S10-05, #6479):
//
//	"Choose one at random —
//	 • You get an emblem with "At the beginning of your upkeep, pay {U}{B}{R}. If you don't, you lose the game."
//	 • Each player discards their hand.
//	 • Planeswalk to Pools of Becoming. (Once there, you can roll the planar die only if you're playing Planechase.)
//	 • For each opponent, exile cards from the top of their library until you exile a nonland card. You may cast
//	   those cards without paying their mana costs.
//	 • Destroy all creatures and non-Bolas planeswalkers.
//	 • You get an emblem with "You can cast nonland cards from your sideboard.""
//
// The mode is chosen at random as the spell is cast (CR 700.2), on the
// caster's random stream, and kept on the spell (CastTimeValues), so a copy
// performs the same mode.
//
// The two emblems are the card's first and second (Spec.Emblem and
// Spec.MoreEmblems). The first is the Pact cycle's payment, asked at each of
// its owner's upkeeps for as long as the game lasts. The second is a standing
// permission over the owner's sideboard (game.PermissionFilter
// .SideboardCardsOnly): its nonland cards, cast at their own timing for their
// own costs; a deck with no sideboard has nothing to cast.
//
// The planeswalk is built on owner answer Q23's reading
// (docs/rulings/un-readings.md): in a Planechase game its caster planeswalks
// to Pools of Becoming (a catalog card, from outside the game); outside one,
// Pools of Becoming is put face up in the command zone as the current plane,
// with no planar deck and no planar die (game.PlaneswalkToCatalogPlaneForEffect).
//
// The exile is each opponent's library in turn order, one run at a time, and
// the nonland card each run ends on may be cast free during the resolution
// (CR 608.2g), as Ensnared by the Mara's is. "Non-Bolas planeswalkers" are
// the planeswalkers without the Bolas subtype.
func init() {
	const name = "Seek Bolas's Counsel"
	effects.Register(effects.Spec{
		OracleID:        "022667d0-60f2-4e37-bc50-53198fc933ab",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"Outside a Planechase game, Pools of Becoming is put face up in the command zone as the current plane, with no planar deck and no planar die."},
		Purpose:         game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		Emblem: &effects.EmblemSpec{
			Label: name + " emblem (upkeep)",
			Text:  "At the beginning of your upkeep, pay {U}{B}{R}. If you don't, you lose the game.",
			Triggered: []game.TriggeredAbility{effects.AtYourUpkeep(name+" emblem — pay {U}{B}{R} or lose the game",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     "{U}{B}{R}",
						Question: name + " emblem — pay {U}{B}{R} or lose the game",
						Else:     effects.PactLoseTheGame,
					}.Apply(effects.NewContext(g, item))
				})},
		},
		MoreEmblems: []effects.EmblemSpec{{
			Label: name + " emblem (sideboard)",
			Text:  "You can cast nonland cards from your sideboard.",
			CastPermissions: []game.CastPermission{{
				Zone:     game.ZoneOutside,
				Filter:   game.PermissionFilter{NonLandOnly: true, SideboardCardsOnly: true},
				Timing:   game.TimingNormal,
				CastOnly: true,
				Label:    "Cast a nonland card from your sideboard (" + name + " emblem)",
			}},
		}},
		CastTimeValues: []game.CastTimeValue{{
			Key: seekBolasMode,
			Value: func(g *game.Game, item *game.StackItem) int {
				return g.ChooseModeAtRandomForEffect(game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}, seekBolasModes)
			},
		}},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			i, ok := ctx.CastValue(seekBolasMode)
			if !ok {
				i = ctx.Game.ChooseModeAtRandomForEffect(effects.RandomDraw(ctx), seekBolasModes)
			}
			return seekBolasResolve(ctx, i)
		},
	})
}

const (
	seekBolasMode  = "chosen_mode"
	seekBolasModes = 6
	seekBolasPools = "f133e42a-2962-4781-b413-ce2127f17c26"
)

func seekBolasResolve(ctx *effects.Context, mode int) error {
	g, you := ctx.Game, ctx.Controller()
	switch mode {
	case 0:
		return g.CreateEmblemForEffect(you, ctx.Source())
	case 1:
		for _, id := range effects.TablePlayers(ctx) {
			if _, err := effects.DiscardWholeHand(g, id); err != nil {
				return err
			}
		}
	case 2:
		g.PlaneswalkToCatalogPlaneForEffect(you, seekBolasPools)
	case 3:
		return seekBolasExileNext(ctx, effects.ExileUntilNonlandFreeCastPermission(ctx, "Seek Bolas's Counsel"), ctx.Opponents())
	case 4:
		return effects.DestroyAllMatching{Match: effects.Or(effects.Creature(),
			effects.Except(effects.Planeswalker(), effects.OfSubtype("Bolas")))}.Apply(ctx)
	case 5:
		return g.CreateEmblemVariantForEffect(you, ctx.Source(), 2)
	}
	return nil
}

// seekBolasExileNext runs the exile on the first of `opps` and carries the
// rest to the run's tail.
func seekBolasExileNext(ctx *effects.Context, perm game.CastPermission, opps []uuid.UUID) error {
	if len(opps) == 0 {
		return nil
	}
	t := ctx.ItemTail(seekBolasExiled)
	t.Permission = &perm
	t.Carry = append([]uuid.UUID(nil), opps[1:]...)
	return ctx.Game.MillToZoneKeyedForEffect(opps[0], 0, game.ZoneExile, effects.UntilNonland, t)
}

// seekBolasExiled grants the free cast of the run's nonland card and starts
// the next opponent's run. An on-disk key: never renamed, never reused.
var seekBolasExiled game.TailRef

func init() {
	seekBolasExiled = effects.CardTail("then/s82-seam10-05-seek-bolass-counsel-exiled", seekBolasExiledBody)
}

func seekBolasExiledBody(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Permission == nil {
		return nil
	}
	if err := effects.ExileUntilNonlandGrant(ctx, *o.Tail.Permission, o.IDs); err != nil {
		return err
	}
	return seekBolasExileNext(ctx, *o.Tail.Permission, o.Tail.Carry)
}
