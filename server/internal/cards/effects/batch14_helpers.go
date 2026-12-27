package effects

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch14_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 14 (#307, `edhrec_rank` 1525–1625). Own file per
// the #231 convention; every package-level name carries the b14
// prefix because batch 13 is landing beside this one.
//
// What is NOT here, because main already had it: "this permanent
// enters" is b06SelfETB, "another permanent you control entered" is
// enteredUnderYourControl, "whenever you cast an instant or sorcery"
// is instantOrSorceryCastByYou, "sacrifice a Goblin" as a cost is
// b12SacrificeAGoblin, "a +1/+1 counter on each creature you
// control" is b11PutCounterOnEachCreatureYouControl, "historic" is
// b09IsHistoric, "lands you control" is b10LandsControlled, "an
// Equipment card" is b09IsEquipmentCard, "legendary" is
// b05Legendary, "N damage to each opponent" is damageToEachOpponent,
// the counters a permanent had when it left are
// game.LastKnownPermanentForEffect, and the per-ability "one
// or more" dedup is OncePerBatch.

// --- token templates ---------------------------------------------

// b14RedDragonToken is the red Dragon with flying two cards in this
// batch make at different sizes: Utvara Hellkite's 6/6 and
// Dragonmaster Outcast's 5/5.
func B14RedDragonToken(size int) game.Card {
	return game.Card{
		Name:      "Dragon",
		TypeLine:  "Token Creature — Dragon",
		Power:     size,
		Toughness: size,
		Colors:    []string{"R"},
		Keywords:  []string{"flying"},
	}
}

// b14ReplicatedRingToken is Replicating Ring's payout: a colorless
// snow artifact named Replicated Ring with "{T}: Add one mana of any
// color". The mana ability rides the template the way Treasure's
// does, because a token has no oracle ID for the catalog to key one
// on. "Any color" is the printed text, so the pipe keeps its five
// options rather than narrowing to the commander's identity.
func B14ReplicatedRingToken() game.Card { return TokenFromCatalog(printedB14ReplicatedRingToken) }

// printedB14ReplicatedRingToken is the Replicated Ring as PRINTED —
// the ability included. It is the catalog's entry for this token
// (token_catalog.go, #521): the ability is registered from here at
// boot, and the template that reaches the battlefield carries the
// key that finds it rather than the closure itself.
func printedB14ReplicatedRingToken() TokenTemplate {
	return TokenTemplate{
		Slug: "replicated-ring",
		Card: game.Card{
			Name:     "Replicated Ring",
			TypeLine: "Token Snow Artifact",
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:  true,
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color",
		}},
		Text: "{T}: Add one mana of any color.",
	}
}

// --- trigger conditions ------------------------------------------

// b14DragonYouControlAttacked is Utvara Hellkite's condition: a
// creature the source's controller controls was declared as an
// attacker and it is a Dragon. The Hellkite itself qualifies — the
// printed text is "a Dragon you control", not "another". Effective
// subtypes, so a changeling counts. "Dragon" is a word of the source's
// text (CR 612.2, #3984), here and in Ganax's condition below.
func B14DragonYouControlAttacked(ev game.Event, source *game.Card, g *game.Game) bool {
	if !AttackDeclaredByYou(ev, source.Controller) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.HasSubtype(source.TextSubtype("Dragon"))
}

// b14SelfOrDragonYouControlEntered is Ganax's condition: the source
// itself entered, or another Dragon entered under the source's
// controller's control.
func B14SelfOrDragonYouControlEntered(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventETB {
		return false
	}
	if ev.CardID == source.InstanceID {
		return true
	}
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && c.HasSubtype(source.TextSubtype("Dragon"))
}

// b14OpponentsEndStepBegan is "at the beginning of each opponent's
// end step" — Archfiend of Depravity. The event's Actor is the
// active player, whose end step it is.
func B14OpponentsEndStepBegan(ev game.Event, source *game.Card, g *game.Game) bool {
	return ev.Kind == game.EventBeginEndStep && ActorIsAnOpponent(ev, source, g)
}

// b14PermanentYouControlLeft is Resourceful Defense's condition: a
// permanent the source's controller controlled left the battlefield,
// for anywhere, with counters on it. The controller is the one it had
// as it left (leftUnderControlOf, #1682); a token that ceases to exist on
// leaving is still seen, because the trigger is looked at as it leaves
// (TestCavAResourcefulDefenseTriggersForATokenThatLeaves). "If it had
// counters on it" is the CR 603.10 record the
// engine writes as the permanent leaves (LastKnownCountersForEffect),
// the reading The Ozolith's condition makes.
func B14PermanentYouControlLeft(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.CardID == uuid.Nil || ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || LeftUnderControlOf(ev, c) != source.Controller {
		return false
	}
	return len(g.LastKnownCountersForEffect(ev.CardID)) > 0
}

