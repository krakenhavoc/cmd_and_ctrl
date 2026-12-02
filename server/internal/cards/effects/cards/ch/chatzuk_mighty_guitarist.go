package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chatzuk, Mighty Guitarist — Legendary Creature — Human Bard {1}{G}{W}, 2/2
// (Mystery Booster 2, S82 gap batch d132, #5465):
//
//	"Banding
//	 Creature spells you cast with banding cost {2} less to cast.
//	 Whenever two or more creatures you control attack in a band, each creature
//	 in that band gets +1/+1 until end of turn for each creature in that band."
//
// Banding is the engine's (CR 702.22). The discount reads the keyword off the
// spell as it is cast (SpellWithKeyword, CR 601.2f). The trigger fires ONCE per
// band, not once per member: of an announced band's attackers it is the one first
// on the battlefield that triggers it (every member is controlled by the attacking
// player, CR 508.1e, 702.22c). As it resolves it counts the band's members still
// in combat (Game.BandMatesForEffect) and gives each of them +N/+N until end of
// turn, N being that count, the set fixed then (CR 611.2c).
//
// No simplification.
func init() {
	const label = "Chatzuk, Mighty Guitarist — each creature in that band gets +1/+1 until end of turn for each creature in that band"
	effects.Register(effects.Spec{
		OracleID:        "593f3e97-9756-4cd8-895e-aff6b6d25072",
		Name:            "Chatzuk, Mighty Guitarist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordBanding},
		CostModifiers: []game.CostModifier{
			effects.CostsLess(2, "Creature spells you cast with banding cost {2} less to cast.",
				effects.YourSpell(), effects.CreatureSpell(), effects.SpellWithKeyword(game.KeywordBanding)),
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventAttack},
			Key:     label,
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventAttack || ev.Actor != source.Controller {
					return false
				}
				mates := g.BandMatesForEffect(ev.CardID)
				if len(mates) == 0 {
					return false
				}
				return chatzukFirstOnBattlefield(g, append([]uuid.UUID{ev.CardID}, mates...)) == ev.CardID
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				ctx := effects.NewContext(g, item)
				band := append([]uuid.UUID{item.Trigger.Event.CardID}, g.BandMatesForEffect(item.Trigger.Event.CardID)...)
				if len(band) < 2 {
					return nil
				}
				for _, id := range band {
					if err := (effects.BoostUntilEOT{Target: id, Power: len(band), Toughness: len(band), Label: label}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}

// chatzukFirstOnBattlefield is the member of `ids` that comes first in battlefield
// order: the one member of a band that triggers Chatzuk for the whole band.
func chatzukFirstOnBattlefield(g *game.Game, ids []uuid.UUID) uuid.UUID {
	in := map[uuid.UUID]bool{}
	for _, id := range ids {
		in[id] = true
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if in[c.InstanceID] {
			return c.InstanceID
		}
	}
	return uuid.Nil
}
