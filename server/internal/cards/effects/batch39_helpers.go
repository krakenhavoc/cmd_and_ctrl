package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch39_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 39 (#402, `edhrec_rank` 4053–4153). Own file per
// the #231 convention; every package-level name carries the b39
// prefix because other batches land beside this one.
//
// What is NOT here, because the package already had it: "this
// permanent enters" is WhenThisEnters, "this creature dies" is
// WhenThisDies / cardDied, "whenever this attacks" is
// WheneverThisAttacks, "equipped creature deals combat damage to a
// player" is attachedCreatureDealtCombatDamageToPlayer, "a creature
// you control dealt combat damage to a player" is
// combatDamageToPlayerBy, "an opponent draws" is
// WheneverAnOpponentDraws, "another creature you control dies" is
// WheneverACreatureYouControlDies, the counters-you-placed read is
// b12CountersPlacedByYou, the last-known power read is
// b13LastKnownPower, the "enters with N counters counted off the
// board" replacement is b19EntersWithCountersCounted, the tapped
// entry is SelfEntersTapped, devotion is devotionTo, the tribal
// anthem is TribalAnthem, "can't be blocked this turn" is
// RestrictUntilEOT with game.CantBeBlocked, "N mana of any one
// colour" is ProducedOneColor, the life-total assignment is
// b31LifeBecomes, and the equip / enchant / attach vocabulary is
// attachments.go.

// --- search filters ------------------------------------------------

// b39IsPlainsCard is Kor Cartographer's search filter: a card with
// the Plains SUBTYPE on its printed type line. Deliberately not "a
// basic Plains" — the printed text says "a Plains card", so a
// shockland, a Snow-Covered Plains and a typed tapland all qualify.
//
// "Plains" is a word of the searching card's text, read through the
// text SearchLibrary lends (HasSubtypeWord, CR 612.2).
func B39IsPlainsCard(c game.Card) bool { return c.HasSubtypeWord("Plains") }

// b39IsVampireOrWizardCreatureCard is Bloodline Necromancer's
// reanimation filter, read off a card in a graveyard: a creature card
// that is a Vampire or a Wizard. Printed subtypes, because a card in
// a graveyard has no layer-applied characteristics to read.
func B39IsVampireOrWizardCreatureCard() CardPredicate {
	return And(Creature(), Or(HasSubtype("Vampire"), HasSubtype("Wizard")))
}

// --- trigger conditions --------------------------------------------

// b39LandEnteredController is Zo-Zu the Punisher's condition: some
// land entered the battlefield, and this is who controls it. ANY
// land, under ANY player's control, however it arrived — CR 603.2
// watches the entry, not the land drop, so a fetched or reanimated
// land counts and so does Zo-Zu's controller's own.
//
// The controller is read from the card as the trigger is BUILT, which
// is the last moment the entering permanent is guaranteed to be
// findable; the ID is then closed over, so a land that has left by
// the time the trigger resolves still damages the right player.
func B39LandEnteredController(ev game.Event, g *game.Game) (uuid.UUID, bool) {
	if ev.Kind != game.EventETB {
		return uuid.Nil, false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !c.IsLand() {
		return uuid.Nil, false
	}
	return c.Controller, true
}

// b39SeaMonsterYouControlDealtCombatDamageToPlayer is Spawning
// Kraken's condition: "whenever a Kraken, Leviathan, Octopus, or
// Serpent you control deals combat damage to a player". The Kraken
// itself is one of the four, so it triggers off its own connection.
//
// Effective subtypes, so a changeling and anything a type-granting
// lord has touched joins the club (CR 702.73a).
func B39SeaMonsterYouControlDealtCombatDamageToPlayer(ev game.Event, source *game.Card, g *game.Game) bool {
	if !CombatDamageToPlayerBy(ev, source.Controller, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	// The four types are words of the source's text (CR 612.2, #3984).
	return ok && (c.HasSubtype(source.TextSubtype("Kraken")) || c.HasSubtype(source.TextSubtype("Leviathan")) ||
		c.HasSubtype(source.TextSubtype("Octopus")) || c.HasSubtype(source.TextSubtype("Serpent")))
}

// b39AnotherCreatureYouControlDied is Erebos, Bleak-Hearted's
// condition: a creature its controller controlled, other than Erebos
// himself, died. The printed "another" excludes only the source
// (CR 603.6c), so a second creature dying in the same batch is a
// second trigger.
func B39AnotherCreatureYouControlDied(ev game.Event, source *game.Card, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && dead.InstanceID != source.InstanceID && LeftUnderControlOf(ev, dead) == source.Controller
}

// b39PlusOneCountersOnCreatureYouControl is Shalai and Hallar's
// condition: one or more +1/+1 counters were put on a creature its
// controller controls, and this is how many landed.
//
// WHO put them is not asked: the printed clause is passive ("are put
// on"), so an opponent's effect growing your creature counts as much as
// your own (#3863). So do the counters a creature enters with (CR 122.6:
// "put" covers an object given counters as it enters).
//
// The event carries only the post-change total, so the count is the
// difference from the previous total of the same kind on the same
// object, read back off the log (b39CountersPlacedOnThisObject). The
// permanent must still be on the battlefield, a creature, and the
// source's controller's.
func B39PlusOneCountersOnCreatureYouControl(ev game.Event, source *game.Card, g *game.Game) (int, bool) {
	if ev.Kind != game.EventCounterPlaced || ev.Label != game.CounterPlusOne || ev.Target == uuid.Nil {
		return 0, false
	}
	if z := g.FindCardZoneForEffect(ev.Target); z == nil || z.Kind != game.ZoneBattlefield {
		return 0, false
	}
	target, ok := g.LookupCardForEffect(ev.Target)
	if !ok || !target.IsCreature() || target.Controller != source.Controller {
		return 0, false
	}
	n := B39CountersPlacedOnThisObject(ev, g)
	return n, n > 0
}

// b39CountersPlacedOnThisObject is how many counters the
// EventCounterPlaced `ev` PUT on its target, or zero for a removal. The
// previous total is the engine's read of the log
// (Game.CounterCountBeforeForEffect, #4865): a new object starts with
// no counters (CR 400.7), so the counters a returning permanent enters
// with are not measured against the ones it had in an earlier life,
// and a later placement is measured from those it entered with.
func B39CountersPlacedOnThisObject(ev game.Event, g *game.Game) int {
	return max(0, ev.Amount-g.CounterCountBeforeForEffect(ev))
}

// --- board reads ---------------------------------------------------

// b39CountersOn is the number of `kind` counters on `cardID` right
// now — Dawn of a New Age's hope counters, Empowered Autogenerator's
// charge counters. Zero for a card that has left the battlefield.
func B39CountersOn(g *game.Game, cardID uuid.UUID, kind string) int {
	c, ok := g.LookupCardForEffect(cardID)
	if !ok {
		return 0
	}
	return c.Counters[kind]
}

// b39ChargeCountersOn is b39CountersOn fixed to charge counters.
func B39ChargeCountersOn(g *game.Game, cardID uuid.UUID) int {
	return B39CountersOn(g, cardID, game.CounterCharge)
}

// b39CreaturesControlledBy counts the creatures `controller` controls
// — Dawn of a New Age's "a hope counter for each creature you
// control", read as the enchantment enters.
func B39CreaturesControlledBy(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsCreature() {
			n++
		}
	}
	return n
}

// b39AnOpponentHasMoreLands / …MoreLife / …MoreCreatures /
// …MoreCardsInHand are Beza, the Bounding Spring's four independent
// comparisons. Each is "an opponent" — ANY ONE opponent beating the
// controller is enough, which is why the four are separate reads and
// not one "the opponent who is ahead" question. Each is evaluated at
// resolution, in printed order, against the board as it then is.

func B39AnOpponentControlsMoreLands(g *game.Game, you uuid.UUID) bool {
	return b39AnOpponentBeatsYou(g, you, func(p uuid.UUID) int {
		return b39PermanentsControlledBy(g, p, func(c game.Card) bool { return c.IsLand() })
	})
}

func B39AnOpponentControlsMoreCreatures(g *game.Game, you uuid.UUID) bool {
	return b39AnOpponentBeatsYou(g, you, func(p uuid.UUID) int {
		return b39PermanentsControlledBy(g, p, func(c game.Card) bool { return c.IsCreature() })
	})
}

func B39AnOpponentHasMoreLife(g *game.Game, you uuid.UUID) bool {
	return b39AnOpponentBeatsYou(g, you, func(p uuid.UUID) int {
		if pl := g.PlayerByIDForEffect(p); pl != nil {
			return pl.Life
		}
		return 0
	})
}

func B39AnOpponentHasMoreCardsInHand(g *game.Game, you uuid.UUID) bool {
	return b39AnOpponentBeatsYou(g, you, func(p uuid.UUID) int {
		pl := g.PlayerByIDForEffect(p)
		if pl == nil || pl.Hand == nil {
			return 0
		}
		return len(pl.Hand.Cards)
	})
}

// b39AnOpponentBeatsYou is the shared body: does any opponent of
// `you` who is still in the game score strictly higher than `you` on
// `measure`? A player who has left the game is not an opponent
// (CR 800.4a), so an eliminated seat is skipped — the same seat walk
// Context.Opponents does, spelled out here because these run from a
// trigger body that holds only the game, not a Context.
func b39AnOpponentBeatsYou(g *game.Game, you uuid.UUID, measure func(uuid.UUID) int) bool {
	mine := measure(you)
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !PlayerIsAnOpponent(g, you, p.ID) {
			continue
		}
		if measure(p.ID) > mine {
			return true
		}
	}
	return false
}

// b39PermanentsControlledBy counts the permanents `controller`
// controls that match. Reads g.Battlefield.Cards directly, which is
// legal under the resolution write lock the effect bodies run in.
func b39PermanentsControlledBy(g *game.Game, controller uuid.UUID, match func(game.Card) bool) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && match(c) {
			n++
		}
	}
	return n
}

