package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Whip of Erebos — Legendary Enchantment Artifact {2}{B}{B} (EDHREC
// rank 710):
//
//	"Creatures you control have lifelink.
//	 {2}{B}{B}, {T}: Return target creature card from your graveyard
//	 to the battlefield. It gains haste. Exile it at the beginning of
//	 the next end step. If it would leave the battlefield, exile it
//	 instead of putting it anywhere else. Activate only as a sorcery."
//
// Every clause is machinery that exists:
//
//   - Lifelink is a Layer 6 grant to creatures you control.
//   - The ability is a sorcery-speed CR 602 ability (SorcerySpeed)
//     with a mana and a tap component and a graveyard target clause.
//   - Haste is GrantKeywordUntilEOT pinned to the returned instance.
//   - "Exile it at the beginning of the next end step" is a delayed
//     trigger carrying the card as its payload (the Waterbender's
//     Restoration shape).
//   - "If it would leave the battlefield, exile it instead" is a
//     replacement pinned to the returned OBJECT that redirects any
//     battlefield exit of it to exile — so sacrificing the whipped
//     creature in response to the end-step trigger does NOT put it
//     back in the graveyard for a second whip. Without this clause the
//     card would be stronger than printed; with it, the loop is closed
//     as printed.
//
// Both sandbox gaps this card used to declare are closed:
//
//   - CLOSED — a BOUNCE used to bypass the redirect.
//     BounceToHandForEffect now moves the card through
//     routeCardToZoneLocked / executeZoneRouteLocked, the shared exit
//     primitive #539 gave every mover (destroy, sacrifice, bounce,
//     tuck, mill, counter, fizzle), so it runs the same CR 614 window
//     destroy and sacrifice always did. A whipped creature bounced to
//     hand in response is redirected to exile, same as any other
//     exit. See TestB06WhipOfErebosExilesInsteadOfBouncing.
//   - CLOSED (#1591) — the redirect used to live in a turn-scoped
//     registry swept at cleanup, so a creature whose end-step exile
//     was countered (Stifle, #1211/#1223) survived the turn without
//     it and could die into the graveyard for a second whip. It is a
//     ScopedEffect record now (ADR 0041 phase 3 tier 3b), indefinite
//     and pinned to the returned object: it lasts exactly as long as
//     that object is on the battlefield, which is what the printed
//     clause says. See TestWhipRedirectOutlivesACounteredExile.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "53987a39-c18c-4c13-b1ea-fd1b2a369f9e",
		Name:         "Whip of Erebos",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer:          game.Layer6Ability,
			Label:          "Creatures you control have lifelink.",
			GrantsKeywords: []string{"lifelink"}, // #7498, ADR 0242
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				if !effects.EotHasAbility(c.Abilities, "lifelink") {
					c.Abilities = append(c.Abilities, "lifelink")
				}
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:        "{2}{B}{B}, {T}: Return target creature card from your graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end step. If it would leave the battlefield, exile it instead. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{2}{B}{B}"), effects.TapCost()),
			Targets:      effects.TargetCreatureInYourGraveyard(),
			SorcerySpeed: true,
			// #7901: a return for the turn, priced as unearth is.
			Purpose: effects.ForTargets(effects.ReanimatesForTurn(0)),
			Effect:  b06WhipReanimate,
		}},
	})
}

// b06WhipReanimate is the ability body: return, haste, schedule the
// exile, and pin the leaves-the-battlefield redirect to the instance.
func b06WhipReanimate(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	ctx := effects.NewContext(g, item)
	id := item.Targets[0].ID
	if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
		return err
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	if err := (effects.GrantKeywordUntilEOT{
		Target:   id,
		Keywords: []string{"haste"},
		Label:    "Whip of Erebos — the returned creature has haste",
	}).Apply(ctx); err != nil {
		return err
	}
	if err := (effects.ScheduleDelayedTrigger{
		Label: "Whip of Erebos — exile the returned creature",
		Cards: []uuid.UUID{id},
		Body:  effects.ExileListedCardsBody,
	}).Apply(ctx); err != nil {
		return err
	}
	// #1221: shared with unearth, which prints the same clause. See
	// exile_instead_of_leaving.go — the caveats below are the
	// helper's, and every card built on it inherits them.
	effects.ExileInsteadOfLeavingBattlefield(g, id, item.Controller,
		"Whip of Erebos: if it would leave the battlefield, exile it instead")
	return nil
}
