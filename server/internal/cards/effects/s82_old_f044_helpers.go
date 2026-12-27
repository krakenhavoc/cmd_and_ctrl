package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldF044SalvationDevilToken is Diabolical Salvation's 4/4 red Devil creature token with haste and
// "When this creature dies, create a colorless Treasure artifact token with '{T}, Sacrifice this
// artifact: Add one mana of any color.'"
func OldF044SalvationDevilToken() game.Card {
	return TokenFromCatalog(printedOldF044SalvationDevilToken)
}

// printedOldF044SalvationDevilToken is the token as PRINTED, registered in TokenTemplates. No
// printed token card is in the dump for it; the key is the slug.
func printedOldF044SalvationDevilToken() TokenTemplate {
	return TokenTemplate{
		Slug: "devil-dies-treasure",
		Card: game.Card{
			Name:      "Devil",
			TypeLine:  "Token Creature — Devil",
			Power:     4,
			Toughness: 4,
			Colors:    []string{"R"},
			Keywords:  []string{"haste"},
		},
		Triggered: []game.TriggeredAbility{
			// #8834: what the death leaves.
			TriggerWithPurpose(WhenThisDies("Devil — create a Treasure", Do(CreateToken{Template: TreasureToken(), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1}),
		},
		Text: "Haste\nWhen this creature dies, create a colorless Treasure artifact token with \"{T}, Sacrifice this artifact: Add one mana of any color.\"",
	}
}

// OldF044SalvationSacrificeDevils schedules the sacrifice of the Devils at the beginning of the
// next end step (CR 603.7), for exactly the tokens that landed.
var OldF044SalvationSacrificeDevils = CardTail("diabolical-salvation/sacrifice-the-devils", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ScheduleDelayedTrigger{
		At:         game.StepEnd,
		Controller: ctx.Controller(),
		Label:      "Diabolical Salvation — sacrifice the Devils",
		Cards:      append([]uuid.UUID(nil), o.IDs...),
		Body:       SacrificeListedCardsBody,
	}.Apply(ctx)
})

// OldF044SeasonsBeatings is "Each creature target player controls deals damage equal to its power
// to another random creature that player controls." Every creature (as the spell resolves) picks its
// own random other creature from the persisted pick stream, in battlefield order, then all the
// damage is dealt; damage doesn't kill until state-based actions are next checked, so the creatures
// that are hit do not stop dealing theirs. A creature with no other creature to pick, or no power,
// deals none. The target player is read as the spell resolves; a player who is gone makes it do
// nothing (CR 608.2b).
func OldF044SeasonsBeatings(item *game.StackItem, ctx *Context) error {
	player, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	g := ctx.Game
	var creatures []uuid.UUID
	power := map[uuid.UUID]int{}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsCreature() {
			creatures = append(creatures, c.InstanceID)
			power[c.InstanceID] = c.CurrentPower()
		}
	}
	type hit struct {
		from, to uuid.UUID
		n        int
	}
	var hits []hit
	for _, from := range creatures {
		var others []uuid.UUID
		for _, id := range creatures {
			if id != from {
				others = append(others, id)
			}
		}
		if len(others) == 0 || power[from] <= 0 {
			continue
		}
		pick := g.ChooseAtRandomForEffect(game.RandomDraw{Player: item.Controller, Source: item.SourceCardID}, others, 1)
		if len(pick) == 1 {
			hits = append(hits, hit{from, pick[0], power[from]})
		}
	}
	return g.DamageInstanceForEffect(func() error {
		for _, h := range hits {
			if err := g.DealDamageToCreatureForEffect(h.from, h.to, h.n); err != nil {
				return err
			}
		}
		return nil
	})
}