// --- effect bodies -------------------------------------------------

// b39DamageToFirstTargetPlayer is the resolution body shared by every
// "deals N damage to target opponent" trigger in the batch: the
// announced player, if the target is still legal at resolution
// (CR 608.2b), takes `amount` from the source.
func B39DamageToFirstTargetPlayer(g *game.Game, item *game.StackItem) error {
	amount := item.Params.Amount
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: amount}.Apply(ctx)
	}
	return nil
}

// b39MayDiscardThenDraw is the "you may discard N cards. If you do,
// draw M cards" shape — Thrilling Discovery — and, with draw == the
// count actually pitched, "discard up to N cards, then draw that
// many" — Cathartic Pyre's second mode.
//
// The count is the RUN's (#1027): "you may discard N cards" is one
// printed instruction, and its continuation is told what was really
// discarded once the chosen cards have finished moving. `draw` turns
// that count into the number of cards to draw, so a card with a fixed
// reward ("draw three") ignores it and a card with a matching reward
// ("draw that many") returns it.
//
// It used to be measured by snapshotting the hand size before the
// prompt and reading it again in the prompt's own Then, because the
// discard prompt reported nothing back. That was right about the
// ordinary case and wrong about two: a hand that a discard TRIGGER
// refilled between the pitch and the measurement counted short, and
// a card the CR 614 window left in hand counted as pitched only
// because the subtraction could not see it. The run counts the cards,
// not the hand.
//
// UpTo is the printed ceiling. With `exact` set, Validate refuses any
// answer between 1 and N-1: "you may discard TWO cards" is a yes-or-no
// on the pair, not a licence to pitch one. Without it the clause is a
// genuine "up to".
// mayDiscardACardToDrawTwo is the commonest shape: "you may discard a
// card. If you do, draw two cards." (Witch's Mark, Saheeli's Lattice).
func MayDiscardACardToDrawTwo(question string) func(*Context) error {
	return B39MayDiscardThenDraw(1, false, question, DrawTwoIfDiscarded)
}