// --- predicates --------------------------------------------------

// b14SpellTargetsAPermanentYouControl is Rebuff the Wicked's clause:
// a spell on the stack at least one of whose targets is a permanent
// the caster controls ON THE BATTLEFIELD. The zone check is
// b10SpellTargetsYouOrACreatureYouControl's: a card in a graveyard
// keeps its Controller field, and without it a spell aimed at a
// creature that has already left could still be countered. A spell
// that targets the caster (a player) does not qualify — the printed
// clause is "a permanent", and Rebuff cannot save you from a burn
// spell to the face.
func B14SpellTargetsAPermanentYouControl() CardPredicate {
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		item := g.StackItemForEffect(c.InstanceID)
		if item == nil {
			return false
		}
		for _, t := range item.Targets {
			if t.Kind != game.TargetCard {
				continue
			}
			z := g.FindCardZoneForEffect(t.ID)
			if z == nil || z.Kind != game.ZoneBattlefield {
				continue
			}
			if tc, ok := g.LookupCardForEffect(t.ID); ok && tc.Controller == caster {
				return true
			}
		}
		return false
	}
}

// b14Historic is b09IsHistoric as a target / sweep predicate —
// Desynchronization's "permanent that's not historic" is
// Not(b14Historic()).
func B14Historic() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return B09IsHistoric(c) }
}

// --- board reads -------------------------------------------------

// b14InYourMainPhase reports whether it is `player`'s turn and a main
// phase — Return to Dust's "if you cast this spell during your main
// phase". Read at resolution rather than recorded at announce, which
// is the same answer: the stack has to be empty for a step to end,
// so a spell resolves in the step it was cast in.
func B14InYourMainPhase(g *game.Game, player uuid.UUID) bool {
	if g.Turn.Step != game.StepPrecombatMain && g.Turn.Step != game.StepPostcombatMain {
		return false
	}
	return IsYourTurn(g, player)
}

// CastInYourMainPhase is "if you cast this spell during your main phase",
// read by the spell as it resolves (addendum, Might of Old Krosa, Sulfurous
// Blast). The phase is B14InYourMainPhase's. A copy made on the stack was
// never cast (CR 707.10), so it is false for one: the
// rulings on Unbreakable Formation say so in those words.
func CastInYourMainPhase(ctx *Context) bool {
	return !resolvingACopyThatWasNotCast(ctx) && B14InYourMainPhase(ctx.Game, ctx.Controller())
}

// resolvingACopyThatWasNotCast reports whether the resolving spell is a copy
// nobody cast. A copy of a CARD that was cast (CR 707.12) and a prepared
// spell (CR 722.3c) are copies too, and those were cast. A plain copy is gone
// once it has left the stack, so ask before a tail that runs later.
func resolvingACopyThatWasNotCast(ctx *Context) bool {
	if ctx.Item == nil || !ctx.Item.IsCopy {
		return false
	}
	c, ok := ctx.Game.LookupCardForEffect(ctx.Item.SourceCardID)
	return !ok || (!c.CardCopy && !c.PrepareCopy)
}

// b14CreaturesControlled counts the creatures `player` controls.
func B14CreaturesControlled(g *game.Game, player uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsCreature() {
			n++
		}
	}
	return n
}

// b14CardsInOpponentsGraveyards counts the cards in every graveyard
// that is not `controller`'s — Consuming Aberration's
// characteristic-defining size. Walks the live seats because it runs
// inside a layer recompute (b10LandsControlled's shape). An
// eliminated player's graveyard still counts: they are still an
// opponent as far as the printed text goes, and their cards are
// still in it.
func B14CardsInOpponentsGraveyards(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || !PlayerIsAnOpponent(g, controller, p.ID) || p.Graveyard == nil {
			continue
		}
		n += p.Graveyard.Size()
	}
	return n
}

// b14HandSize is the number of cards in `player`'s hand, or zero
// for a player who is not seated.
func B14HandSize(g *game.Game, player uuid.UUID) int {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return 0
	}
	return p.Hand.Size()
}

// --- effect bodies -----------------------------------------------

