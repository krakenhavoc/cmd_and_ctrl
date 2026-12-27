package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Solphim, Mayhem Dominus — 5/4 Legendary Creature — Phyrexian
// Horror for {2}{R}{R}:
//
//	"If a source you control would deal noncombat damage to an
//	 opponent or a permanent an opponent controls, it deals double
//	 that damage to that player or permanent instead.
//	 {1}{R/P}{R/P}, Discard two cards: Put an indestructible counter
//	 on Solphim."
//
// Angrath's Marauders' doubler with two restrictions the Marauders
// lack: noncombat only, and opponents only. Both are expressible —
// `ReplacementEvent.IsCombatDamage` and a controller check on the
// damage target — so this is the narrower, more accurate version of
// a shape the catalog already proved.
//
// Doubling every Fireweaver ping and every Magmakin trigger is what
// this deck wants it for; it deliberately does nothing for the
// Pirates' combat damage.
//
// The activated ability's two gaps have both closed since this card
// first shipped. The {R/P} half was answered by #917
// (ActivateAbilityParams.PhyrexianLife, CR 602.2b, 2 life each per
// pip); the DISCARD component landed with #660's AbilityCost.DiscardCards
// (DiscardN). The counter it places is CR 122.1b: an indestructible
// counter grants indestructible for as long as it's there, and the
// engine reads it itself (ADR 0101), so the card declares nothing for
// it.
func init() {
	Register(Spec{
		OracleID:     "895f23a2-55b7-4cc0-8939-2efaaf097e6f",
		Name:         "Solphim, Mayhem Dominus",
		Completeness: CompletenessFull,
		Activated: []ActivatedAbility{{
			Label:   "{1}{R/P}{R/P}, Discard two cards: Put an indestructible counter on Solphim, Mayhem Dominus.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    Plus(ManaCost("{1}{R/P}{R/P}"), DiscardN(2, "two cards")),
			Effect:  PutIndestructibleCounterOnSource(),
		}},
		Replacements: []game.ReplacementEffect{{
			Watches:   []game.EventKind{game.EventDealDamage},
			RowLabel:  "Noncombat damage your sources would deal to an opponent or their permanents is doubled.",
			AppliesTo: NoncombatDamageFromYourSourceToAnOpponent,
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount *= 2
				return nil
			},
			Modification: game.ModifyMultiply(2),
			Label:        "Solphim, Mayhem Dominus: double that damage",
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
		}},
	})
}

// noncombatDamageFromYourSourceToAnOpponent is the AppliesTo of "if a
// source you control would deal noncombat damage to an opponent or a
// permanent an opponent controls" (Solphim, Artist's Talent's level 3).
func NoncombatDamageFromYourSourceToAnOpponent(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
	if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.IsCombatDamage {
		return false
	}
	if !DamageSourceControlledBy(ev, g, src.Controller) {
		return false
	}
	return DamageHitsAnOpponentOf(ev, g, src.Controller)
}

// damageHitsAnOpponentOf reports whether the damage target is a
// player other than `you`, or a permanent someone else controls.
// The target ID is a player or a card and the kind isn't recorded,
// so this resolves it as a player first and falls back to a card
// lookup — the same disambiguation the damage emitter uses.
func DamageHitsAnOpponentOf(ev *game.ReplacementEvent, g *game.Game, you uuid.UUID) bool {
	if ev.DamageTarget == uuid.Nil {
		return false
	}
	if p := g.PlayerByIDForEffect(ev.DamageTarget); p != nil {
		return PlayerIsAnOpponent(g, you, p.ID)
	}
	c, ok := g.LookupCardForEffect(ev.DamageTarget)
	return ok && PlayerIsAnOpponent(g, you, c.Controller)
}
