package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Corpseweaver Prodigy — Creature — Treefolk Warlock {2}{B}, 2/4 (Alchemy):
//
//	"Deathtouch
//	 If a creature an opponent controls would die, exile it instead.
//	 Infusion — At the beginning of your second main phase, if you gained
//	 life this turn, conjure a card named Bridge from Below into your
//	 graveyard."
//
// The exile is Misery's Shadow's replacement (CR 614.1, 700.4). Infusion is
// an ability word (CR 207.2c): an intervening "if" (CR 603.4) over the turn's
// life gained. A card conjured into a graveyard is put there from no zone;
// Bridge from Below is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "077885dc-3a88-4ad4-bd5d-bf709aa71e8d",
		Name:            "Corpseweaver Prodigy",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Replacements: []game.ReplacementEffect{{
			Watches:     []game.EventKind{game.EventZoneMove},
			AppliesTo:   effects.RfOpponentCreatureWouldDie,
			DiesOnly:    true, // #10346: only a death
			StopsDeaths: game.DeathStop{Whose: game.DeathStopOpponents},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.NewZone = game.ZoneExile
				ev.NewZoneOwner = uuid.Nil
				return nil
			},
			Modification: game.ModifyExileInstead(),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Corpseweaver Prodigy: exile instead of dying",
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you gained life this turn",
				func(g *game.Game, you uuid.UUID) bool { return effects.B15LifeGainedThisTurn(g, you) > 0 },
				effects.AtYourSecondMainPhase("Corpseweaver Prodigy — Infusion: conjure a card named Bridge from Below into your graveyard",
					effects.Do(effects.CheckConjure("Corpseweaver Prodigy",
						effects.Conjure{Names: []string{"Bridge from Below"}, Zone: game.ZoneGraveyard})))),
		},
	})
}
