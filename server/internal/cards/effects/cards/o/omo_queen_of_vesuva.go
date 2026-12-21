package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Omo, Queen of Vesuva — Legendary Creature — Shapeshifter Noble {2}{G/U},
// 1/5:
//
//	"Whenever Omo enters or attacks, put an everything counter on each of up
//	 to one target land and up to one target creature.
//	 Each land with an everything counter on it is every land type in
//	 addition to its other types.
//	 Each nonland creature with an everything counter on it is every
//	 creature type."
//
// One triggered ability with two conditions (WhenThisEntersOrAttacks), and
// two "up to one" clauses announced separately, each re-checked as it
// resolves (CR 608.2b). The counter is the "everything" kind. The two
// statics are layer-4 type changes read off the counter on the object
// itself, whoever controls it (CR 205.3i, CR 205.3m): a land with one gets
// every land type in addition to its own (and so the mana abilities those
// types carry, CR 305.6, for the basic ones), and a creature with one that
// is not also a land is every creature type, as a changeling is.
func init() {
	const name = "Omo, Queen of Vesuva"
	const kind = "everything"
	trigger := effects.Targeting(effects.WhenThisEntersOrAttacks(name+" — put an everything counter on each of up to one target land and up to one target creature",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for slot := 0; slot < 2; slot++ {
				for _, t := range ctx.ClauseTargets(slot) {
					if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
						continue
					}
					if err := (effects.AddCounter{Target: t.ID, Kind: kind, N: 1}).Apply(ctx); err != nil {
						return err
					}
				}
			}
			return nil
		}), effects.Clauses(
		effects.Beneficial(effects.TargetPermanent("up to one target land", effects.Land()).WithCount(0, 1)),
		effects.Beneficial(effects.TargetCreature("up to one target creature").WithCount(0, 1)),
	))
	// #6757: the counter changes types and removes nothing, so an
	// opponent's bot does not read the trigger as removal. #7098: both
	// clauses are Beneficial, so Omo's own controller's bot puts the
	// counter on its own land and creature rather than an opponent's.
	trigger.Purpose = effects.ForTargets(
		game.TargetPurpose{Slot: 0, Lasting: game.TargetBenefit},
		game.TargetPurpose{Slot: 1, Lasting: game.TargetBenefit},
	)
	effects.Register(effects.Spec{
		OracleID:     "021b91ea-18d8-4b50-97da-dd003380cd68",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
		Static:       effects.EverythingCounterStatics(),
	})
}