// b14DamageEachOpponentGainThatMuch is Creeping Bloodsucker's body:
// the source deals n damage to each opponent, then its controller
// gains life equal to the damage actually dealt — so a prevention
// shield that ate some of it shrinks the gain and a damage doubler
// grows it, as printed.
//
// #807: the total comes from DealDamageEachKeyedForEffect's
// continuation, which reports what really landed (a keyed tail, #4253, so
// a CR 616 prompt over one opponent's damage is a restore point). This used to read
// each opponent's life total back on the line after damaging them, and
// a damage event runs the CR 614 window — so two DIFFERENT damage
// replacements on one opponent pause it on a CR 616 ordering prompt,
// the read-back happens before the prompt is answered, and that
// opponent counts as having taken nothing. Same bug #793 fixed on the
// life side, same shape of fix.
func B14DamageEachOpponentGainThatMuch(g *game.Game, item *game.StackItem, n int) error {
	if n <= 0 {
		return nil
	}
	ctx := NewContext(g, item)
	return g.DealDamageEachKeyedForEffect(ctx.Source(), ctx.Opponents(), n, ctx.Tail(GainLifeEqualToDamageDealt))
}

// gainLifeEqualToDamageDealt is "you gain life equal to the damage dealt
// this way", told the damage dealt as its Amount: the tail's Player gains
// it, from its Source. Shared by every "deals N damage …, you gain life
// equal to the damage dealt this way" (Creeping Bloodsucker, Rite of
// Consumption). An on-disk key.
var GainLifeEqualToDamageDealt = game.RegisterTail("then/gain-life-equal-to-damage-dealt", func(g *game.Game, o game.TailOutcome) error {
	if o.Amount <= 0 {
		return nil
	}
	return g.ChangePlayerLifeForEffect(o.Tail.Source, o.Tail.Player, o.Amount)
})

// b14EachOpponentMillsUntilLand is Consuming Aberration's rider:
// every opponent reveals cards from the top of their library until
// they reveal a land card, then puts all of those cards into their
// graveyard. The run is chosen up front against the pre-move copies
// (b14MillUntilLand), so one opponent's paused leg neither shortens
// their run nor re-mills the card it is waiting on; an opponent whose
// library holds no land mills the whole thing, as printed (and takes
// the empty-library loss only if they then have to draw).
func B14EachOpponentMillsUntilLand(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	// One opponent at a time in APNAP order (CR 101.4, #4268): each run starts
	// from the previous one's continuation, so at most one prompt is open. The
	// chain is keyed (#4253).
	return EachPlayerInTurn(g, ctx.ItemTail(b14MillUntilLandStep), ctx.Opponents(), nil, game.KeyedTail{}, b14MillUntilLandAct)
}

// b14MillUntilLandStep is one opponent's step of Consuming Aberration's
// chain. An on-disk key.
var b14MillUntilLandStep = RegisterEachPlayerStep("each-player/mill-until-land-step", b14MillUntilLandAct)

// b14MillUntilLandAct is one opponent's reveal-and-mill.
func b14MillUntilLandAct(ctx *Context, opp uuid.UUID, _ int, step game.KeyedTail) error {
	return b14MillUntilLandThen(ctx, opp, step)
}

// b14MillUntilLand reveals cards off the top of one player's library
// until a land has been revealed, then puts all of them into the
// graveyard.
//
// S22: the reveal is now a real reveal. This helper used to mill
// straight to the graveyard and declare the reveal unmodelled on the
// grounds that the graveyard is public, so the table sees the same
// cards a moment later — true, and not the same thing. What the table
// could not see was WHICH cards this trigger turned over as opposed
// to which arrived from something else resolving in the same window,
// and on an opponent's board a twenty-card run reads as a wall of
// graveyard motion with no cause attached to it.
//
// The run is measured first, read-only, so the whole thing is one
// announcement rather than one per card.
//
// #993: the mill underneath is the primitive's own `Until` run, not a
// hand-rolled loop. The loop read the top of the library, milled one
// card, and asked whether the card it had read was a land — which is
// the #911 shape with a mill in the middle of it, and it did not merely
// mispay a clause, it SPUN. Before ADR 0115 a milled commander's
// CR 903.9 prompt left the card exactly where it was (`millPlanLocked`),
// so the next pass read the same top card, milled it again, and went
// round until the 1000-iteration fuse blew or the player answered. A
// milled commander now lands in the graveyard and is offered the
// command zone afterwards (CR 903.9a), so that exact spin cannot
// happen. MillToZone still chooses the whole run up front against the
// pre-move copies — the same cards the reveal above named — so no
// pass re-reads anything, and the run ends where the card says it ends.
func b14MillUntilLand(ctx *Context, player uuid.UUID) error {
	return b14MillUntilLandThen(ctx, player, game.KeyedTail{})
}

