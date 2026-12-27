package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activation_conditions.go — builders for an ability's "Activate only
// if …" and "Activate only during …" instructions (CR 602.1b, #743,
// ADR 0020's activation-condition addendum).
//
// Each builder returns the closure ActivatedAbility.Condition and
// ManaAbility.Condition both take, so a helper written for one kind of
// ability works for the other. ControlsAtLeast, the first of them,
// predates this file and lives in mana_derivation.go.
//
// The contract every closure here keeps:
//
//   - READ-ONLY. It runs under g.mu — for write inside the activation,
//     for read in the view and the legal enumerator — so it reads
//     BattlefieldCardsForEffect, PlayerByIDForEffect, g.Turn and
//     g.Seats, and never a public locking accessor.
//   - PUBLIC INFORMATION ONLY. Every viewer receives the
//     condition_unmet flag the view computes from it.
//   - "You" is `controller`, the activating player; "this" is `source`.
//
// A builder is added with its first card, not before. Append-only: a
// card PR adds a builder, it does not change what an existing one
// means.

// ActivationCondition is the shape of ActivatedAbility.Condition and
// ManaAbility.Condition.
type ActivationCondition = func(g *game.Game, controller, source uuid.UUID) bool

// IsYourTurn is "it's your turn" for `controller`: they are an active
// player. Under shared team turns the turn is the team's (CR 805.4a), so
// it is each teammate's turn (#8703, ADR 0248 §7); at any other table it
// is the active seat's alone. A card asks this, never Turn.ActiveSeat,
// which names only the active team's primary player. It takes no lock,
// because a condition already runs under g.mu.
func IsYourTurn(g *game.Game, controller uuid.UUID) bool {
	return g != nil && g.IsActiveTeamPlayerLocked(controller)
}

// DuringYourTurn — "Activate only during your turn" (Sanctum of
// Eternity). Any step of your turn, with or without an item on the
// stack; not a sorcery-speed window.
func DuringYourTurn() ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		return IsYourTurn(g, controller)
	}
}

// DuringStep — "Activate only during the end of combat step"
// (Desert). Any player's such step, since the printed clause names a
// step and not a turn; pair it with DuringYourTurn when a card wants
// both.
//
// Deliberately NOT SorcerySpeed: a sorcery-speed gate means "your
// main phase with an empty stack", which would forbid exactly the
// window this clause OPENS. The two are different instructions and
// #743 exists because the engine used to conflate them.
func DuringStep(step game.Step) ActivationCondition {
	return func(g *game.Game, _, _ uuid.UUID) bool {
		return g.Turn.Step == step
	}
}

// BeforeAttackersAreDeclared — "Activate only before attackers are
// declared" (Arcum's Whistle, Norritt) and, paired with DuringYourTurn
// or an opponent's-turn gate, "Activate only during your turn, before
// attackers are declared" (Diaochan, Artful Beauty and the Portal Three
// Kingdoms creatures; #4062).
//
// True until the first declare attackers step of the turn begins, or the
// turn's combat is skipped (Game.BeforeAttackersWindowClosedForEffect),
// then false for the rest of the turn: the ruling on Diaochan is that
// with several combat phases the ability "can only be activated before
// the beginning of the declare attackers step of the first combat phase
// in that turn". So the beginning of combat step is still inside the
// window and the declare attackers step is not. On a turn whose combat
// phase is skipped the window closes when the precombat main phase ends
// (CR 506.8e for a spell, CR 506.8g for an ability; #4180).
//
// It says nothing about whose turn it is: pair it with DuringYourTurn
// (DuringYourTurnBeforeAttackersAreDeclared) when the card prints that, as
// every card but Arcum's Whistle and Norritt does.
func BeforeAttackersAreDeclared() ActivationCondition {
	return func(g *game.Game, _, _ uuid.UUID) bool {
		return !g.BeforeAttackersWindowClosedForEffect()
	}
}