// discardDraw is how many cards a "discard, then draw" draws, as a
// registered keyed continuation (#4264): a function of the count really
// discarded, shared by every card that draws that way, so the prompt of
// all of them is a restore point. The player who draws is the player who
// discarded.
type discardDraw struct{ Then game.DiscardThen }

// registerDiscardDraw registers one draw rule under `key`, ledgered
// "choose <key>". `exactly`, when above zero, is the set rule "exactly
// that many cards or none" (Thrilling Discovery: the deal is two cards,
// never one). Call it once, from a package-level var.
func registerDiscardDraw(key string, exactly int, draw func(discarded int) int) discardDraw {
	var rule game.SetRuleFunc
	if exactly > 0 {
		rule = func(picked []game.Card) bool { return len(picked) == exactly }
	}
	return discardDraw{Then: game.RegisterDiscardThenRule(key, rule, func(g *game.Game, r game.DiscardsDone) error {
		if k := draw(r.Discarded.Count()); k > 0 {
			return g.DrawNForEffect(r.Player, k)
		}
		return nil
	})}
}

var (
	// drawAsManyAsDiscarded is "discard up to N cards, then draw that
	// many".
	DrawAsManyAsDiscarded = registerDiscardDraw("choose-cards/discard-draw-as-many", 0,
		func(discarded int) int { return discarded })
	// drawOneMoreThanDiscarded is "discard any number of cards, then draw
	// that many plus one", which draws one even for none.
	DrawOneMoreThanDiscarded = registerDiscardDraw("choose-cards/discard-draw-one-more", 0,
		func(discarded int) int { return discarded + 1 })
	// drawOneIfDiscarded is "you may discard a card. If you do, draw a
	// card".
	DrawOneIfDiscarded = registerDiscardDraw("choose-cards/discard-draw-one-if-any", 0,
		func(discarded int) int {
			if discarded > 0 {
				return 1
			}
			return 0
		})
	// drawTwoIfDiscarded is "you may discard a card. If you do, draw two
	// cards".
	DrawTwoIfDiscarded = registerDiscardDraw("choose-cards/discard-draw-two-if-any", 0,
		func(discarded int) int {
			if discarded > 0 {
				return 2
			}
			return 0
		})
	// drawThreeIfDiscardedTwo is Thrilling Discovery's "you may discard
	// two cards. If you do, draw three cards": the discard is exactly two
	// or none, by a set rule registered with the key.
	DrawThreeIfDiscardedTwo = registerDiscardDraw("choose-cards/discard-draw-three-if-two", 2,
		func(discarded int) int {
			if discarded < 2 {
				return 0
			}
			return 3
		})
)

