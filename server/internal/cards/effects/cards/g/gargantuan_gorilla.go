package cardsg

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gargantuan Gorilla — Creature — Ape {4}{G}{G}{G}, 7/7 (Alliances, S82 seam
// pay-unless-sacrificed-object, #5458, #5634):
//
//	"At the beginning of your upkeep, you may sacrifice a Forest. If you
//	 sacrifice a snow Forest this way, this creature gains trample until end
//	 of turn. If you don't sacrifice a Forest, sacrifice this creature and it
//	 deals 7 damage to you.
//	 {T}: This creature deals damage equal to its power to another target
//	 creature. That creature deals damage equal to its power to this
//	 creature."
//
// The upkeep is Elder Spawn's sacrifice-or-else with a Forest as the payment
// (CR 118.12). The pay branch is handed the Forest the payment gave
// (PayUnlessAnswer.Sacrificed, #5634) and reads it as it last existed on the
// battlefield (CR 608.2h): a snow Forest gives the Gorilla trample until end
// of turn. On the decline, or with no Forest to give, the Gorilla is
// sacrificed and, as it last existed, deals 7 damage to you. The {T} ability
// is Karplusan Yeti's mutual blows aimed at another creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8314bdf5-1539-4215-949e-f46584cb43bb",
		Name:         "Gargantuan Gorilla",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Gargantuan Gorilla — you may sacrifice a Forest; a snow Forest gives it trample, no Forest sacrifices it and it deals 7 damage to you", gargantuanGorillaUpkeep),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals damage equal to its power to another target creature. That creature deals damage equal to its power to this creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.TapCost(),
			Targets: effects.Another(effects.TargetCreature("another target creature")),
			Effect:  effects.S82OldB432MutualDamage,
		}},
	})
}

func gargantuanGorillaUpkeep(g *game.Game, item *game.StackItem) error {
	if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	pay := effects.SacrificePayment(1, "Forest", "Forests", effects.QuerySubtype("Forest"))
	return effects.UpkeepPayUnless{
		Chooser:  item.Controller,
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Gargantuan Gorilla — sacrifice a Forest (a snow Forest gives it trample), or sacrifice Gargantuan Gorilla and take 7 damage?",
		Else:     gargantuanGorillaBranches,
	}.Apply(effects.NewContext(g, item))
}

// gargantuanGorillaBranches are the upkeep's two answers: a sacrificed snow
// Forest gives the Gorilla trample until end of turn; no Forest sacrifices it
// and it deals 7 damage to you. An on-disk key: never renamed, never reused.
var gargantuanGorillaBranches = effects.PayUnlessBranches("pay-unless/s82-seam-gargantuan-gorilla",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		for _, ref := range r.Sacrificed {
			info, ok := ctx.Game.PermanentForEffect(ref)
			if !ok || !gargantuanGorillaSnowForest(info.Characteristic) {
				continue
			}
			return effects.GrantKeywordUntilEOT{Target: r.Source, Keywords: []string{"trample"}, Label: "Gargantuan Gorilla — trample"}.Apply(ctx)
		}
		return nil
	},
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if err := (effects.SacrificePermanent{Target: r.Source}).Apply(ctx); err != nil {
			return err
		}
		return effects.DealDamage{Source: r.Source, Target: r.Chooser, Amount: 7}.Apply(ctx)
	})

// gargantuanGorillaSnowForest reports whether a permanent, as it was on the
// battlefield, was a snow Forest.
func gargantuanGorillaSnowForest(c game.Characteristic) bool {
	snow, forest := false, false
	for _, s := range c.Supertypes {
		snow = snow || strings.EqualFold(s, "snow")
	}
	for _, s := range c.Subtypes {
		forest = forest || strings.EqualFold(s, "Forest")
	}
	return snow && forest
}