// DuringYourTurnBeforeAttackersAreDeclared is "Activate only during
// your turn, before attackers are declared": DuringYourTurn and
// BeforeAttackersAreDeclared together (#4062).
func DuringYourTurnBeforeAttackersAreDeclared() ActivationCondition {
	return AllConditions(DuringYourTurn(), BeforeAttackersAreDeclared())
}

// countControlled counts the battlefield permanents `player` controls
// that match.
func CountControlled(g *game.Game, player uuid.UUID, match func(game.Card) bool) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && match(c) {
			n++
		}
	}
	return n
}

// eachOpponent calls fn for every seated, non-eliminated opponent of
// `controller` (CR 102.3), and reports whether fn returned true for any.
func EachOpponent(g *game.Game, controller uuid.UUID, fn func(opponent uuid.UUID) bool) bool {
	for _, p := range g.Seats {
		if p == nil || !PlayerIsAnOpponent(g, controller, p.ID) || p.Eliminated {
			continue
		}
		if fn(p.ID) {
			return true
		}
	}
	return false
}

// OpponentControlsAtLeast — "Activate only if an opponent controls
// four or more lands" (Tectonic Edge). True when ONE opponent controls
// at least n on their own: in a four-player game the opponents' lands
// are not added together.
func OpponentControlsAtLeast(n int, match func(game.Card) bool) ActivationCondition {
	return func(g *game.Game, controller, source uuid.UUID) bool {
		// The match's words are the source's text (CR 612.2, #3872).
		reader := g.TextReaderOfForEffect(source)
		lent := func(c game.Card) bool { return match(game.ThroughTextOf(reader, c)) }
		return EachOpponent(g, controller, func(opp uuid.UUID) bool {
			return CountControlled(g, opp, lent) >= n
		})
	}
}

// OpponentControlsMore — "Activate only if an opponent controls more
// lands than you" (Weathered Wayfarer). The same per-opponent
// comparison Keeper of the Accord's intervening-if makes, against the
// activator's own count.
func OpponentControlsMore(match func(game.Card) bool) ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		return EachOpponent(g, controller, func(opp uuid.UUID) bool {
			return B11OpponentControlsMoreThanYou(g, controller, opp, match)
		})
	}
}

// GraveyardAtLeast — threshold, "Activate only if there are seven or
// more cards in your graveyard" (Barbarian Ring, Cephalid Coliseum).
// A nil match counts every card.
func GraveyardAtLeast(n int, match func(game.Card) bool) ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		p := g.PlayerByIDForEffect(controller)
		if p == nil || p.Graveyard == nil {
			return false
		}
		count := 0
		for _, c := range p.Graveyard.Cards {
			if match == nil || match(c) {
				count++
			}
		}
		return count >= n
	}
}

// NoCardsInHand — "Activate only if you have no cards in hand" (Sea
// Gate Wreckage). A hand's size is public; its contents are not read.
func NoCardsInHand() ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		p := g.PlayerByIDForEffect(controller)
		return p != nil && (p.Hand == nil || len(p.Hand.Cards) == 0)
	}
}

// HandSizeAtLeast — "Activate only if you have seven or more cards in
// your hand" (Resonating Lute). A hand's size is public; its contents
// are not read.
func HandSizeAtLeast(n int) ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		p := g.PlayerByIDForEffect(controller)
		return p != nil && p.Hand != nil && len(p.Hand.Cards) >= n
	}
}

// SourceHasCountersAtLeast — "Activate only if this enchantment has
// four or more quest counters on it" (Luminarch Ascension).
func SourceHasCountersAtLeast(kind string, n int) ActivationCondition {
	return func(g *game.Game, _, source uuid.UUID) bool {
		c, ok := g.LookupCardForEffect(source)
		return ok && c.Counters[kind] >= n
	}
}

