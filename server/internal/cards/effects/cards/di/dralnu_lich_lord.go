package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dralnu, Lich Lord — Legendary Creature — Zombie Wizard {3}{U}{B}, 3/3
// (Time Spiral, #5596):
//
//	"If damage would be dealt to Dralnu, sacrifice that many permanents
//	 instead.
//	 {T}: Target instant or sorcery card in your graveyard gains flashback
//	 until end of turn. The flashback cost is equal to its mana cost."
//
// The first line is a damage replacement whose replacing event is the
// sacrifice (ReplaceDamageDealtTo, ThenInstead): Dralnu is never dealt the
// damage, so it never dies of it and a lifelink or deathtouch source gets
// nothing from it (CR 614.1a), and "damage can't be prevented" does not
// stop it — it is not a prevention effect. Several sources dealing damage
// to Dralnu at once (combat) are one sacrifice of the total. Its
// controller sacrifices that many permanents of their choice, Dralnu
// itself among them if they like; with fewer, they sacrifice all they have
// (CR 701.21a).
//
// The second is Snapcaster Mage's grant on a tap ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35ab189a-adc8-48d6-82d2-53eb56a4d5e4",
		Name:         "Dralnu, Lich Lord",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{DamageSacrificesPermanents: true}, // #7727
		Replacements: []game.ReplacementEffect{
			effects.ReplaceDamageDealtTo(effects.PreventionStatic{
				To:    effects.ToThisCreature,
				Then:  dralnuSacrificeBody,
				Label: "Dralnu, Lich Lord — if damage would be dealt to it, sacrifice that many permanents instead",
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Target instant or sorcery card in your graveyard gains flashback until end of turn. The flashback cost is equal to its mana cost.",
			Cost:  effects.TapCost(),
			Targets: effects.TargetCardInGraveyard("target instant or sorcery card in your graveyard",
				effects.YouOwn(), effects.Or(effects.Instant(), effects.Sorcery())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ts := ctx.LegalTargets()
				if len(ts) == 0 {
					return nil
				}
				return effects.GrantFlashbackToCard{
					Target: ts[0].ID,
					Label:  "Flashback — its mana cost (Dralnu, Lich Lord)",
				}.Apply(ctx)
			},
		}},
	})
}

// dralnuSacrificeBody is "sacrifice that many permanents": the controller
// of Dralnu as the damage would have been dealt chooses. An on-disk key:
// never renamed, never reused.
var dralnuSacrificeBody = game.DelayedBody("dralnu-lich-lord/sacrifice-that-many", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	if p.Amount <= 0 {
		return nil
	}
	g.PlayerSacrificesNForEffect(item.SourceCardID, item.Controller, effects.SacrificeSpec("a permanent", effects.Permanent()),
		"Dralnu, Lich Lord — sacrifice that many permanents", p.Amount)
	return nil
})
