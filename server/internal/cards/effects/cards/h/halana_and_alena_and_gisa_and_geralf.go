package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Halana and Alena and Gisa and Geralf — Legendary Creature — Human Ranger
// Wizard {R}{G}{U}{B}, 3/5 (Unknown Event playtest, S82 GAP9 h026, seam
// S9-15, #6479):
//
//	"First strike, reach
//	 At the beginning of combat on your turn, mill four cards. You may
//	 choose a creature card from among them and cast it. When you do, it
//	 gains haste, becomes a Zombie in addition to its other types, and
//	 enters the battlefield with X +1/+1 counters on it, where X is Halana
//	 and Alena and Gisa and Geralf's power."
//
// The mill finishes first (CR 608.2c). Then the creature cards it put into
// the graveyard are offered through the resolution_cast prompt (CR 608.2g):
// the cast pays the card's own costs, at any timing because it is part of
// the resolution, and a pass leaves the card in the graveyard. "When you do"
// is a reflexive trigger (CR 603.12) put on the stack above the spell once it
// has been cast, with the resolving ability as its parent
// (game.QueueReflexiveTriggerFromResolvingForEffect). As it resolves, while
// the spell is still that object on the stack, the spell gains haste and
// becomes a Zombie in addition to its other types (records pinned to the
// spell and handed to the permanent it becomes, CR 400.7a; the Zombie type
// shows on the stack too), and gets a mark to enter with X +1/+1 counters
// (game.MarkSpellEntersWithCountersForEffect), X being this creature's power
// as the reflexive trigger resolves, or its last known power if it has left
// (CR 608.2h). A spell countered before then gets nothing (CR 400.7).
//
// No simplification.
const halanaName = "Halana and Alena and Gisa and Geralf"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "65b9b9f2-f356-4ede-88dc-b191af2dc1e3",
		Name:            halanaName,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "reach"},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat(halanaName+" — mill four cards; you may cast a creature card from among them",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return g.MillToZoneKeyedMovedForEffect(ctx.Controller(), 4, game.ZoneGraveyard, ctx.ItemTail(halanaOfferCast))
				}),
		},
	})
}

// halanaOfferCast offers the creature cards the mill put into the
// graveyard. An on-disk key: never renamed, never reused.
var halanaOfferCast = effects.CardTail("then/halana-and-alena-cast-a-milled-creature", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	you := ctx.Controller()
	perm := game.CastPermission{
		Player:      you,
		Zone:        game.ZoneGraveyard,
		Duration:    g.UntilEndOfTurnDuration(),
		AltCostKey:  game.AltCostKeyGrantedCost,
		Filter:      game.PermissionFilter{CreatureOnly: true},
		Timing:      game.TimingFlash,
		CastOnly:    true,
		LapseOnPass: game.LapseStaysInHand,
		Source:      ctx.Source(),
		SourceName:  halanaName,
		Label:       halanaName + " — cast a creature card from among the milled cards",
	}
	var ids []uuid.UUID
	for _, id := range o.IDs {
		z := g.FindCardZoneForEffect(id)
		c, ok := g.LookupCardForEffect(id)
		if ok && z != nil && z.Kind == game.ZoneGraveyard && z.Owner == you && perm.OffersASpell(c) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       ctx.Source(),
		Reason:       halanaName,
		Cards:        ids,
		Permission:   &perm,
		Keyword:      game.MayCastKeywordPaidCast,
		AcceptLabel:  "Cast it",
		DeclineLabel: effects.DeclineLeaveInGraveyard,
		Then:         halanaWhenYouDo,
		Carry:        ids,
	})
	return nil
})

// halanaWhenYouDo is "When you do": the reflexive trigger, over the spell
// that was cast. An on-disk key: never renamed, never reused.
var halanaWhenYouDo = game.RegisterChooseCardsThen("then/halana-and-alena-when-you-do", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	spell := r.Picked[0]
	g.QueueReflexiveTriggerFromResolvingForEffect(r.Source, game.ReflexiveTrigger{
		Label:   halanaName + " — it gains haste, becomes a Zombie, and enters with X +1/+1 counters",
		Payload: []game.TargetRef{{Kind: game.TargetCard, ID: spell}},
		Body:    halanaReflexiveBody,
		Params:  game.EffectParams{Object: game.ObjectRef{ID: spell, Epoch: g.ObjectEpochForEffect(spell)}},
	})
	return nil
})

// halanaReflexiveBody gives the spell haste, the Zombie type and the entry
// counters, while it is still that spell. An on-disk key: never renamed,
// never reused.
var halanaReflexiveBody = game.ReflexiveBody("halana-and-alena/it-gains-haste-becomes-a-zombie-enters-with-counters",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		obj := item.Params.Object
		c, ok := g.LookupCardForEffect(obj.ID)
		if !ok || c.ObjectEpoch != obj.Epoch {
			return nil
		}
		if z := g.FindCardZoneForEffect(obj.ID); z == nil || z.Kind != game.ZoneStack {
			return nil
		}
		label := halanaName + " — it gains haste and becomes a Zombie in addition to its other types"
		g.GrantKeywordsToSpellForEffect(ctx.Source(), obj.ID, []string{"haste"}, game.IndefiniteDuration(), label)
		g.ModifySpellForEffect(ctx.Source(), obj.ID, []game.Mod{game.AddSubtypesMod(ctx.TextSubtype("Zombie"))}, game.IndefiniteDuration(), label)
		if x := effects.SourcePowerNow(ctx); x > 0 {
			g.MarkSpellEntersWithCountersForEffect(obj, game.PromisedCounter{
				Kind: game.CounterPlusOne, Count: x, Source: ctx.Source(), SourceName: halanaName,
			})
		}
		return nil
	}), nil)