// LifeAtLeastAboveStarting — "Activate only if you have at least 7
// life more than your starting life total" (Speaker of the Heavens).
// The starting total is the player's own (StartingLifeFor).
func LifeAtLeastAboveStarting(n int) ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		p := g.PlayerByIDForEffect(controller)
		return p != nil && p.Life >= StartingLifeOfPlayer(g, p)+n
	}
}

// MatchCreatureWithPowerAtLeast matches a creature whose current
// power is at least n — Bonders' Enclave's "a creature with power 4
// or greater". Post-layer, counters included.
func MatchCreatureWithPowerAtLeast(n int) func(game.Card) bool {
	return func(c game.Card) bool {
		return c.IsCreature() && c.CurrentPower() >= n
	}
}

// MatchColor matches a permanent of the given colour letter —
// Leechridden Swamp's "two or more black permanents". Reads
// Card.HasColorWord, the same colour test the target predicates use,
// so the colour is read as the lending evaluator's source text says it
// (ControlsAtLeast, CR 612.2, #3872).
func MatchColor(color string) func(game.Card) bool {
	return func(c game.Card) bool { return c.HasColorWord(color) }
}

// MatchLegendaryCreature matches a legendary creature — Rivendell's
// and Minas Tirith's "if you control a legendary creature". The same
// test b08ControlsLegendaryCreature makes for their entry.
func MatchLegendaryCreature(c game.Card) bool {
	return c.IsCreature() && c.IsLegendary()
}

// AllConditions is the AND of several activation conditions, for a
// card that prints two of them in one sentence — Vivi Ornitier's
// "Activate only during your turn and only once each turn".
//
// Every condition must hold. An empty list is true, which is the
// identity an unconditional ability already has. The conditions are
// asked in the order given and the walk stops at the first false, so
// a cheap gate (whose turn is it) can be written before an expensive
// one (a walk of this turn's events).
func AllConditions(conds ...ActivationCondition) ActivationCondition {
	return func(g *game.Game, controller, source uuid.UUID) bool {
		for _, cond := range conds {
			if cond != nil && !cond(g, controller, source) {
				return false
			}
		}
		return true
	}
}

// SourceIsAttacking — "Activate only if this creature is attacking"
// (Glint-Horn Buccaneer). Reads Card.AttackingTarget directly: a
// non-nil target means DeclareAttacker has marked the permanent an
// attacker and it hasn't left combat since (ClearCombat and a zone
// exit both clear the field).
func SourceIsAttacking() ActivationCondition {
	return func(g *game.Game, _, source uuid.UUID) bool {
		c, ok := g.LookupCardForEffect(source)
		return ok && c.AttackingTarget != uuid.Nil
	}
}

// DuringYourUpkeep — "Activate only during your upkeep" (Magus of the
// Mirror). Both halves are load-bearing: the step is the upkeep AND
// the activator is the active player, so an opponent's upkeep is not
// a window. Not a sorcery-speed gate — the upkeep is not a main
// phase, and SorcerySpeed would forbid exactly the step the card
// opens.
func DuringYourUpkeep() ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		return g.Turn.Step == game.StepUpkeep && IsYourTurn(g, controller)
	}
}

// OncePerTurnActivation — "Activate only once each turn" (CR 602.1b)
// on an ordinary activated ability with no cost component of its own
// to carry the limit (a loyalty ability gets its once-per-turn from
// LoyaltyCost; this is for everything else — Beledros Witherbloom's
// "Pay 10 life: Untap all lands you control").
//
// Reads Game.ActivatedThisTurn(source, label): the per-OBJECT (CR
// 400.7) count of how many times THIS ability has been ACTIVATED this
// turn. Since the Condition runs at announce — before any cost is
// paid, and the enumerator and the view consult the same closure — a
// second attempt this turn is never offered rather than paid for and
// then doing nothing.
//
// #1213 moved it off ResolvedThisTurn. The rule counts announcements
// (CR 602.1b, "Activate only once each turn"), and the two tallies
// disagree in both directions on a printed line:
//
//   - two activations held on the stack at once both RESOLVE later, so
//     a resolution count let the second one be announced — stronger
//     than printed, the #259 direction;
//   - an activation countered or fizzled never resolves, so a
//     resolution count handed the player a second use of an ability
//     they had already spent.
//
// The activation tally (activation_tally.go, #1181/#1183) is written
// at the announce on both activation paths, which is exactly where the
// rule is read.
//
// label must equal the ability's own Label exactly, the same contract
// ActivatedThisTurn keeps for every other reader of the per-object
// tally.
//
// It is AtMostNActivationsPerTurn with n = 1.
func OncePerTurnActivation(label string) ActivationCondition {
	return AtMostNActivationsPerTurn(label, 1)
}

