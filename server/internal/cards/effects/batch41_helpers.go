package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch41_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 41 (#448, `edhrec_rank` 4254–4353). Own file per
// the #231 convention; every package-level name carries the b41
// prefix because other batches land beside this one.
//
// What is NOT here, because the package already had it: the lord
// statics are TribalAnthem / TribalKeywordGrant over a TribeFilter,
// "this permanent enters" is b06SelfETB, "this land enters untapped"
// is b27SelfEnteredUntapped, "a creature you control died" is
// ACreatureYouControlDied, "life you gained this turn" is
// b15LifeGainedThisTurn, "lands of a subtype you control" is
// b08LandsWithSubtypeControlled, "a creature entered under your
// control" is enteredUnderYourControl, "the cards exiled with this
// permanent" is b27ExiledWith, the sweep verbs are
// DestroyAllMatching / BounceAllMatching, the equip ability is
// EquipAbility and the attachment statics are PumpAttached /
// GrantToAttached / RestrictAttached.

// --- predicates ----------------------------------------------------

// b41Monocolored is Vanishing Verse's "monocolored permanent": a
// permanent with EXACTLY one colour. Reads EffectiveColors, so a
// layer-5 colour change counts — a Song of the Dryads'd commander is
// colourless and is not a legal target, which is the printed answer.
//
// Colourless is not monocolored (CR 105.2a: an object with no colour
// is colorless, and colorless is not a colour), so an Eldrazi and a
// Sol Ring both survive.
func B41Monocolored() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return len(c.EffectiveColors()) == 1
	}
}

// b41NonHuman is Grumgully's "non-Human creature": effective
// subtypes, so a changeling IS a Human and is excluded, and a
// creature something turned into a Human stops qualifying. `human` is
// the type as the source's text reads it (TextSubtype, CR 612.2, #3984).
func b41NonHuman(c game.Card, human string) bool { return !c.HasSubtype(human) }

// b41BasicLandYouControl is Ossification's enchant clause: a basic
// land its controller controls. "Basic" is the supertype off the type
// line, the same read every fetch predicate uses.
func B41BasicLandYouControl() CardPredicate {
	return And(Land(), YouControl(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return IsBasicLand(c)
	})
}

// b41CreatureOrPlaneswalkerAnOpponentControls is Ossification's exile
// clause.
func B41CreatureOrPlaneswalkerAnOpponentControls() CardPredicate {
	return And(Or(Creature(), Planeswalker()), OpponentControls())
}

// b41HasACounter is Chocobo Knights' "creatures you control with
// counters on them" — ANY counter, not only +1/+1: a permanent with a
// charge, loyalty, stun or oil counter is a creature with counters on
// it.
//
// Written as the negation of Damning Verdict's clause rather than as
// its own scan, so the two can never disagree about what "no counters"
// means — a counter map that still holds a zero entry after the last
// counter was removed is a permanent with NO counters, and one place
// decides that.
func B41HasACounter() CardPredicate { return Not(B10NoCounters()) }

// --- state reads ---------------------------------------------------

// b41CreatureCardsInAllGraveyards is Nighthowler's X: every creature
// card in every player's graveyard, the whole table's. Printed types,
// which is all a card in a graveyard has.
func B41CreatureCardsInAllGraveyards(g *game.Game) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.IsCreature() {
				n++
			}
		}
	}
	return n
}

// b41SourceIsEquipped is Merry's "as long as it's equipped": some
// Equipment is attached to the source. Read live on every recompute,
// so the first strike appears and disappears with the sword.
func B41SourceIsEquipped(g *game.Game, source *game.Card) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.HasSubtype("Equipment") && c.IsAttachedTo(source.InstanceID) {
			return true
		}
	}
	return false
}

// --- tokens --------------------------------------------------------

// b41PhyrexianHorrorToken is Phyrexian Rebirth's "an X/X colorless
// Phyrexian Horror artifact creature token".
//
// Built by hand rather than as a tokens_table row because its size is
// decided at resolution: a table keyed on printed characteristics has
// no key for a token whose P/T is a count. Negative counts cannot
// happen (the sweep returns how many landed) but are clamped anyway,
// because a negative-toughness token would never reach the
// state-based-action sweep that is supposed to kill a 0/0.
func B41PhyrexianHorrorToken(n int) game.Card {
	if n < 0 {
		n = 0
	}
	return game.Card{
		Name:      "Phyrexian Horror",
		TypeLine:  "Token Artifact Creature — Phyrexian Horror",
		Power:     n,
		Toughness: n,
	}
}

