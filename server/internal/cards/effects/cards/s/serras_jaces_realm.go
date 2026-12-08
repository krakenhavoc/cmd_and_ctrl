package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Serra's Jace's Realm — Plane — Serra's Jace's Realm (Unknown Event
// playtest):
//
//	"When you planeswalk here, each player mills four cards, then they
//	 return an instant or sorcery card from their graveyard to their hand.
//	 Whenever you cast an instant or sorcery spell, create a 4/4 blue Angel
//	 Illusion creature token named Phantasmal Angel with flying and "When
//	 this token becomes the target of a spell or ability, sacrifice it."
//	 Whenever chaos ensues, untap up to X target permanents, where X is 1
//	 plus the number of Illusions you control."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. Phantasmal
// Angel is a token the text describes in full (S82 seams S8-36 and S9-01,
// Q18 (a)), registered with RegisterSelfDefinedToken so its sacrifice
// trigger lives under its token key.
//
//   - The planeswalk trigger: every player mills four in APNAP order, then
//     each, in APNAP order, returns an instant or sorcery card of their
//     choice from their graveyard (any, not only a milled one); a player
//     with none returns nothing.
//   - X is read as the chaos ability is put on the stack and its targets
//     chosen (CR 601.2c through 603.3d; TargetSpec.MaxFrom): 1 plus the
//     Illusions the planar controller controls then.
//
// No simplification.
func init() {
	const oracle = "36be0bcd-c5a7-4869-a999-795f87cb8032"
	angel := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "phantasmal-angel",
		Card: game.Card{
			Name: "Phantasmal Angel", TypeLine: "Token Creature — Angel Illusion",
			Power: 4, Toughness: 4, Colors: []string{"U"}, Keywords: []string{"flying"},
		},
		Text: "Flying\nWhen this token becomes the target of a spell or ability, sacrifice it.",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBecomesTarget, effects.Self, "Phantasmal Angel — sacrifice it", effects.SacrificeThisIfStillOnBattlefield),
		},
	})
	walk := effects.WhenYouPlaneswalkToThis("Serra's Jace's Realm — each player mills four cards, then returns an instant or sorcery card from their graveyard to their hand",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			players := effects.ApnapPlayers(g)
			for _, p := range players {
				if err := (effects.MillCards{Player: p, N: 4}).Apply(ctx); err != nil {
					return err
				}
			}
			for _, p := range players {
				if err := (effects.ReturnChosenFromGraveyard{
					Player:   p,
					Question: "Serra's Jace's Realm — return an instant or sorcery card from your graveyard to your hand",
					Match:    func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() },
					Min:      1,
					Max:      1,
					ToHand:   true,
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	cast := effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()), "Serra's Jace's Realm — create a 4/4 blue Angel Illusion creature token named Phantasmal Angel",
		func(g *game.Game, item *game.StackItem) error {
			return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(angel), 1)
		})
	untap := effects.TargetPermanent("up to X target permanents").WithCount(0, 0)
	untap.MaxFrom = serrasJacesRealmIllusionsPlusOne
	chaos := effects.Targeting(effects.WheneverChaosEnsues("Serra's Jace's Realm — untap up to X target permanents, where X is 1 plus the number of Illusions you control",
		effects.UntapEachLegalTarget), untap)
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Serra's Jace's Realm",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{walk, cast, chaos},
	})
}

// serrasJacesRealmIllusionsPlusOne is "X is 1 plus the number of Illusions
// you control", read as the chaos ability's targets are chosen. An on-disk
// key: never renamed, never reused.
var serrasJacesRealmIllusionsPlusOne = game.RegisterDivideAmount("serras-jaces-realm/illusions-plus-one",
	func(g *game.Game, a game.DivideAmountArgs) game.DivideSpec {
		// The word is read through the plane's text (CR 612.2).
		illusion := "Illusion"
		if src, ok := g.LookupCardForEffect(a.Source); ok {
			illusion = src.TextSubtype(illusion)
		}
		return game.DivideSpec{Total: 1 + effects.CountControlled(g, a.Controller, func(c game.Card) bool { return c.HasSubtype(illusion) })}
	})
