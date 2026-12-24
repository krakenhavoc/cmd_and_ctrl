package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hedonist's Trove — Enchantment {5}{B}{B} (Commander 2019, #5517):
//
//	"When this enchantment enters, exile target opponent's graveyard.
//	 You may play lands from among cards exiled with this enchantment.
//	 You may cast spells from among cards exiled with this enchantment.
//	 You can't cast more than one spell this way each turn."
//
// The enters ability exiles the whole graveyard at once, LINKED to this
// object (CR 607.2a, ExileTargetPlayersGraveyardLinked). The next two
// abilities are STANDING permissions (ADR 0066) derived off the
// battlefield on every query, so they end the moment the Trove leaves, and
// a new Trove is a new object with no claim on its earlier self's cards
// (CR 400.7). Both read "exiled with this enchantment" as ExiledWithSource.
//
//   - Lands: LandsOnly, with no budget. Each land played this way still
//     uses one of the turn's land plays and keeps a land's own timing
//     (CR 305.1, 305.2).
//   - Spells: CastOnly, budgeted with Serra Paragon's one-use PerType
//     (PermissionTypePermanent, which every cast spends), kept per Trove
//     object on the turn tally. "You can't cast more than one spell this
//     way each turn" is that budget: a second spell from among the cards
//     is refused for the rest of the turn, a land play never spends it,
//     and a second Trove gives its own spell. The spell is cast for its
//     own costs and at its own timing.
//
// No simplification.
func init() {
	enters := effects.WhenThisEnters("Hedonist's Trove — exile target opponent's graveyard", effects.ExileTargetPlayersGraveyardLinked)
	enters.Targets = effects.TargetPlayer("target opponent", effects.Opponent())
	enters.Purpose = game.Purpose{ExilesTargetGraveyard: true}
	effects.Register(effects.Spec{
		OracleID:     "9d5f712a-d46c-4d7e-8fea-45fdadb458df",
		Name:         "Hedonist's Trove",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{enters},
		CastPermissions: []game.CastPermission{
			{
				Zone:   game.ZoneExile,
				Filter: game.PermissionFilter{ExiledWithSource: true, LandsOnly: true},
				Label:  "Play a land from among cards exiled with Hedonist's Trove",
			},
			{
				Zone:     game.ZoneExile,
				Filter:   game.PermissionFilter{ExiledWithSource: true, NonLandOnly: true},
				CastOnly: true,
				PerType:  []string{game.PermissionTypePermanent},
				Label:    "Cast a spell from among cards exiled with Hedonist's Trove (one each turn)",
			},
		},
	})
}
