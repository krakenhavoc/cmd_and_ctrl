package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Antique Collector — Creature — Human Rogue {1}{G}, 2/2 (Alchemy: Innistrad,
// S82 gap8 g004, #6479):
//
//	"This creature can't be blocked by creatures with power 2 or less.
//	 When this creature enters, creatures you control perpetually gain "When
//	 this creature dies, you may shuffle it into its owner's library if it's in
//	 your graveyard. If you do, investigate.""
//
// The enters trigger gives every creature its controller controls as it
// resolves (Antique Collector included, CR 611.2c) a bundle this card
// registers (ADR 0093), perpetually (S7-04), so a creature that entered later
// gets nothing and the grant stays with the card in every zone. The granted
// dies trigger is optional; "if it's in your graveyard" is read as the trigger
// resolves, so a creature that was exiled in response, or whose owner is
// another player (a stolen creature dies into its owner's graveyard, not
// "your" graveyard), is not shuffled and does not investigate. A token never
// reaches a graveyard to be shuffled.
//
// No simplification.
var antiqueCollectorShuffleThenInvestigate = effects.CardTail("then/gap8-g004-antique-collector-shuffle-investigate",
	func(ctx *effects.Context, o game.TailOutcome) error {
		if err := ctx.Game.ShuffleLibraryForEffect(o.Tail.Player); err != nil {
			return err
		}
		return effects.Investigate{Player: o.Tail.Player, N: 1}.Apply(ctx)
	})

func init() {
	const key = "antique-collector/dies-shuffle-investigate"
	const text = "When this creature dies, you may shuffle it into its owner's library if it's in your graveyard. If you do, investigate."
	dies := effects.WhenThisDies("Antique Collector — you may shuffle it into its owner's library if it's in your graveyard; if you do, investigate",
		func(g *game.Game, item *game.StackItem) error {
			id := item.SourceCardID
			z := g.FindCardZoneForEffect(id)
			if z == nil || z.Kind != game.ZoneGraveyard || z.Owner != item.Controller {
				return nil
			}
			return g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{id}, game.TuckOptions{},
				game.KeyedTail{Ref: antiqueCollectorShuffleThenInvestigate, Player: item.Controller, Source: id})
		})
	dies.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Shuffle it into its owner's library? If you do, investigate."}
	effects.Register(effects.Spec{
		OracleID:     "f002dd34-a58d-4bd2-a914-39042f7f264a",
		Name:         "Antique Collector",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.PowerLE(2), "creatures with power 2 or less"),
		},
		Grants: []effects.AbilityGrant{{
			Key:       key,
			Triggered: []game.TriggeredAbility{dies},
			Text:      text,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Antique Collector — creatures you control perpetually gain \""+text+"\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller != item.Controller || !c.IsCreature() {
							continue
						}
						if err := effects.PerpetuallyModifyCard(ctx, c.InstanceID, game.GrantAbilitiesMod(key)); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