// --- trigger conditions --------------------------------------------

// b41AnotherLegendaryPermanentYouControlEntered is Yoshimaru's
// condition: a permanent other than the source, with the Legendary
// supertype, entered under the source's controller's control.
//
// "Permanent", not "creature": a legendary land, artifact or
// planeswalker feeds the Dog exactly as a legendary creature does,
// which is why the card is a Partner commander for legend-heavy
// decks rather than a creature-count payoff.
func B41AnotherLegendaryPermanentYouControlEntered(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsLegendary()
}

// b41AnotherLegendaryCreatureYouControlIsAttacking is the second half
// of Merry's "whenever you attack with Merry AND ANOTHER LEGENDARY
// CREATURE".
//
// Reading it off the battlefield is safe at trigger-harvest time
// because the whole attack declaration is staged first — every
// declared attacker has its AttackingTarget stamped — and only then
// are the EventAttacks emitted, one per creature
// (commitAttackDeclarationLocked). So the first event of a batch
// already sees the complete attacking set.
//
// "Another": the source is excluded by instance. "Legendary creature":
// effective type line, so a legendary artifact that is not a creature
// does not count and one that has been animated does. They need not
// attack the same player.
func B41AnotherLegendaryCreatureYouControlIsAttacking(g *game.Game, source *game.Card) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID == source.InstanceID || c.Controller != source.Controller {
			continue
		}
		if c.IsCreature() && c.IsLegendary() && c.AttackingTarget != uuid.Nil {
			return true
		}
	}
	return false
}

// b41DrewYourSecondCardThisTurn is Thopter Fabricator's and Minn's
// "whenever you draw your second card each turn".
//
// The tally is read AFTER the draw, because the harvester runs inside
// the same EmitEvent that records it — so the second draw of a turn
// reports exactly two and every later draw reports more. That is what
// makes this fire once a turn rather than on every draw from the
// second onwards.
func B41DrewYourSecondCardThisTurn(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventDrawCard || ev.Actor != source.Controller {
		return false
	}
	return g.TurnTallyFor(source.Controller).CardsDrawn == 2
}

// b41PermanentDealtDamageToYou is Dissipation Field's condition: a
// permanent on the battlefield dealt damage to the source's
// controller. Combat or otherwise, and a permanent of any type — the
// Field bounces the Ball Lightning that got through and the Rakdos
// Charm that pinged you is not a permanent and is not caught.
//
// The source is looked up live: combat damage is dealt before
// state-based actions run, so an attacker that traded with its
// blocker is still on the battlefield when its damage event fires.
func B41PermanentDealtDamageToYou(ev game.Event, source *game.Card, g *game.Game) (uuid.UUID, bool) {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || ev.Target != source.Controller {
		return uuid.Nil, false
	}
	z := g.FindCardZoneForEffect(ev.Source)
	if z == nil || z.Kind != game.ZoneBattlefield {
		return uuid.Nil, false
	}
	return ev.Source, true
}

// b41ZombieYouControlDealtCombatDamageToAnOpponent is Hordewing
// Skaab's condition before the per-combat dedup: a Zombie its
// controller controls dealt combat damage to one of their opponents.
// Effective subtypes, so a changeling counts and the Skaab itself
// counts.
func B41ZombieYouControlDealtCombatDamageToAnOpponent(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
		return false
	}
	p := g.PlayerByIDForEffect(ev.Target)
	if p == nil || p.ID == source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	// "Zombie" is a word of the source's text (CR 612.2, #3984).
	return ok && c.Controller == source.Controller && c.HasSubtype(source.TextSubtype("Zombie"))
}

// b41FirstZombieHitOnThatOpponent is true for the first event of this
// batch in which a Zombie `source`'s controller controls dealt combat
// damage to ev's target. Counting only those makes an event total the
// number of DISTINCT opponents hit (Hordewing Skaab). A log that does
// not hold the event yet, or holds no match, accepts it.
func B41FirstZombieHitOnThatOpponent(ev game.Event, source *game.Card, g *game.Game) bool {
	for _, prior := range g.Events {
		if prior.Batch < ev.Batch {
			continue
		}
		if prior.Batch > ev.Batch {
			break
		}
		if prior.Target != ev.Target || !B41ZombieYouControlDealtCombatDamageToAnOpponent(prior, source, g) {
			continue
		}
		return prior.Source == ev.Source
	}
	return true
}

