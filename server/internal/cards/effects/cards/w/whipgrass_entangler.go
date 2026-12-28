package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Whipgrass Entangler — Creature — Human Cleric {2}{W}, 1/3 (Legions, #5609):
//
//	"{1}{W}: Until end of turn, target creature gains "This creature can't
//	attack or block unless its controller pays {1} for each Cleric on the
//	battlefield.""
//
// The gained ability is an ability bundle granted until end of turn
// (GrantAbilitiesFor) that carries an attack tax and a block tax on the
// creature itself (AbilityGrant.AttackTaxes / BlockTaxes, CR 508.1h and
// 509.1d). The creatures of the type are counted, on every side of the
// table, when the attack or block is priced; with none the creature attacks
// and blocks for free. Activated twice it has the ability twice and pays
// twice. A creature that loses its abilities loses this one too (CR 613.1f).
//
// "Cleric" is a word of the Entangler's text, so a text-changing effect on
// the Entangler changes the ability it grants (CR 612.2); once granted, a
// text change on the recipient cannot reach it (CR 612.3). So there is one
// bundle per creature type, and the resolving ability grants the one its
// text names (ctx.TextSubtype).
const whipgrassGrantPrefix = "whipgrass-entangler/tax/"

func init() {
	grants := make([]effects.AbilityGrant, 0, len(game.AllCreatureTypes))
	for _, t := range game.AllCreatureTypes {
		grants = append(grants, whipgrassTaxGrant(t))
	}
	effects.Register(effects.Spec{
		OracleID:     "098bbee7-df65-4167-9c65-ffa14fc0c6cc",
		Name:         "Whipgrass Entangler",
		Completeness: effects.CompletenessFull,
		Grants:       grants,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}: Until end of turn, target creature gains \"This creature can't attack or block unless its controller pays {1} for each Cleric on the battlefield.\"",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.ManaCost("{1}{W}"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				t, ok := game.CanonicalCreatureType(ctx.TextSubtype("Cleric"))
				if !ok {
					return nil
				}
				return effects.GrantAbilitiesFor{
					Target: target,
					Keys:   []string{whipgrassGrantPrefix + t},
					Label:  "Whipgrass Entangler — until end of turn, it can't attack or block unless its controller pays {1} for each " + t,
				}.Apply(ctx)
			},
		}},
	})
}

// whipgrassTaxGrant is the gained ability for one creature type.
func whipgrassTaxGrant(tribe string) effects.AbilityGrant {
	text := "This creature can't attack or block unless its controller pays {1} for each " + tribe + " on the battlefield."
	count := func(g *game.Game, viewer uuid.UUID) string {
		n := 0
		for _, c := range g.BattlefieldCardsForEffect() {
			if !g.SeesForEffect(viewer, &c) {
				continue
			}
			if c.HasSubtype(tribe) {
				n++
			}
		}
		return effects.GenericMana(n)
	}
	return effects.AbilityGrant{
		Key: whipgrassGrantPrefix + tribe,
		AttackTaxes: []game.AttackTax{{
			Label:      text,
			OnAttacker: true,
			AppliesTo:  effects.SelfAttacker,
			ManaCost:   func(q game.AttackTaxQuery) string { return count(q.Game, q.Source.Controller) },
		}},
		BlockTaxes: []game.BlockTax{{
			Label:     text,
			AppliesTo: game.BlockedBySelf,
			ManaCost:  func(q game.BlockTaxQuery) string { return count(q.Game, q.Source.Controller) },
		}},
		Text: text,
	}
}
