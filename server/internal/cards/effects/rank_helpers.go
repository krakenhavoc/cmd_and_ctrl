package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rank_helpers.go — shared pieces of the Rank cards (S82 seam S7-21,
// game/rank.go, batch f236). A rank sits in its owner's command zone as a
// vanguard does: its statics, triggers and replacements work from there
// with no zone declaration, and its activated abilities declare RankZone.

// RankZone is the zone a rank's activated abilities function from.
var RankZone = []game.ZoneKind{game.ZoneCommand}

// PreventFirstDamageToYouEachTurn is "Prevent the first N damage that
// would be dealt to you each turn" (Navigator's Evasive Maneuvers): a
// prevention static (CR 615.1a) on damage to the source's controller whose
// budget is N each turn (game.ReplacementEffect.BudgetPerTurn,
// budgeted_shields.go shape 5). It works from the command zone, prevents
// up to N in all each turn across as many damage events as it takes, and
// when several sources' damage at once is more than what is left, its
// controller divides it (CR 615.7). The row declares no Replace: the apply
// loop prevents within the budget and records what it spent.
func PreventFirstDamageToYouEachTurn(n int, label, rowLabel string) game.ReplacementEffect {
	eff := game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,                          // CR 615.1a
		PreventionNames: game.PreventionNamesRecipient, // CR 801.13b
		BudgetPerTurn:   n,
		Controller:      func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:           label,
		RowLabel:        rowLabel,
	}
	shape := eff
	eff.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget != src.Controller {
			return false
		}
		return g.StaticBudgetLeftLocked(src, shape) > 0 && g.StaticBudgetOpenToLocked(src, ev)
	}
	return eff
}

// RevealUntilNonlandMayCastFree is "Reveal cards from the top of your
// library until you reveal a nonland card. You may cast that card without
// paying its mana cost." (Chief Engineer's Miracle Worker) for `player`:
// the revealed cards stay where they are (nothing tells them to move), and
// the nonland card may be cast from the library during this resolution
// (CR 608.2g). A library with no nonland card reveals everything and
// offers nothing.
func RevealUntilNonlandMayCastFree(ctx *Context, player uuid.UUID, name string) error {
	g := ctx.Game
	_, hit := RevealUntil(ctx, player, func(c game.Card) bool { return !c.IsLand() },
		name+" — reveal until a nonland card")
	if hit == uuid.Nil {
		return nil
	}
	perm := game.CastPermission{
		Player:     player,
		Zone:       game.ZoneLibrary,
		Duration:   g.UntilEndOfTurnDuration(),
		Cost:       "{0}",
		Timing:     game.TimingFlash,
		CastOnly:   true,
		Source:     ctx.Source(),
		SourceName: name,
		Label:      name + " — cast it without paying its mana cost",
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      player,
		Source:       ctx.Source(),
		Reason:       name,
		Cards:        []uuid.UUID{hit},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Don't cast it",
	})
	return nil
}

// RemoveAllAttackingCreaturesFromCombat is "Remove all attacking creatures
// from combat." (Head of Security's Confine to Quarters): every creature
// attacking as the ability resolves, whoever controls it (CR 506.4).
func RemoveAllAttackingCreaturesFromCombat(ctx *Context) error {
	for _, id := range AttackingCreatures(ctx.Game) {
		if err := ctx.Game.RemoveFromCombatForEffect(id); err != nil && err != game.ErrNotInCombat {
			return err
		}
	}
	return nil
}

// AttackingNontokenCreaturesYouControlGetPower is "Attacking nontoken
// creatures you control get +N/+0." (Head of Security's Weapons Hot).
func AttackingNontokenCreaturesYouControlGetPower(n int) game.StaticAbility {
	return game.StaticAbility{
		Label:                    "Attacking nontoken creatures you control get " + SignedPT(n, 0) + ".",
		Layer:                    game.Layer7PT,
		SubLayer:                 game.SubLayer7C_Modify,
		DependsOnAttackingStatus: true,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.IsCreature() && !IsToken(*target) && target.Controller == source.Controller && target.AttackingTarget != uuid.Nil
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += n
		},
	}
}
