package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Battle of Dragon Brothers // Fate Reforged — Battle — Siege {7},
// defense 6 // Enchantment — Saga (unk; S82 GAP11 seam S11-10, #6479):
//
//	"When The Battle of Dragon Brothers Enters, choose Bolas or Ugin.
//	 • Bolas — Destroy all creatures.
//	 • Ugin — Manifest the top three cards of your library."
//
//	Fate Reforged: "I — (Bolas) Each opponent discards their hand. You draw
//	 seven cards. I — (Ugin) Manifest your hand, then draw seven cards.
//	 II — (Both) Create a token that's a copy of any Elder Dragon from the
//	 Legends expansion. III — (Both) Exile Fate Reforged, then return it to
//	 the battlefield (Front face up)."
//
// The enters ability is a modal trigger ("choose Bolas or Ugin" with a
// bullet for each, CR 700.2), so the choice is made as it is put on the
// stack (CR 700.2b) and the card remembers it there (ModeSpec.RememberAs,
// Card.RememberedChoice): through the defeat, the exile and the transformed
// cast (CR 310.11b), the back face's chapter I abilities read it. Each
// printed "I —" line is its own chapter ability that triggers only for its
// own choice; a card that remembers neither has no chapter I that does
// anything. Chapter II offers the five Elder Dragons of Legends (Arcades
// Sabboth, Chromium, Nicol Bolas, Palladia-Mors, Vaevictis Asmadi) by name
// and creates a token copy of the one chosen from the catalog's printed
// record (CR 707.2). Chapter III is "exile it, then return it": the Saga
// leaves for exile, where it is its front face again (CR 712.8a), and comes
// back as a new battle, so it gets defense counters, a protector and its
// enters ability again, and a new choice replaces the old one.
//
// No simplification.
func init() {
	enters := effects.WhenThisEnters("The Battle of Dragon Brothers — choose Bolas or Ugin", func(*game.Game, *game.StackItem) error { return nil })
	enters.Modes = effects.ChooseOne(
		effects.ModeDoing("Bolas — Destroy all creatures.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.DestroyAllMatching{Match: effects.Creature()}.Apply(ctx)
		}),
		effects.ModeDoing("Ugin — Manifest the top three cards of your library.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.Manifest{N: 3}.Apply(ctx)
		}),
	)
	enters.Modes.Prompt = "Choose Bolas or Ugin"
	enters.Modes.RememberAs = []string{dragonBrothersBolas, dragonBrothersUgin}
	effects.Register(effects.Spec{
		OracleID:     TheBattleOfDragonBrothersOracleID,
		Name:         "The Battle of Dragon Brothers",
		Completeness: effects.CompletenessFull,
		Battle:       &effects.BattleSpec{Defense: 6, Subtype: effects.BattleSubtypeSiege},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(enters, game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy}}),
			effects.DefeatedTrigger("The Battle of Dragon Brothers — defeated: exile it, then cast Fate Reforged", effects.SiegeDefeated()),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     TheBattleOfDragonBrothersOracleID + "#1",
		Name:         "Fate Reforged",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			dragonBrothersChapterOne(dragonBrothersBolas, "Fate Reforged — I (Bolas): each opponent discards their hand, you draw seven cards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, id := range ctx.Opponents() {
						if _, err := effects.DiscardWholeHand(g, id); err != nil {
							return err
						}
					}
					return effects.DrawCards{N: 7}.Apply(ctx)
				}),
			dragonBrothersChapterOne(dragonBrothersUgin, "Fate Reforged — I (Ugin): manifest your hand, then draw seven cards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p := ctx.PlayerByID(ctx.Controller())
					if p == nil {
						return nil
					}
					var hand []uuid.UUID
					for _, c := range p.Hand.Cards {
						hand = append(hand, c.InstanceID)
					}
					if len(hand) == 0 {
						return effects.DrawCards{N: 7}.Apply(ctx)
					}
					return g.ManifestFromHandsKeyedForEffect(hand, ctx.Tail(dragonBrothersDrawSeven))
				}),
			effects.ChapterTrigger(2, "Fate Reforged — II: create a token that's a copy of any Elder Dragon from the Legends expansion",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.QueueCatalogCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
						"Fate Reforged — choose an Elder Dragon from the Legends expansion", DragonBrothersElderDragons,
						ctx.Tail(dragonBrothersElderDragonNamed))
					return nil
				}),
			effects.ChapterTrigger(3, "Fate Reforged — III: exile Fate Reforged, then return it to the battlefield front face up",
				func(g *game.Game, item *game.StackItem) error {
					return effects.Flicker{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// TheBattleOfDragonBrothersOracleID is the card's oracle_id.
const TheBattleOfDragonBrothersOracleID = "8d75c41f-8318-4944-ac20-b12904c7883f"

// The two names the card remembers. On disk (Card.RememberedChoice).
const (
	dragonBrothersBolas = "Bolas"
	dragonBrothersUgin  = "Ugin"
)

// DragonBrothersElderDragons are the Elder Dragons printed in Legends, the
// whole of "any Elder Dragon from the Legends expansion".
var DragonBrothersElderDragons = []string{"Arcades Sabboth", "Chromium", "Nicol Bolas", "Palladia-Mors", "Vaevictis Asmadi"}

// dragonBrothersChapterOne is one of the two "I —" chapter abilities: it
// triggers only when the card remembers its own choice.
func dragonBrothersChapterOne(choice, label string, effect func(g *game.Game, item *game.StackItem) error) game.TriggeredAbility {
	t := effects.ChapterTrigger(1, label, effect)
	chapter := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return chapter(ev, source, lki, g) && source.RememberedChoice == choice
	}
	return t
}

// dragonBrothersDrawSeven is the Ugin chapter's "then draw seven cards",
// run once the hand has entered. An on-disk key.
var dragonBrothersDrawSeven = effects.CardTail("manifest-hand/fate-reforged-draw-seven", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.DrawCards{N: 7}.Apply(ctx)
})

// dragonBrothersElderDragonNamed creates the token copy of the Elder Dragon
// named. An on-disk key.
var dragonBrothersElderDragonNamed = effects.CardTail("card-name/fate-reforged-elder-dragon", func(ctx *effects.Context, o game.TailOutcome) error {
	t, ok := effects.CatalogTemplateNamed(o.Tail.Word, game.CatalogCardFilter{CardType: "creature"})
	if !ok {
		return nil
	}
	_, err := ctx.Game.CreateTokensForEffect(ctx.Controller(), effects.CopiedToken(effects.TokenCopyTemplateFromCard(t)), 1, game.TokenEntryOptions{})
	return err
})