// b14MillUntilLandThen is b14MillUntilLand for a caller that chains: `then`
// runs once the run has settled, with the cards that reached the graveyard, at
// once on a clean run and from the answer when a prompt paused it. It may be nil.
func b14MillUntilLandThen(ctx *Context, player uuid.UUID, then game.KeyedTail) error {
	if p := ctx.PlayerByID(player); p != nil && p.Library != nil {
		run := make([]uuid.UUID, 0, 8)
		for i := len(p.Library.Cards) - 1; i >= 0; i-- {
			run = append(run, p.Library.Cards[i].InstanceID)
			if p.Library.Cards[i].IsLand() {
				break
			}
		}
		if err := (RevealCards{
			Player: player,
			Cards:  run,
			Reason: "reveal from the top until a land card",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	// N: 0 with an Until is "no limit but the library", which is the
	// whole of "until they reveal a land card" — the card that ends the
	// run is milled too.
	//
	// #1161: an Until run SEQUENCES, so the land that ends the run is
	// the land that ARRIVED. (A milled commander used to hold the run on
	// its owner's CR 903.9 prompt; since ADR 0115 it lands in the
	// graveyard and the run goes on.) The other
	// seats' runs are unaffected — each is its own instruction.
	//
	// #1176: and the run REPEATS a one-card mill, so a mill-amount
	// replacement (Bruvac the Grandiloquent under an opponent's
	// control) doubles each repetition and the land that ends it can
	// arrive beside a second card.
	mill := MillToZone{
		Player: player,
		Until:  UntilLand,
	}
	if !then.IsZero() {
		// A chained caller (eachPlayerInTurn) hands a registered tail:
		// the keyed run (#4253 slice 9).
		return ctx.Game.MillToZoneKeyedForEffect(player, 0, game.ZoneGraveyard, mill.Until, then)
	}
	return mill.Apply(ctx)
}

// b14MoveChosenCounters is Resourceful Defense's activated ability:
// the controller chooses how many counters of each kind to move from
// `from` (any number), as the ability resolves, and exactly those move to
// `to`. Both must be on the battlefield; the removal goes through the same
// counter primitive as the placement, so a doubler sees the placement and
// nothing sees a removal it should not.
func b14MoveChosenCounters(ctx *Context, from, to uuid.UUID) error {
	if z := ctx.Game.FindCardZoneForEffect(to); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	return resourcefulDefenseMoves.Choose(ctx, from, []uuid.UUID{to}, 0, "Resourceful Defense — move any number of counters")
}

// resourcefulDefenseMoves is Resourceful Defense's clause (#4294): the
// counts chosen on `from` move onto `to`, which rides the prompts as the
// clause's extra ID.
var resourcefulDefenseMoves = RegisterCounterChoice("number/resourceful-defense-move-counters", nil,
	func(ctx *Context, from uuid.UUID, extra []uuid.UUID, picked map[string]int) error {
		if len(extra) == 0 {
			return nil
		}
		to := extra[0]
		if z := ctx.Game.FindCardZoneForEffect(to); z == nil || z.Kind != game.ZoneBattlefield {
			return nil
		}
		// CR 122.5: a counter that can't be put on isn't taken off either.
		if ctx.Game.CantHaveCountersForEffect(to) {
			return nil
		}
		kinds := make([]string, 0, len(picked))
		for kind := range picked {
			kinds = append(kinds, kind)
		}
		sort.Strings(kinds)
		for _, kind := range kinds {
			n := picked[kind]
			src, ok := ctx.Game.LookupCardForEffect(from)
			if !ok {
				return nil
			}
			if have := src.Counters[kind]; have < n {
				n = have
			}
			if n <= 0 {
				continue
			}
			if err := (AddCounter{Target: from, Kind: kind, N: -n}).Apply(ctx); err != nil {
				return err
			}
			if err := (AddCounter{Target: to, Kind: kind, N: n}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

// b14PutCounters puts a set of counters, keyed by kind, on a
// battlefield permanent — Resourceful Defense's trigger. Kinds are
// applied in sorted order so the events are deterministic.
func B14PutCounters(ctx *Context, target uuid.UUID, counters map[string]int) error {
	if z := ctx.Game.FindCardZoneForEffect(target); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	kinds := make([]string, 0, len(counters))
	for kind := range counters {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	for _, kind := range kinds {
		if counters[kind] <= 0 {
			continue
		}
		if err := (AddCounter{Target: target, Kind: kind, N: counters[kind]}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