// b41SliverYouControlBecameAnOpponentsTarget is Diffusion Sliver's
// condition. It is Ward's AppliesTo widened from "this permanent" to
// "a Sliver creature you control": the same CR 702.21a shape, with
// the tax charged by the same pay-unless prompt, but watching a whole
// board rather than one card.
//
// `ev.Actor != source.Controller` is the "an opponent controls" half,
// and it means your own Giant Growth on your own Sliver does not tax
// you. Per target INSTANCE, because EventBecomesTarget is emitted per
// target slot (CR 115.3) — a spell targeting two of your Slivers is
// taxed twice.
func B41SliverYouControlBecameAnOpponentsTarget(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Actor == uuid.Nil || ev.Actor == source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsCreature() && c.HasSubtype(source.TextSubtype("Sliver"))
}

// --- shared bodies -------------------------------------------------

// b41OtherNonHumanCreaturesYouControlEnterWithACounter is Grumgully's
// "each other non-Human creature you control enters with an
// additional +1/+1 counter on it" — b27's Renata replacement with the
// Human exclusion added.
//
// Tokens get the counter too: a created token runs the same
// battlefield-entry pipeline every other permanent runs, so this
// replacement sees one exactly as it sees a cast creature. Hardened
// Scales and Doubling Season apply to it, because it really is a CR
// 614 entry replacement rather than a counter added a beat later.
func B41OtherNonHumanCreaturesYouControlEnterWithACounter(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield || src == nil || ev.CardID == src.InstanceID {
				return false
			}
			entering, ok := g.LookupCardForEffect(ev.CardID)
			return ok && entering.IsCreature() && entering.Controller == src.Controller && b41NonHuman(entering, src.TextSubtype("Human"))
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.AddCounterAtETB(game.CounterPlusOne, 1)
			return nil
		},
		Modification: game.ModifyEntersWithCounters(game.CounterPlusOne, 1),
		// AppliesTo reads only the entering creature and the source's
		// controller (#8535): every entry gets the counter in any order.
		ScalesOnly: game.ScaledEntryCounters,
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// b41RevealTopThenTakeMatching is the "reveal the top N cards of your
// library, put all [Match] cards revealed this way into your hand and
// the rest on the bottom of your library" family — Goblin Ringleader.
//
// It is RevealTopThenTakeToHand (take_from_library.go) with the
// batch's own `func(game.Card) bool` predicate shape, kept so the
// cards written against it do not all have to change.
//
// #952 is why the body moved. The take used to be one BounceToHand
// per card, which worked by accident: the zone router finds a card's
// zone by scan, so "return it to its owner's hand" happens to move a
// card that was never on the battlefield. That accident dropped a
// paused CR 903.9 leg from the accounting and made the rest of the
// sentence run before the move settled. The engine now has a named
// library-to-hand door and this goes through it.
//
// The rest go to the bottom in an order the player chooses, as
// Ringleader prints — a put_in_library prompt on the bottom lane
// (#996, ADR 0088). Until then it was a RANDOM order and a caveat.
func B41RevealTopThenTakeMatching(ctx *Context, player uuid.UUID, n int, match func(game.Card) bool, reason string) error {
	return RevealTopThenTakeToHand(ctx, player, n,
		func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return match(c) }, reason)
}

// b41OssificationExileLabel is the stack label Ossification's entry
// trigger carries. b27ExiledWith keys the "until this Aura leaves the
// battlefield" record on it, so the two must agree — a const rather
// than two string literals for exactly that reason.
const B41OssificationExileLabel = "Ossification — exile target creature or planeswalker an opponent controls"

// b41ReturnCardsExiledWithToTheBattlefield is the "until this permanent
// leaves the battlefield" half of an Oblivion Ring: every card this
// source exiled with the named clause that is STILL in exile comes
// back, under its OWNER's control (CR 610.3 — the card returns to the
// player who owned it, not to whoever exiled it).
//
// A card something else has since moved out of exile is not pulled
// back out of wherever it went, which is what b27ExiledWith's
// most-recent-move record buys.
//
// Several cards (a Hostage Taker whose entry trigger was doubled) come
// back as ONE entry (#1872), so each sees the others enter (CR 603.6a).
func B41ReturnCardsExiledWithToTheBattlefield(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return ReturnFromExileTogether{
			Targets: B27ExiledWith(g, item.SourceCardID, label),
		}.Apply(NewContext(g, item))
	}
}
