package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Admiral Brass, Unsinkable — Legendary Creature — Human Pirate {2}{U}{B}{R}, 3/3:
//
//	"When Admiral Brass enters, mill four cards.
//	 At the beginning of combat on your turn, you may return target Pirate
//	 creature card from your graveyard to the battlefield with a finality
//	 counter on it. It has base power and toughness 4/4. It gains haste
//	 until end of turn. (If a creature with a finality counter on it would
//	 die, exile it instead.)"
//
// The return enters the Pirate with the finality counter (CR 122.1; the
// engine owns the exile replacement, game/finality_counters.go). Base 4/4
// is a layer 7b effect that lasts as long as that object stays on the
// battlefield (CR 400.7), so counters and anthems still stack on it; haste
// lasts until end of turn. The "may" is asked as the trigger resolves, and
// a target that has left the graveyard by then is not returned (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4df179b4-7c6b-4e63-9d7d-62f4df377989",
		Name:         "Admiral Brass, Unsinkable",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Admiral Brass — mill four cards", effects.Do(effects.MillCards{N: 4})),
			effects.Optional(effects.TriggerWithPurpose(effects.Targeting(
				effects.AtBeginningOfYourCombat("Admiral Brass — return target Pirate creature card from your graveyard to the battlefield with a finality counter; it has base power and toughness 4/4 and gains haste until end of turn",
					cmdr2B05AdmiralBrassReturn),
				effects.TargetCardInGraveyard("target Pirate creature card from your graveyard", effects.YouOwn(), effects.Creature(), effects.IsPirateCard())),
				effects.ForTargets(effects.Reanimates(0))), // #6699
				"Admiral Brass — return a Pirate creature card from your graveyard?"),
		},
	})
}

func cmdr2B05AdmiralBrassReturn(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return g.ReturnFromGraveyardWithCountersKeyedForEffect(id, item.Controller, false,
		map[string]int{game.CounterFinality: 1}, ctx.ItemTail(cmdr2B05AdmiralBrassEntered))
}

var cmdr2B05AdmiralBrassEntered = effects.EnteredTail("cmdr2-b05/admiral-brass-entered", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	g := ctx.Game
	if entered == uuid.Nil || !effects.OnBattlefield(g, entered) {
		return nil
	}
	if err := (effects.ScopedEffectFor{
		Target:   entered,
		Mods:     game.SetBasePTMods(4, 4),
		Duration: g.PinnedTo(game.IndefiniteDuration(), entered),
		Label:    "Admiral Brass — base power and toughness 4/4",
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Target: entered, Keywords: []string{"haste"}, Label: "Admiral Brass — haste until end of turn"}.Apply(ctx)
})
