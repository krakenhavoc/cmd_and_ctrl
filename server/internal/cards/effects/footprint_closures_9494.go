package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_9494.go — an intervening "if" and four closures of
// upkeep triggers (#9494) as Do steps that declare their footprints, so a
// batch they sit in with items that touch none of what they touch no longer
// asks for an order. Each does what the closure it replaces did.

// CondDevotion is "if your devotion to <colours> is N or greater" (March of
// the Canonized, CR 700.5). Its read is game.FootprintCondDevotion: a token
// with no mana cost can't change it, and any change to a permanent asks.
type CondDevotion struct {
	Colors  []string
	AtLeast int
}

func (c CondDevotion) Holds(ctx *Context) bool {
	return DevotionToColors(ctx.Game, ctx.Controller(), c.Colors...) >= c.AtLeast
}

func (c CondDevotion) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondDevotion, c.AtLeast), len(c.Colors) > 0 && c.AtLeast > 0
}

// ColorlessForEachArtifactYouControl is "add {C} for each artifact you
// control" (Karn, Legacy Reforged), counted as it resolves, with the mana's
// restrictions and riders. None adds nothing.
type ColorlessForEachArtifactYouControl struct {
	Restrictions []string
	Riders       []game.ManaSpendRider
}

func (s ColorlessForEachArtifactYouControl) Apply(ctx *Context) error {
	n := len(MatchingBattlefield(ctx, And(Artifact(), YouControl())))
	if n == 0 {
		return nil
	}
	return AddMana{Amount: ManaN(n, "C"), Restrictions: s.Restrictions, Riders: s.Riders}.Apply(ctx)
}

func (ColorlessForEachArtifactYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintManaPerArtifact}, true
}

// ExileEachOpponentsGraveyard is "exile each opponent's graveyard" (Hag of
// Scoured Thoughts), one player at a time in APNAP order.
type ExileEachOpponentsGraveyard struct{}

func (ExileEachOpponentsGraveyard) Apply(ctx *Context) error {
	for _, id := range ApnapOrder(ctx.Game, ctx.Opponents()) {
		if err := ExileGraveyardForEffect(ctx.Game, ctx.Item, id); err != nil {
			return err
		}
	}
	return nil
}

func (ExileEachOpponentsGraveyard) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileOpponentsGraveyards}, true
}

// DamageEachOtherCreatureYouControl is "this creature deals N damage to each
// other creature you control" (Cinder Giant), as one damage event.
type DamageEachOtherCreatureYouControl struct {
	N int
}

func (s DamageEachOtherCreatureYouControl) Apply(ctx *Context) error {
	return DamageEachMatching(ctx, And(Creature(), YouControl(), OtherThan(ctx.Source())), s.N)
}

func (s DamageEachOtherCreatureYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageEachOtherCreature, N: s.N}, s.N > 0
}

// EachPlayerTokensAndDamagePerCounter is "each player creates X <Template>
// tokens and this permanent deals X damage to each player, where X is the
// number of <Kind> counters on this permanent" (Descent into Avernus). Every
// player makes their tokens first, then every player is dealt the damage at
// once. X is read as the step runs. A source that has left does nothing.
type EachPlayerTokensAndDamagePerCounter struct {
	Kind     string
	Template game.Card
}

func (s EachPlayerTokensAndDamagePerCounter) Apply(ctx *Context) error {
	g, src := ctx.Game, ctx.Source()
	if !OnBattlefield(g, src) {
		return nil
	}
	c, ok := g.LookupCardForEffect(src)
	if !ok || c.Counters[s.Kind] <= 0 {
		return nil
	}
	x := c.Counters[s.Kind]
	players := SeatsFromActive(g)
	for _, p := range players {
		if err := (CreateToken{Controller: p, Template: s.Template, N: x}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return g.DamageInstanceForEffect(func() error {
		for _, p := range players {
			if err := (DealDamage{Source: src, Target: p, Amount: x}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s EachPlayerTokensAndDamagePerCounter) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintEachPlayerTokensAndDamagePerCounter, 0, s.Template)
	step.Counter = s.Kind
	return step, s.Kind != "" && s.Template.Name != ""
}
