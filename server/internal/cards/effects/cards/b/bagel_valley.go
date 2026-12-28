package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bagel Valley — Plane — Lorwyn (Unknown Event playtest, GAP7 seam S7-02; S82
// GAP7 batch f194, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, put an
//	 everything counter on target creature or land you control. (It has all
//	 creature types or all land types.)
//	 Whenever you attack, discover X, where X is number of everything counters
//	 among permanents.
//	 Whenever chaos ensues, for each permanent you control with an everything
//	 counter on it, create a token that's a copy of it."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The counter is
// Omo, Queen of Vesuva's "everything" kind, and its meaning is the plane's
// two statics, written as Omo's are: a land with one is every land type in
// addition to its own, and a nonland creature with one is every creature type
// (CR 205.3i, 205.3m, layer 4). They are the plane's, so they hold while it is
// face up and end when it is planeswalked away from; the counters stay.
// "Whenever you attack" is one trigger per attack declaration (Adeline's
// shape). X is counted as the discover resolves, every everything counter on
// every permanent of every player. The chaos ability makes one token copy of
// each such permanent the planar controller controls, the set read as it
// resolves (CR 608.2h); a token copy keeps the copied counters off (a copy
// copies no counter, CR 707.2).
//
// No simplification.
func init() {
	const kind = effects.EverythingCounterKind
	upkeep := effects.Targeting(
		effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Bagel Valley — put an everything counter on target creature or land you control",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				return effects.AddCounter{Target: id, Kind: kind, N: 1}.Apply(ctx.AsGroupMember())
			}),
		effects.TargetPermanent("target creature or land you control", effects.Or(effects.Creature(), effects.Land()), effects.YouControl()))
	attack := effects.OncePerBatch(effects.On(game.EventAttack,
		func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return effects.AttackDeclaredByYou(ev, source.Controller)
		},
		"Bagel Valley — discover X, where X is the number of everything counters among permanents",
		func(g *game.Game, item *game.StackItem) error {
			x := 0
			for _, c := range g.Battlefield.Cards {
				if !g.SeesForEffect(item.Controller, &c) {
					continue
				}
				x += c.Counters[kind]
			}
			return effects.Discover{N: x}.Apply(effects.NewContext(g, item))
		}))
	chaos := effects.WheneverChaosEnsues("Bagel Valley — for each permanent you control with an everything counter on it, create a token that's a copy of it",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			var ids []uuid.UUID
			for _, c := range g.Battlefield.Cards {
				if !g.SeesForEffect(item.Controller, &c) {
					continue
				}
				if c.Controller == item.Controller && c.Counters[kind] > 0 {
					ids = append(ids, c.InstanceID)
				}
			}
			for _, id := range ids {
				if err := (effects.CreateTokenCopy{Controller: item.Controller, Copy: id, N: 1}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	effects.Register(effects.Spec{
		OracleID:     "d19b95f0-830e-4b0b-8c84-f389c501af73",
		Name:         "Bagel Valley",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{upkeep, attack, chaos},
		Static:       effects.EverythingCounterStatics(),
		Discovers:    true,
	})
}
