package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flavor Disaster — Enchantment Creature — Elemental Pirate {4}{G}, 4/3
// (Mystery Booster 2 playtest, #5465):
//
//	"Reach
//	 When Flavor Disaster enters the battlefield or when it's turned face
//	 up, target creature gets +X/+X until end of turn, where X is Flavor
//	 Disaster's power.
//	 Negamorph {1}{G} (You may cast this card face down as a 2/2 creature
//	 for {3}. Turn it face up any time for its negamorph cost and put a
//	 -1/-1 counter on it.)"
//
// Negamorph is megamorph's face-down cast with a -1/-1 counter put on as
// the negamorph cost turns it face up (Negamorph, game.FaceDownCast.
// FaceUpMinusCounter), before the turned-face-up event, so the trigger
// already sees a 3/2. Offender at Large's one ability with two conditions
// (OnAny); entering face down does not trigger it (CR 708.3). X is read as
// the ability resolves, from the permanent or, once it has left, its last
// known power (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "32c9411f-141d-4d35-9042-a9a0868351a1",
		Name:             "Flavor Disaster",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"reach"},
		AlternativeCosts: []game.AlternativeCost{effects.Negamorph("{1}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.OnAny([]game.EventKind{game.EventETB, game.EventTurnedFaceUp}, effects.Self,
					"Flavor Disaster — target creature gets +X/+X until end of turn, where X is Flavor Disaster's power",
					flavorDisasterBoost),
				effects.TargetCreature("target creature")),
		},
	})
}

// flavorDisasterBoost is +X/+X until end of turn on the target, X the
// source's power as the ability resolves.
func flavorDisasterBoost(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	x := effects.SourcePowerNow(ctx)
	return effects.BoostUntilEOT{Target: id, Power: x, Toughness: x, Label: "Flavor Disaster — +X/+X"}.Apply(ctx)
}
