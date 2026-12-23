package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f003_helpers.go — shared shapes of the S82 gap7 batch f003
// planes (March of the Machine Commander, #6479). A file of its own, so
// concurrent batches never collide. No init.

// F003WheneverYouRollThePlanarDie is "Whenever you roll the planar die,
// <effect>" (Ten Wizards Mountain): any face of a planar die roll by the
// source's controller (CR 901.9), blank, chaos and planeswalk alike. An
// effect's "chaos ensues" is not a roll (CR 311.7) and does not trigger
// it, nor does an ordinary die roll (it has no planar face).
func F003WheneverYouRollThePlanarDie(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventRollDie, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.PlanarFace != "" && ev.Actor == source.Controller
	}, label, effect)
}

// F003CreatureDealsDamageToPlayersForTheFirstTimeThisTurn is Stensia's
// "Whenever a creature deals damage to one or more players for the first
// time each turn, put a +1/+1 counter on it." Any creature, any player's,
// combat or noncombat damage.
//
// "For the first time each turn" is per OBJECT (CR 400.7): the creature
// as it deals this damage has dealt no damage to a player this turn
// before this event batch. TurnTally.DamagedPlayers records every damage
// event dealt to a player by its source object, so the creature's records
// are counted against its damage events to players in this batch; the
// tally listener runs before the harvester, so both counts include this
// event. A creature that left and came back is a new object with no
// records. "One or more players" is one trigger per creature per batch
// (OncePerBatch keyed on the creature, CR 603.2c), so a creature that
// hits two players at once triggers once. The creature is the trigger's
// subject (SubjectIsEventSource), so "it" is that object: one that has
// left the battlefield by resolution gets no counter (CR 400.7).
func F003CreatureDealsDamageToPlayersForTheFirstTimeThisTurn(label string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches:              []game.EventKind{game.EventDealDamage},
		Key:                  label,
		AppliesTo:            f003FirstDamageToPlayersThisTurn,
		OncePerBatch:         true,
		BatchKey:             func(ev game.Event, _ *game.Card, _ *game.Game) string { return ev.Source.String() },
		SubjectIsEventSource: true,
		Effect: func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			info, ok := ctx.TriggeringPermanent()
			if !ok || info.Left {
				return nil
			}
			return NothingIfGone(AddCounter{Target: ctx.Trigger().Event.Source, Kind: game.CounterPlusOne, N: 1}.Apply(ctx))
		},
	}
}

// f003FirstDamageToPlayersThisTurn is the condition above.
//
// Caller must hold g.mu (the harvest path does).
func f003FirstDamageToPlayersThisTurn(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !f003DamageToAPlayer(ev, g) {
		return false
	}
	src, ok := g.LookupCardForEffect(ev.Source)
	if !ok || !src.IsCreature() {
		return false
	}
	ref := game.ObjectRef{ID: src.InstanceID, Epoch: src.ObjectEpoch}
	dealt := 0
	for _, rec := range g.TurnTally.DamagedPlayers {
		if rec.Source == ref {
			dealt++
		}
	}
	inBatch := 0
	for _, e := range g.EventsThisTurn() {
		if e.Batch == ev.Batch && e.Source == ev.Source && f003DamageToAPlayer(e, g) {
			inBatch++
		}
	}
	return dealt <= inBatch
}

// f003DamageToAPlayer reports whether ev is damage dealt to a player.
func f003DamageToAPlayer(ev game.Event, g *game.Game) bool {
	return ev.Kind == game.EventDealDamage && ev.Amount > 0 && ev.Source != uuid.Nil && g.PlayerByIDForEffect(ev.Target) != nil
}

// F003PlayersSpellsHaveDemonstrate is Strixhaven's "Instant and sorcery
// spells players cast have demonstrate." Silverquill Lecturer's shape
// (GapB45GrantsDemonstrate) for every player: a spell that has demonstrate
// gets the keyword's cast trigger (CR 702.144a), so the grant is a trigger
// of the face-up plane watching every instant or sorcery cast, and its item
// is controlled by the caster, who answers the "you may" as it resolves and
// chooses the opponent who also copies it. The copies are not cast, so
// they do not demonstrate again.
func F003PlayersSpellsHaveDemonstrate(label string) game.TriggeredAbility {
	t := game.TriggeredAbility{
		Keyword: KeywordDemonstrate,
		Key:     label,
		Watches: []game.EventKind{game.EventCast},
		AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
			spell, ok := g.LookupCardForEffect(ev.CardID)
			return ok && ev.Actor != uuid.Nil && (spell.IsInstant() || spell.IsSorcery())
		},
		Build: GapB45DemonstrateBuild(label),
		Effect: func(g *game.Game, item *game.StackItem) error {
			return gapB45DemonstrateSpell(g, item, item.Params.Object.ID)
		},
	}
	return Optional(t, "Demonstrate — copy this spell? If you do, choose an opponent to also copy it.")
}

// F003UntilEndOfTurnYourLandsAddOneManaOfAnyTypeProduced is Selesnya Loft
// Gardens' chaos body, "until end of turn, whenever you tap a land for
// mana, add one mana of any type that land produced": a triggered mana
// ability (CR 605.1b) set up for the turn, the Bubbling Muck record
// (TurnManaTrigger) read as any land and any produced type
// (game.ManaTapAnyLand, game.ManaAddsOneOfTheTypesProduced). It is not
// tied to the plane, so planeswalking away does not end it; it fires only
// for the player who set it up.
func F003UntilEndOfTurnYourLandsAddOneManaOfAnyTypeProduced(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			Controller:            item.Controller,
			SourceCardID:          item.SourceCardID,
			Label:                 label,
			ManaTapSubtype:        game.ManaTapAnyLand,
			ManaAdds:              game.ManaAddsOneOfTheTypesProduced,
			Repeats:               true,
			ManaTapControllerOnly: true,
		})
		return nil
	}
}

// F003CountersFromEffectsDoubled is "If an effect would put one or more
// counters on a permanent, it puts twice that many of those counters on
// that permanent instead" (Selesnya Loft Gardens): Doubling Season's
// counter half for every permanent, any player's. Counters a cost puts on
// (CR 118, not an effect), those combat damage places (wither, infect) and
// a turn-based action's are not "an effect would put".
func F003CountersFromEffectsDoubled(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventCounterPlaced},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, _ *game.Card) bool {
			if ev.Kind != game.RepEventCounter || ev.CounterDelta <= 0 {
				return false
			}
			if ev.CounterFromCombatDamage || ev.CounterFromCost || ev.CounterFromTurnBasedAction {
				return false
			}
			_, ok := g.LookupCardForEffect(ev.CounterTarget)
			return ok
		},
		Commutes: game.CommuteCounterMultiply,
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.CounterDelta *= 2
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// F003DamageDoubled is "If a source would deal damage to a permanent or
// player, it deals double that damage to that permanent or player
// instead" (Stronghold Furnace; Furnace of Rath's text): every source,
// every recipient.
func F003DamageDoubled(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return src != nil && ev.Kind == game.RepEventDamage && ev.DamageAmount > 0
		},
		Commutes: game.CommuteDamageMultiply,
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount *= 2
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}
