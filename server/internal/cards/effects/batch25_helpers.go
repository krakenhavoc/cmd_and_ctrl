package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch25_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 25 (#387, `edhrec_rank` 2638–2737). Own file per
// the #231 convention; every package-level name carries the b25
// prefix because other batches land beside this one.
//
// What is NOT here, because main already had it: "this permanent
// enters" is b06SelfETB, "this creature died" is cardDied, "another
// creature died" is diedCreature, "a creature you control dealt
// combat damage to a player" is combatDamageToPlayerBy, "a card left
// your graveyard" is cardLeftYourGraveyard, the per-label "one or
// more" dedup is OncePerBatch, the loot is lootOne,
// the fight is b10Fight, the +1/+1 doubling is
// b23DoublePlusOneCountersOn, the nonbasic predicate is b03Nonbasic,
// and the Zombie Druid, Treasure and red Goblin tokens are
// b16BlackZombieDruidToken, TreasureToken and RedGoblinToken.

// --- token templates ---------------------------------------------

// --- costs ---------------------------------------------------------

// b25SacrificeAGoblin is Pashalik Mons' "Sacrifice a Goblin" — any
// Goblin creature the activator controls, the source included.
// Effective subtypes, so a changeling is a Goblin.
func B25SacrificeAGoblin() game.AbilityCost {
	return game.AbilityCost{SacrificeOther: SacrificeSpec("a Goblin", OfCreatureType("Goblin"))}
}

// --- mana ----------------------------------------------------------

// b25BlackIfLandPlayedElseBlue is River of Tears' colour: {B} if the
// controller has played a land this turn, {U} otherwise. Read off
// the engine's per-turn land-play tally at activation, which both
// play paths bump before the land's entry is even announced, so the
// River itself played this turn counts.
func B25BlackIfLandPlayedElseBlue(g *game.Game, controller, _ uuid.UUID) string {
	if g.LandsPlayedThisTurnFor(controller) > 0 {
		return "{B}"
	}
	return "{U}"
}

// --- trigger conditions ------------------------------------------

// b25CastFromNotHand is Vega's condition: the source's controller
// cast a spell, and the zone it left was not their hand. The cast
// event carries the origin in OldZone — the command zone, a
// graveyard, exile, another player's hand. A cast with no recorded origin is treated as a
// hand cast, the answer that cannot over-fire.
func B25CastFromNotHand(ev game.Event, controller uuid.UUID, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != controller {
		return false
	}
	return g.PlayedFromElsewhereForEffect(ev)
}

// b25CastIsMulticolored reports whether the spell a cast event
// names has two or more colours.
func B25CastIsMulticolored(ev game.Event, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && len(c.EffectiveColors()) >= 2
}

// b25FirstMulticoloredSpellThisTurn is Zenith Chronicler's
// condition: a player cast a multicolored spell, and no earlier cast
// by that player this turn was multicolored. The engine's per-turn
// cast tally counts creature and noncreature casts only, so the
// answer is scanned off g.EventsThisTurn(), the bounded slice that
// starts at the real turn boundary. Turn.Round is NOT a per-turn
// boundary — it counts rounds of the table, so a scan bounded on it
// would reach back through every other player's turn in the round.
// The cast being asked about is itself excluded.
func B25FirstMulticoloredSpellThisTurn(ev game.Event, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor == uuid.Nil || !B25CastIsMulticolored(ev, g) {
		return false
	}
	for _, prev := range g.EventsThisTurn() {
		if prev.Seq >= ev.Seq {
			break
		}
		if prev.Kind == game.EventCast && prev.Actor == ev.Actor && B25CastIsMulticolored(prev, g) {
			return false
		}
	}
	return true
}

// b25DamageDealtByCounteredCreature is Bred for the Hunt's narrowing:
// the creature that dealt the damage carries at least one +1/+1
// counter. Read live, like the rest of combatDamageToPlayerBy's
// checks — combat damage lands before the state-based sweep, so the
// creature is still on the battlefield with its counters.
func B25DamageDealtByCounteredCreature(ev game.Event, g *game.Game) bool {
	src, ok := g.LookupCardForEffect(ev.Source)
	return ok && src.Counters["+1/+1"] > 0
}

// b25AnotherGoblinYouControlDied is the second half of Pashalik
// Mons' condition: a creature the source's controller controlled
// went to a graveyard from the battlefield, and it was a Goblin as it
// last existed (leftAsSubtype, #1679) — a changeling counts, and so
// does a creature that was a Goblin only through a grant. The
// controller is the one it had as it died (leftUnderControlOf,
// #1682). The source's own death
// is cardDied's business, so this excludes it.
func B25AnotherGoblinYouControlDied(ev game.Event, source *game.Card, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && dead.InstanceID != source.InstanceID && LeftUnderControlOf(ev, dead) == source.Controller && LeftAsSubtype(ev, dead, source.TextSubtype("Goblin"))
}

// --- state reads ---------------------------------------------------

// b25LifeAboveStarting is Cosmos Elixir's test: the player's life
// total is greater than their own starting total (StartingLifeFor).
func B25LifeAboveStarting(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	return p != nil && p.Life > StartingLifeOfPlayer(g, p)
}

// b25LastEventSeq is the sequence number of the newest event in the
// log, or zero on an empty log — a cursor for "what happened after
// this point".
func B25LastEventSeq(g *game.Game) uint64 {
	if len(g.Events) == 0 {
		return 0
	}
	return g.Events[len(g.Events)-1].Seq
}

// b25DiscardedByAfter finds the card `player` discarded in the
// newest discard event logged after `after` — Reckless Handling's
// "if an artifact card was discarded this way", read back off the
// event the random discard just emitted. Bounded by the cursor so a
// discard from earlier in the game is never mistaken for this one:
// an empty hand discards nothing and reports nothing.
func B25DiscardedByAfter(g *game.Game, player uuid.UUID, after uint64) (game.Card, bool) {
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		if ev.Seq <= after {
			break
		}
		if ev.Kind == game.EventDiscardCard && ev.Actor == player {
			return g.LookupCardForEffect(ev.CardID)
		}
	}
	return game.Card{}, false
}

