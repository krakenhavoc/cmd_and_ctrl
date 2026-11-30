package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b871_helpers.go — shared pieces of S82 OLD batch 871 (Legends pump
// and combat tricks, #5639): Wall of Wonder, Angelic Voices, Rohgahh of Kher
// Keep, Blood Lust, Rapid Fire and Ivory Guardians.

// OldB871WallOfWonder is "This creature gets +4/-4 until end of turn and can
// attack this turn as though it didn't have defender" (Wall of Wonder): the
// boost, then Mirror Wall's waiver, both for the creature as it is now.
func OldB871WallOfWonder(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	ctx := NewContext(g, item)
	if err := (BoostUntilEOT{Target: item.SourceCardID, Power: 4, Toughness: -4, Label: "Wall of Wonder — +4/-4 until end of turn"}).Apply(ctx); err != nil {
		return err
	}
	return WaiveDefenderUntilEOT(ctx, item.SourceCardID, "Wall of Wonder — can attack this turn as though it didn't have defender")
}

// OldB871NoNonartifactNonwhiteCreatures is Angelic Voices' condition: its
// controller controls no creature that is neither an artifact nor white. A
// colorless nonartifact creature is nonwhite, so it counts against the
// condition.
func OldB871NoNonartifactNonwhiteCreatures(g *game.Game, source *game.Card) bool {
	return len(PermanentsControlledByMatching(g, source.Controller,
		And(Creature(), Not(Artifact()), Not(OfColor("W"))))) == 0
}

// OldB871AngelicVoices is "Creatures you control get +1/+1 as long as you
// control no nonartifact, nonwhite creatures": a layer 7c modify to the
// controller's creatures, the condition read afresh on every recompute.
func OldB871AngelicVoices() game.StaticAbility {
	return game.StaticAbility{
		Label:    "Creatures you control get +1/+1 as long as you control no nonartifact, nonwhite creatures.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.IsCreature() && target.Controller == source.Controller && OldB871NoNonartifactNonwhiteCreatures(g, source)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power++
			c.Toughness++
		},
	}
}

// OldB871NontokenOfColor matches a nontoken permanent of the colour (a word of
// the source's text).
func OldB871NontokenOfColor(color string) CardPredicate {
	of := OfColor(color)
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		return !c.IsToken() && of(g, caster, c)
	}
}

