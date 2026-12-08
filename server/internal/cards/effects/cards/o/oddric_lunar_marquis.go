package cardso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oddric, Lunar Marquis — Legendary Creature — Human Soldier {2}{B}, 3/3
// (Mystery Booster 2, S82 seam S10-14, #6479):
//
//	"At the beginning of each combat, creatures you control gain banding
//	 until end of turn if a creature you control has banding. The same is
//	 true for changeling, devoid, fear, flanking, horsemanship, ingest,
//	 intimidate, landwalk, shroud, tantrum, wither, and the activated
//	 ability "Sacrifice this creature: Add {C}.""
//
// One trigger at the beginning of every combat, each player's. As it
// resolves it reads, for each listed ability, whether a creature you
// control has it then (the "if" is not an intervening one: it follows the
// effect, so it is read on resolution only), and gives every creature you
// control then each ability that passed, until end of turn (CR 611.2c: the
// affected set is fixed as it resolves). Every keyword is read through the
// layered view, so a granted one counts and a lost one does not.
//
//   - Landwalk is every landwalk ability a creature you control has, each
//     its own kind (islandwalk, nonbasic landwalk, snow swampwalk, ...):
//     each kind any creature has is given to all of them.
//   - Flanking and ingest are engine keyword triggers (game/flanking.go,
//     game/ingest.go), cumulative (CR 702.25b, 702.115b): a creature that
//     already has one gains a second instance, as the printed text gives.
//   - Changeling is every creature type in layer 4 (docs/adding-cards.md
//     "Changeling"), so the grant carries the layer-4 fact beside the
//     keyword, at the grant's timestamp.
//   - "Sacrifice this creature: Add {C}." is the Eldrazi Spawn and Scion
//     mana ability: a mana row whose only cost is sacrificing this creature
//     and that adds {C}. It is granted as this card's bundle.
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): a creature granted devoid is colourless from the grant's
// timestamp (a layer-5 "is colourless" in the same effect as the keyword),
// and ingest is a grantable keyword (game/ingest.go).
func init() {
	const name = "Oddric, Lunar Marquis"
	effects.Register(effects.Spec{
		OracleID:        "99db3404-1b0e-4d31-8781-b12b01ee68f6",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"A creature that gains devoid this way is colorless from then on this turn, over earlier color-changing effects."},
		Grants:          []effects.AbilityGrant{oddricSacrificeManaGrant()},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfEachCombat(name+" — creatures you control gain each listed ability a creature you control has until end of turn",
				oddricShare),
		},
	})
}

// oddricSacrificeManaKey names the bundle "Sacrifice this creature: Add
// {C}." an on-disk identity, never renamed or reused.
const oddricSacrificeManaKey = "oddric-lunar-marquis/sacrifice-add-c"

func oddricSacrificeManaGrant() effects.AbilityGrant {
	return effects.AbilityGrant{
		Key:  oddricSacrificeManaKey,
		Mana: []effects.ManaAbility{{Cost: effects.ManaAbilityCost{Sacrifice: true}, Produced: "{C}", Label: "Sacrifice this creature: Add {C}"}},
		Text: "Sacrifice this creature: Add {C}.",
	}
}

// oddricKeywords are the listed keywords other than landwalk, in printed
// order.
var oddricKeywords = []string{
	game.KeywordBanding, game.KeywordChangeling, game.KeywordDevoid, "fear", game.KeywordFlanking,
	"horsemanship", game.KeywordIngest, "intimidate", "shroud", game.KeywordTantrum, game.KeywordWither,
}

// oddricIsSacrificeAddColorless reports whether a mana row is
// "Sacrifice this creature: Add {C}." exactly: sacrificing the source is its
// only cost and it adds {C} with no condition, rider or restriction.
func oddricIsSacrificeAddColorless(a game.ManaAbilityShape) bool {
	return a.SacrificeCost && a.Produced == "{C}" && !a.TapCost && !a.UntapCost && a.ManaCost == "" &&
		a.SacrificeOther == nil && a.TapOthers == nil && a.LifeCost == 0 && a.EnergyCost == 0 && !a.ExertCost &&
		a.RemoveCounters == nil && a.AddCounter == nil && a.DiscardCards == nil && a.ExileCards == nil &&
		a.RevealCards == nil && len(a.Either) == 0 && !a.Forage && a.ExilePermanents == nil && !a.ExileSelf &&
		!a.ReturnSelf && a.Condition == nil && a.ProducedFunc == nil && a.ProducedForPaid == nil &&
		len(a.Restrictions) == 0 && a.RestrictionsFunc == nil && a.Rider == nil && a.PreRider == nil &&
		!a.Exhaust && !a.OncePerTurn && !a.AnyPlayer && a.Random == nil
}

// oddricShare is the trigger's resolution.
func oddricShare(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	you := ctx.Controller()
	var mine []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.IsCreature() {
			mine = append(mine, c)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	var kws []string
	for _, kw := range oddricKeywords {
		for i := range mine {
			if game.HasKeyword(&mine[i], kw) {
				kws = append(kws, kw)
				break
			}
		}
	}
	sacMana := false
	for i := range mine {
		for _, tok := range game.AbilityTokensOf(&mine[i]) {
			if game.IsLandwalkToken(tok) && !containsString(kws, tok) {
				kws = append(kws, tok)
			}
		}
		for _, a := range game.ManaAbilitiesOf(&mine[i]) {
			if oddricIsSacrificeAddColorless(a) {
				sacMana = true
			}
		}
	}
	if len(kws) == 0 && !sacMana {
		return nil
	}
	var mods []game.Mod
	if len(kws) > 0 {
		mods = append(mods, game.AddKeywordsMod(kws...))
	}
	if containsString(kws, game.KeywordChangeling) {
		mods = append(mods, game.AllCreatureTypesMod())
	}
	if containsString(kws, game.KeywordDevoid) {
		// The Q23 reading: colourless from the grant's timestamp.
		mods = append(mods, game.SetColorsMod())
	}
	if sacMana {
		mods = append(mods, game.GrantAbilitiesMod(oddricSacrificeManaKey))
	}
	ids := make(map[uuid.UUID]bool, len(mine))
	for _, c := range mine {
		ids[c.InstanceID] = true
	}
	return effects.UntilEndOfTurn(ctx, uuid.Nil, func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return ids[c.InstanceID] },
		"Oddric, Lunar Marquis — shared abilities until end of turn", mods...)
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
