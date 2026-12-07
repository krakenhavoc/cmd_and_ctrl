package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tend to the Kiln — Enchantment {1}{R} (Alchemy: Eldraine, S82 gap8 g004,
// #6479):
//
//	"When this enchantment enters, all non-Elemental instant and sorcery cards
//	 you own perpetually become Elemental kindreds in addition to their other
//	 types.
//	 Whenever you cast an Elemental spell, put a flame counter on this
//	 enchantment. Then if it has three or more flame counters on it, remove them,
//	 conjure a card named Flamebraider onto the battlefield, and it gains haste
//	 and "At the beginning of the end step, sacrifice this creature.""
//
// The first ability reads every zone the controller's own cards are in, as it
// resolves: hand, library, graveyard and exile (a card in exile that is theirs
// is theirs; spells on the stack are not cards). A card that is already an
// Elemental is left alone. The change adds the Kindred type and the Elemental
// subtype in one perpetual change (S7-04), so a card keeps being an instant or
// sorcery. The cast trigger puts a flame counter and then, as the counter
// lands, checks the count (a keyed tail, so a pause for a replacement cannot
// skip it): with three or more the counters are removed and Flamebraider is
// conjured onto the battlefield (its record is conjurable_cards.go's). It
// gains haste and the end-step sacrifice for as long as it is that permanent
// (CR 400.7): a granted ability that triggers at every end step, as the
// token-copy cards' grant does, and it is the creature's own.
//
// No simplification.
func init() {
	const key = "tend-to-the-kiln/sacrifice-at-end-step"
	const name = "Tend to the Kiln"
	effects.Register(effects.Spec{
		OracleID:     "324e1f46-8c1b-41a8-9b7b-7914487d1825",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Text: "At the beginning of the end step, sacrifice this creature.",
			Triggered: []game.TriggeredAbility{
				effects.AtEachStep(game.StepEnd, name+" — sacrifice this creature", func(g *game.Game, item *game.StackItem) error {
					return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}),
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — all non-Elemental instant and sorcery cards you own perpetually become Elemental kindreds in addition to their other types",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					elemental := ctx.TextSubtype("Elemental")
					match := func(c game.Card) bool {
						return (c.IsInstant() || c.IsSorcery()) && !c.HasSubtype(elemental) && c.Owner == item.Controller
					}
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, match, true, true, true)
					for _, c := range g.Exile.Cards {
						if match(c) {
							ids = append(ids, c.InstanceID)
						}
					}
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.AddTypesMod("Kindred"), game.AddSubtypesMod(elemental))
				}),
			effects.WheneverYouCast(func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasSubtypeWord("Elemental") },
				name+" — put a flame counter on this enchantment; then if it has three or more flame counters, remove them and conjure Flamebraider onto the battlefield with haste and an end-step sacrifice",
				func(g *game.Game, item *game.StackItem) error {
					id := item.SourceCardID
					if effects.SourceIsNewObject(g, item) || g.FindCardZoneForEffect(id) == nil {
						return nil
					}
					return g.AddCounterByKeyedForEffect(item.Controller, id, "flame", 1, effects.NewContext(g, item).ItemTail(tendToTheKilnCheck))
				}),
		},
	})
}

// tendToTheKilnCheck is the "then if it has three or more flame counters"
// half. An on-disk key: never renamed, never reused.
var tendToTheKilnCheck = effects.CardTail("tail/gap8-g004-tend-to-the-kiln-check", func(ctx *effects.Context, _ game.TailOutcome) error {
	id := ctx.Source()
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok || c.Counters["flame"] < 3 || ctx.Game.FindCardZoneForEffect(id).Kind != game.ZoneBattlefield {
		return nil
	}
	if err := (effects.AddCounter{Target: id, Kind: "flame", N: -c.Counters["flame"]}).Apply(ctx); err != nil {
		return err
	}
	return effects.CheckConjure("Tend to the Kiln", effects.Conjure{Names: []string{"Flamebraider"}, Zone: game.ZoneBattlefield, ThenTail: tendToTheKilnHasteAndSacrifice}).Apply(ctx)
})

// tendToTheKilnHasteAndSacrifice gives the conjured creature haste and the
// granted sacrifice, pinned to the object that entered (CR 400.7).
var tendToTheKilnHasteAndSacrifice = effects.TogetherTail("tail/gap8-g004-tend-to-the-kiln-haste-sacrifice",
	func(ctx *effects.Context, entered []uuid.UUID, _ int) error {
		for _, id := range entered {
			if err := (effects.ScopedEffectFor{
				Target:   id,
				Mods:     []game.Mod{game.AddKeywordsMod("haste"), game.GrantAbilitiesMod("tend-to-the-kiln/sacrifice-at-end-step")},
				Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
				Label:    "Tend to the Kiln — it gains haste and \"At the beginning of the end step, sacrifice this creature.\"",
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
