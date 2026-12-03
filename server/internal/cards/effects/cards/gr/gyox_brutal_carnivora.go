package cardsgr

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gyox, Brutal Carnivora — Legendary Creature — Phyrexian Warlock
// {1}{B}{G}, 2/4 (Alchemy: Phyrexia: All Will Be One; S82 GAP7 batch f127,
// #6479):
//
//	"At the beginning of your end step, put an oil counter on up to one
//	 target creature.
//	 Whenever a nontoken creature you control with one or more oil counters
//	 on it dies, conjure X duplicates of it into exile, where X is the
//	 number of oil counters on it. Those duplicates perpetually get +X/+X.
//	 Then shuffle those duplicates into your library."
//
// The dies trigger reads the creature as it last existed (CR 603.10a): X is
// its oil counters then, and "nontoken" and "you control" are read off the
// same record. The duplicates (S7-13) are the creature card's printed card
// and perpetual changes, conjured into exile (owned by the controller, who
// is the card's owner when the creature is theirs, or the controller when it
// was stolen: a duplicate is a new card), each perpetually gets +X/+X
// (S7-04), and then they are put into the controller's library, which is
// shuffled. X is carried on the trigger's tail as a word.
//
// No simplification.
func init() {
	const label = "Gyox, Brutal Carnivora — conjure X duplicates of it into exile, +X/+X, shuffle them into your library"
	dies := effects.On(game.EventLTB, gyoxDied, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		x := item.Params.Amount
		if x <= 0 {
			return nil
		}
		copies := make([]uuid.UUID, x)
		for i := range copies {
			copies[i] = item.Params.Object.ID
		}
		tail := game.KeyedTail{Ref: gyoxConjured, Player: ctx.Controller(), Source: ctx.Source(), Word: strconv.Itoa(x)}
		_, err := g.ConjureDuplicateForEffect(game.ConjureSpec{
			Player: ctx.Controller(), Source: ctx.Source(), Zone: game.ZoneExile, Then: tail,
		}, copies...)
		return err
	})
	dies.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		if info, ok := g.LastKnownPermanentForEffect(ev.CardID); ok {
			item.Params.Amount = info.Counters[effects.OilCounter]
		}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "e08a4569-eb90-4a95-9420-ebb8b8c0c906",
		Name:         "Gyox, Brutal Carnivora",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventBeginEndStep, effects.ByYou, "Gyox, Brutal Carnivora — put an oil counter on up to one target creature",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						t, ok := effects.FirstLegalTarget(ctx)
						if !ok || t.Kind != game.TargetCard {
							return nil
						}
						return effects.AddCounter{Target: t.ID, Kind: effects.OilCounter, N: 1}.Apply(ctx)
					}),
				effects.TargetCreature("up to one target creature").WithCount(0, 1)),
			dies,
		},
	})
}

// gyoxDied is "a nontoken creature you control with one or more oil
// counters on it dies": the creature as it last existed.
func gyoxDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := effects.DiedCreature(ev, g)
	if !ok || dead.IsToken() || effects.LeftUnderControlOf(ev, dead) != source.Controller {
		return false
	}
	info, ok := g.LastKnownPermanentForEffect(ev.CardID)
	return ok && info.Counters[effects.OilCounter] >= 1
}

// gyoxConjured is "Those duplicates perpetually get +X/+X. Then shuffle
// those duplicates into your library", told the duplicates in exile and X
// (the tail's word). An on-disk key.
var gyoxConjured = game.RegisterTail("s82-gap7-f127/gyox-conjured", func(g *game.Game, o game.TailOutcome) error {
	x, _ := strconv.Atoi(o.Tail.Word)
	var ids []uuid.UUID
	for _, id := range o.IDs {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
			continue
		}
		if err := g.PerpetuallyModifyForEffect(id, "Gyox, Brutal Carnivora", game.ModifyPTMod(x, x)); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	return g.TuckCardsToLibraryKeyedForEffect(ids, game.TuckOptions{}, game.KeyedTail{Ref: effects.ThenShuffle, Player: o.Tail.Player})
})
