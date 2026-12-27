package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Alela, Cunning Conqueror — Legendary Creature — Faerie Warlock
// {2}{U}{B}, 2/4 (EDHREC rank 3466):
//
//	"Flying
//	 Whenever you cast your first spell during each opponent's turn,
//	 create a 1/1 black Faerie Rogue creature token with flying.
//	 Whenever one or more Faeries you control deal combat damage to a
//	 player, goad target creature that player controls."
//
// The flash deck's commander: a Faerie for every opponent's turn you
// act on, and the flock turns the table against whoever it hits.
// The cast trigger is Wavebreak Hippocamp's condition
// (b22FirstSpellOnAnOpponentsTurn) making the Faerie Rogue. The
// damage trigger is "one or more … to a player": the engine emits
// one EventDealDamage per creature, so the first Faerie to connect
// with a given player fires it and the rest of that damage step's
// Faeries aimed at the SAME player are declined as later events of
// the same batch, while a Faerie connecting with a second player is
// its own occurrence — OncePerBatchPerPlayer, the CR 603.2c key with
// its player dimension (#784; see docs/adding-cards.md). That is what makes
// the printed per-player target clause work: each hit player's
// trigger goads a creature THAT player controls. Alela herself is a
// Faerie and counts.
//
// The goad is the engine's goad: this trigger adds the controller's
// goad to the S10 goad marker, and the engine ends it as the
// controller's next turn begins, which is "until your next turn"
// (CR 701.15a, game/goad.go). Since
// #1571 the engine enforces it — the goaded creature attacks each
// combat if able and attacks a player other than Alela's controller
// if able (CR 701.15b), judged with every other CR 508.1d requirement
// (game/attack_requirements.go). The
// target clause is Trygon Predator's shape, ControlledByThatPlayer
// (#3946): it is judged against the player the firing Faerie hit, as
// named by the trigger's own event (which also covers the Faerie Rogue
// tokens Alela makes, the commonest thing to connect and then trade).
//
// A creature already goaded by someone else keeps that goad too: since
// #1598 the marker holds every goader (Card.Goads), each ending as its
// own goader's next turn begins, so the creature must attack a player
// who goaded it neither time if it can (CR 701.15c). That was this
// card's last caveat.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1cae5752-b4af-4a8f-8c8c-2493e163083b",
		Name:            "Alela, Cunning Conqueror",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B22FirstSpellOnAnOpponentsTurn(ev, source, g)
			}, "Alela, Cunning Conqueror — create a 1/1 black Faerie Rogue with flying", effects.B33CreateTokenBody(effects.FaerieRogueToken)),
			{
				OncePerBatch: true,
				BatchKey:     effects.PerPlayer,
				Watches:      []game.EventKind{game.EventDealDamage},
				DamageWatch:  game.DamageWatch{CombatOnly: true},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.B33FaerieYouControlDealtCombatDamageToPlayer(ev, source, g)
				},
				Targets: effects.ControlledByThatPlayer(effects.TargetCreature("target creature that player controls")),
				Key:     effects.B33AlelaGoadLabel,
				Effect:  effects.B33AlelaGoadChosen,
			},
		},
	})
}