// OldB871PumpNamedWhileOpponentControls is "Creatures named <name> get +1/+1 as
// long as an opponent controls a nontoken <color> permanent" (Ivory Guardians):
// every creature with that name, whoever controls it, is judged against the
// opponents of its own static's controller (CR 611.3a).
func OldB871PumpNamedWhileOpponentControls(name, color string, power, toughness int, label string) game.StaticAbility {
	named := GapB219NamedCard(name)
	pred := OldB871NontokenOfColor(color)
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.IsCreature() && named(g, source.Controller, *target) && OldB828OpponentControlsA(g, source, pred)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// oldB871KobolsName is the name of the tokens Rohgahh pumps and gives away.
const oldB871KobolsName = "Kobolds of Kher Keep"

// OldB871RohgahhUpkeepOffer is "you may pay {R}{R}{R}. If you don't, tap
// Rohgahh and all creatures named Kobolds of Kher Keep, then an opponent gains
// control of them." The controller is asked at the beginning of their upkeep.
func OldB871RohgahhUpkeepOffer(g *game.Game, item *game.StackItem) error {
	return MayPay{
		Chooser:  item.Controller,
		Cost:     "{R}{R}{R}",
		Question: "Rohgahh of Kher Keep — pay {R}{R}{R}? If you don't, tap Rohgahh and the Kobolds of Kher Keep and an opponent gains control of them.",
		Then:     OldB871RohgahhPaid,
	}.Apply(NewContext(g, item))
}

// OldB871RohgahhPaid is the keyed pay branch (nothing happens) and the keyed
// decline: tap Rohgahh, if it is still on the battlefield, and every creature
// named Kobolds of Kher Keep, then the chooser names an opponent who gains
// control of them with no end (CR 611.2a).
var OldB871RohgahhPaid = PayUnlessBranches("pay-unless/rohgahh-of-kher-keep-upkeep",
	nil,
	func(ctx *Context, r game.PayUnlessAnswer) error {
		var ids []uuid.UUID
		if OnBattlefield(ctx.Game, r.Source) {
			ids = append(ids, r.Source)
		}
		named := GapB219NamedCard(oldB871KobolsName)
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.IsCreature() && c.InstanceID != r.Source && named(ctx.Game, r.Chooser, c) {
				ids = append(ids, c.InstanceID)
			}
		}
		if len(ids) == 0 {
			return nil
		}
		for _, id := range ids {
			if err := (TapTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
		}
		return ChoosePlayer{
			Chooser:  r.Chooser,
			Only:     ctx.Opponents(),
			Question: "Rohgahh of Kher Keep — choose an opponent to gain control of them",
			ThenKey:  oldB871RohgahhChosen,
			Carry:    ids,
		}.Apply(ctx)
	})

// oldB871RohgahhChosen hands every permanent still on the battlefield to the
// opponent chosen. An on-disk key: never renamed, never reused.
var oldB871RohgahhChosen = ChoosePlayerThen("option-pick/s82-old-b871-rohgahh-gives-them-away",
	func(ctx *Context, chosen uuid.UUID, carry []uuid.UUID) error {
		if chosen == uuid.Nil {
			return nil
		}
		for _, id := range carry {
			if !OnBattlefield(ctx.Game, id) {
				continue
			}
			ctx.Game.GainControlForEffect(ctx.Item.SourceCardID, id, chosen, game.IndefiniteDuration(),
				"Rohgahh of Kher Keep — an opponent gains control of it")
		}
		return nil
	})

// OldB871BloodLust is "If target creature has toughness 5 or greater, it gets
// +4/-4 until end of turn. Otherwise, it gets +4/-X until end of turn, where X is
// its toughness minus 1": toughness is read as the spell resolves.
func OldB871BloodLust(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	c, found := ctx.Game.LookupCardForEffect(id)
	if !found {
		return nil
	}
	loss := 4
	if t := c.Effective().Toughness; t < 5 {
		loss = t - 1
	}
	if loss < 0 {
		loss = 0
	}
	return BoostUntilEOT{Target: id, Power: 4, Toughness: -loss, Label: "Blood Lust — +4/-X until end of turn"}.Apply(ctx)
}

// OldB871BeforeBlockersAreDeclared is Rapid Fire's cast window, "only before
// blockers are declared": the beginning phase, the precombat main phase and the
// beginning of combat and declare attackers steps (CR 506.8b).
func OldB871BeforeBlockersAreDeclared(g *game.Game, _ uuid.UUID, _ game.Card) bool {
	if step := g.Turn.Step; step == game.StepBeginCombat || step == game.StepDeclareAttackers {
		return true
	}
	phase := game.PhaseOf(g.Turn.Step)
	return phase == game.PhaseBeginning || phase == game.PhasePrecombatMain
}

// OldB871RapidFire is "Target creature gains first strike until end of turn. If
// it doesn't have rampage, that creature gains rampage 2 until end of turn."
// Whether it has rampage is read as the spell resolves, after first strike is
// granted, through the layered abilities (any rampage N counts).
func OldB871RapidFire(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (GrantKeywordUntilEOT{Target: id, Keywords: []string{"first strike"}, Label: "Rapid Fire — first strike"}).Apply(ctx); err != nil {
		return err
	}
	c, found := ctx.Game.LookupCardForEffect(id)
	if !found {
		return nil
	}
	for _, ab := range c.Effective().Abilities {
		if _, has := game.RampageValue(ab); has {
			return nil
		}
	}
	return GrantKeywordUntilEOT{Target: id, Keywords: []string{"rampage 2"}, Label: "Rapid Fire — rampage 2"}.Apply(ctx)
}

// OldB871PumpYourNamed is "Creatures you control named <name> get +P/+T" (Rohgahh
// of Kher Keep): a layer 7c modify, the name read from the effective card
// (CR 201.2).
func OldB871PumpYourNamed(name string, power, toughness int, label string) game.StaticAbility {
	named := GapB219NamedCard(name)
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			return target.IsCreature() && target.Controller == source.Controller && named(g, source.Controller, *target)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}