// AtMostNActivationsPerTurn — "Activate no more than twice each turn"
// (CR 602.1b, #5752: Roterothopter) and, at n = 1, "Activate only once
// each turn". The ability may be announced while fewer than n
// activations of it have been made this turn, so the (n+1)th is never
// offered. It reads the same per-object announce tally as
// OncePerTurnActivation (Game.ActivatedThisTurn), so an activation still
// on the stack, countered or fizzled counts, a new object (CR 400.7)
// starts at zero, the count starts over each turn, and a change of
// controller keeps it (CR 602.5b). An n below 1 never allows the ability.
//
// label must equal the ability's own Label exactly.
func AtMostNActivationsPerTurn(label string, n int) ActivationCondition {
	return func(g *game.Game, _, source uuid.UUID) bool {
		return g.ActivatedThisTurn(source, label) < n
	}
}

// OnlyAsAnInstant — "Activate only as an instant" on a MANA ability
// (#1600): Lion's Eye Diamond, Diamond Lion. True only while the
// activator could cast an instant (CR 602.5e, CR 117.1a: any time they
// have priority), which is never in the middle of casting a spell or of a
// resolution — the windows CR 605.3a otherwise opens to every mana
// ability. See game.InstantWindowOpenForEffect for what the window is
// and why it is the legal enumerator's own reading of "may act now".
//
// Mana abilities only. A CR 602 ability is instant-speed already
// (CR 117.1b) and the dispatcher holds it to priority, so on one this
// would say nothing new.
//
// The auto-tapper is the other half of "never mid-cast", and it is NOT
// this closure's: the planner runs inside a cast, while the caster
// holds priority, so the window reads open there. What keeps both
// printed cards out of every plan is their "Discard your hand" — the
// auto-tapper refuses any discard component (autoTapAbilityAccepts).
// A future card that printed the restriction beside a cost the planner
// accepts would need the planner taught about it first.
func OnlyAsAnInstant() ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		return g.InstantWindowOpenForEffect(controller)
	}
}

// ACreatureDiedThisTurn is "Activate only if a creature died this turn"
// (Barad-dûr): the table-wide per-turn tally of creatures that went to
// a graveyard from the battlefield, tokens included, read off the
// last-known battlefield characteristics (b11CreaturesDiedThisTurn).
func ACreatureDiedThisTurn() ActivationCondition {
	return func(g *game.Game, _, _ uuid.UUID) bool {
		return B11CreaturesDiedThisTurn(g) > 0
	}
}

// DuringYourTurnBeforeTheEndStep — "…but only during their turn before
// the end step" (Mana Cache, #1864). "Their" is the activator (CR
// 109.5: the condition's `controller` is whoever activates, which on an
// any-player row is not the permanent's controller), and "before the
// end step" is every step of the turn that comes before it: the
// beginning phase, both main phases and combat, extra ones included. The
// end step and the cleanup step are not.
func DuringYourTurnBeforeTheEndStep() ActivationCondition {
	return func(g *game.Game, controller, _ uuid.UUID) bool {
		if !IsYourTurn(g, controller) {
			return false
		}
		return g.Turn.Step != game.StepEnd && g.Turn.Step != game.StepCleanup
	}
}
