package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ursine Guide // Ranger's Merit — a preparation card (CR 722), Alchemy:
// Secrets of Strixhaven (set ysos; S82 GAP7 batch f137, #6479):
//
//	Ursine Guide {2}{G}, Creature — Bear Druid 3/3:
//	"This creature enters prepared.
//	 Whenever you cast a spell that isn't from your starting deck, conjure a
//	 card named Bear Cub onto the battlefield. This creature becomes
//	 prepared."
//	Ranger's Merit {3}{G}{G}, Sorcery:
//	"Put a +1/+1 counter on each Bear you control. They gain trample until
//	 end of turn."
//
// "A spell that isn't from your starting deck" is NotFromYourStartingDeck
// (S7-06). Bear Cub is a conjurable record (and a catalog card). The Bears
// are the ones you control as Ranger's Merit resolves (CR 611.2c); a changeling
// counts. Both halves read the permanents as it resolves.
//
// No simplification.
func init() {
	const id = "96a861a4-f216-491d-975a-faf24d4f6f56"
	const label = "Ursine Guide — conjure a card named Bear Cub onto the battlefield; this creature becomes prepared"
	cub := effects.CheckConjure("Ursine Guide", effects.Conjure{Names: []string{"Bear Cub"}, Zone: game.ZoneBattlefield})
	effects.Register(effects.Spec{
		OracleID:     id,
		Name:         "Ursine Guide",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersPrepared()},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.NotFromYourStartingDeck, label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := cub.Apply(ctx); err != nil {
					return err
				}
				return effects.BecomePrepared{Target: item.SourceCardID}.Apply(ctx)
			}),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     id + "#1",
		Name:         "Ranger's Merit",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			g := ctx.Game
			var ids []uuid.UUID
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.Controller == item.Controller && c.IsCreature() && c.HasSubtypeWord("Bear") {
					ids = append(ids, c.InstanceID)
				}
			}
			match := effects.And(effects.Creature(), effects.YouControl(), effects.HasSubtype("Bear"))
			for _, bid := range ids {
				if z := g.FindCardZoneForEffect(bid); z == nil || z.Kind != game.ZoneBattlefield {
					continue
				}
				if err := (effects.AddCounter{Target: bid, Kind: "+1/+1", N: 1}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return effects.GrantKeywordUntilEOT{Match: match, Keywords: []string{"trample"}, Label: "Ranger's Merit — Bears you control gain trample until end of turn"}.Apply(ctx)
		},
	})
}
