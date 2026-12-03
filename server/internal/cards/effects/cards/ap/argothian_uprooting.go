package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Argothian Uprooting — Sorcery {X}{G} (Year of the Brothers' War, Arena
// Alchemy; #6479):
//
//	"Put two +1/+1 counters on each of X target lands you control. They each
//	 become 0/0 Elemental creatures with reach, haste, and "When this creature
//	 leaves the battlefield, conjure a card named Forest onto the battlefield
//	 tapped." They're still lands."
//
// Exactly X targets (CountFromX), each re-checked as the spell resolves
// (CR 608.2b). For each land still legal: two +1/+1 counters, then a permanent
// effect (no duration, pinned to the object it was aimed at, CR 400.7) that adds
// the Creature type and Elemental subtype, reach and haste, sets base power and
// toughness 0/0, and grants the leaves-the-battlefield ability as a catalog
// bundle. A land is still a land (types are added, not replaced). The granted
// trigger conjures the Forest tapped for the land's last controller.
//
// No simplification.
const argothianUprootingGrant = "argothian-uprooting/forest-on-leave"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "497cdd11-989c-49a3-9953-7a982470d459",
		Name:         "Argothian Uprooting",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetsCountedByX(effects.TargetPermanent("X target lands you control", effects.Land(), effects.YouControl())),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := argothianUprootingAnimate(ctx, t.ID); err != nil {
					return err
				}
			}
			return nil
		},
		Grants: []effects.AbilityGrant{{
			Key: argothianUprootingGrant,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisLeaves("Argothian Uprooting — conjure a card named Forest onto the battlefield tapped",
					effects.Do(effects.CheckConjure("Argothian Uprooting", effects.Conjure{Names: []string{"Forest"}, Zone: game.ZoneBattlefield, Tapped: true}))),
			},
			Text: "When this creature leaves the battlefield, conjure a card named Forest onto the battlefield tapped.",
		}},
	})
}

// argothianUprootingAnimate is one land's share: two +1/+1 counters, then the
// permanent change.
func argothianUprootingAnimate(ctx *effects.Context, land uuid.UUID) error {
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, land); !ok {
		return nil
	}
	if err := (effects.AddCounter{Target: land, Kind: game.CounterPlusOne, N: 2}).Apply(ctx); err != nil {
		return err
	}
	mods := []game.Mod{
		game.AddTypesMod("Creature"),
		game.AddSubtypesMod(ctx.TextSubtypes("Elemental")...),
		game.AddKeywordsMod("reach", "haste"),
	}
	mods = append(mods, game.SetBasePTMods(0, 0)...)
	mods = append(mods, game.GrantAbilitiesMod(argothianUprootingGrant))
	return effects.ScopedEffectFor{
		Target:   land,
		Mods:     mods,
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), land),
		Label:    "Argothian Uprooting — a 0/0 Elemental creature with reach, haste and a leaves-the-battlefield Forest, still a land",
	}.Apply(ctx)
}