// --- effect bodies -----------------------------------------------

// b25EachPlayerExceptDraws draws n cards for every seated player but
// `except` — Zenith Chronicler's "each other player", where the
// excluded player is the caster rather than the source's controller.
func B25EachPlayerExceptDraws(ctx *Context, except uuid.UUID, n int) error {
	for _, p := range ctx.Game.Seats {
		if p == nil || p.Eliminated || p.ID == except {
			continue
		}
		if err := (DrawCards{Player: p.ID, N: n}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// b25GrowAndSpawnTentacle is Nadir Kraken's "if you do": a +1/+1
// counter on the Kraken if it is still on the battlefield, and a
// 1/1 blue Tentacle either way.
func B25GrowAndSpawnTentacle(ctx *Context, kraken, controller uuid.UUID) error {
	if OnBattlefield(ctx.Game, kraken) {
		if err := (AddCounter{Target: kraken, Kind: "+1/+1", N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return CreateToken{Controller: controller, Template: TokenCard("1/1 blue Tentacle"), N: 1}.Apply(ctx)
}

// b25TevalAttackLabel is the stack label both declarations of
// Teval's attack trigger share — one printed ability, one name.
const B25TevalAttackLabel = "Teval, the Balanced Scale — mill three, then return a land card tapped"

// b25TevalLeftGraveyardLabel is the label of Teval's token trigger,
// which the "one or more" dedup keys on.
const B25TevalLeftGraveyardLabel = "Teval, the Balanced Scale — cards left your graveyard"

// b25MillThreeThenMayReturnLandTapped is Teval's attack trigger: "mill
// three cards. Then you may return a land card from your graveyard to
// the battlefield tapped".
//
// The land is chosen AFTER the mill, as the ability resolves (CR 608.2c),
// so a land the trigger itself milled is a legal pick and opponents see
// nothing until it is made. "You may" is the floor of zero.
func B25MillThreeThenMayReturnLandTapped(g *game.Game, item *game.StackItem) error {
	return b25MillThreeThenReturnLandTapped(g, item, 0)
}

// b25MillThreeThenReturnLandTapped is the shared body of Teval's and
// Blossoming Tortoise's triggers. `min` is 0 for "you may return" and 1
// for "return": with no land card in the graveyard after the mill there
// is nothing to ask either way. "Tapped" rides the entry event rather
// than a tap after it (#1872).
func b25MillThreeThenReturnLandTapped(g *game.Game, item *game.StackItem, min int) error {
	ctx := NewContext(g, item)
	if err := (MillCards{Player: item.Controller, N: 3}).Apply(ctx); err != nil {
		return err
	}
	controller := item.Controller
	candidates := GraveyardCardIDs(ctx, controller, game.Card.IsLand)
	if len(candidates) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    controller,
		FromPlayer: controller,
		Source:     item.SourceCardID,
		Question:   "Return a land card from your graveyard to the battlefield tapped",
		Cards:      candidates,
		Min:        min,
		Max:        1,
		ThenKey:    B25ReturnLandTapped,
		LiveZone:   game.ZoneGraveyard,
		Asked:      game.NewAskedItem(item),
	})
	return nil
}

// b25ReturnLandTapped is the chosen land card returning to the battlefield
// tapped (Teval, Blossoming Tortoise), keyed (#4253): the asking item rides
// the prompt as data.
var B25ReturnLandTapped = AskedPick("choose-cards/mill-three-return-land-tapped", func(ctx *Context, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield, Tapped: true}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// b25MillThreeThenReturnLandTappedAlways is Blossoming Tortoise's body:
// the same, with the return not optional.
func B25MillThreeThenReturnLandTappedAlways(g *game.Game, item *game.StackItem) error {
	return b25MillThreeThenReturnLandTapped(g, item, 1)
}

// b25VoraciousHydraLabel is the stack label both declarations of
// Voracious Hydra's entry trigger share.
const B25VoraciousHydraLabel = "Voracious Hydra — double its +1/+1 counters, or fight a creature you don't control"