// discardACardIfYouDoDraw is the mandatory "Discard a card. If you do,
// draw a card." as a whole effect (Shadow of the Goblin's trigger, Gristle
// Glutton's ability): the discard is chosen as it resolves, and with an
// empty hand nothing is discarded and nothing drawn.
func DiscardACardIfYouDoDraw(g *game.Game, item *game.StackItem) error {
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player: item.Controller,
		Source: item.SourceCardID,
		N:      1,
	}, DrawOneIfDiscarded.Then, nil)
}

func B39MayDiscardThenDraw(n int, exact bool, question string, draw discardDraw) func(*Context) error {
	return B39MayDiscardThenDrawFor(uuid.Nil, n, exact, question, draw)
}

// B39MayDiscardThenDrawFor is B39MayDiscardThenDraw asked of player, or of
// the resolving effect's controller when player is uuid.Nil: Curse of
// Chaos's "that attacking player may discard a card" (#7466).
func B39MayDiscardThenDrawFor(player uuid.UUID, n int, exact bool, question string, draw discardDraw) func(*Context) error {
	return func(ctx *Context) error {
		who := player
		if who == uuid.Nil {
			who = ctx.Controller()
		}
		if exact != (draw.Then.Key() == DrawThreeIfDiscardedTwo.Then.Key()) {
			// The "exactly N or none" set rule travels with the key, so a
			// caller that wants it names the rule that has it.
			return fmt.Errorf("%w: b39MayDiscardThenDraw exact=%v with the wrong draw rule", game.ErrInvalidParam, exact)
		}
		return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
			Player:   who,
			Source:   ctx.Source(),
			N:        n,
			UpTo:     true,
			Question: question,
		}, draw.Then, nil)
	}
}
