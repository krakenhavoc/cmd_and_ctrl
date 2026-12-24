package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Totem — Artifact {3} (Time Spiral, #5596):
//
//	"{T}: Add {B}.
//	 {2}{B}: This artifact becomes a 5/5 black Phyrexian Horror artifact
//	 creature with trample until end of turn.
//	 Whenever this permanent is dealt damage, if it's a creature, sacrifice that
//	 many permanents."
//
// A mana ability, an animation (it stays an artifact; creature type, colour,
// 5/5 and trample, until end of turn, pinned to this object, CR 400.7), and
// Phyrexian Negator's damage watch: the trigger waits for the damage to finish
// (AtBatchEnd) and reads the TOTAL the Totem was dealt. The "if it's a
// creature" is an intervening "if" (CR 603.4): it is checked when the damage is
// dealt, and again as the ability resolves, reading the Totem as it last existed
// if it has left (CR 608.2h). The sacrificing player chooses the permanents; the
// Totem itself may be among them.
//
// No simplification.
func init() {
	const label = "Phyrexian Totem — sacrifice that many permanents"
	effects.Register(effects.Spec{
		OracleID:     "65afedc9-9446-4417-8576-807279061342",
		Name:         "Phyrexian Totem",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{B}",
			Label:    "Add {B}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{B}: This artifact becomes a 5/5 black Phyrexian Horror artifact creature with trample until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{2}{B}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				self := item.SourceCardID
				mods := append([]game.Mod{
					game.AddTypesMod("Creature"),
					game.AddSubtypesMod(ctx.TextSubtypes("Phyrexian", "Horror")...),
					game.SetColorsMod(ctx.TextColors("B")...),
					game.AddKeywordsMod("trample"),
				}, game.SetBasePTMods(5, 5)...)
				return effects.ScopedEffectFor{
					Target:   self,
					Mods:     mods,
					Duration: g.PinnedTo(g.UntilEndOfTurnDuration(), self),
					Label:    "Phyrexian Totem — a 5/5 black Phyrexian Horror artifact creature with trample until end of turn",
				}.Apply(ctx)
			},
		}},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B35SelfWasDealtDamage(ev, source) && isCreatureNow(source)
			},
			Key:        label,
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				ctx := effects.NewContext(g, item)
				ref, ok := ctx.SourceRef()
				if !ok {
					return nil
				}
				if info, found := g.PermanentForEffect(ref); !found || !characteristicIsCreature(info.Characteristic) {
					return nil
				}
				effects.B17PlayerSacrificesN(g, item.SourceCardID, item.Controller, item.Trigger.Event.Amount, "Phyrexian Totem — sacrifice a permanent")
				return nil
			},
		}},
	})
}

func isCreatureNow(c *game.Card) bool { return characteristicIsCreature(c.Effective()) }

func characteristicIsCreature(ch game.Characteristic) bool {
	for _, t := range ch.Types {
		if t == "Creature" {
			return true
		}
	}
	return false
}
