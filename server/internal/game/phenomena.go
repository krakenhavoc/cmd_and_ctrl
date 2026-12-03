package game

import (
	"github.com/google/uuid"
)

// phenomena.go is phenomena (CR 312, ADR 0216 §7 and slice 5, GAP7 seam
// S7-01, #6479). The rules, quoted from the September 25, 2026 edition
// AGENTS.md §6 pins:
//
//	312.2. Phenomenon cards remain in the command zone throughout the
//	       game, both while they're part of a planar deck and while
//	       they're face up. They're not permanents. They can't be cast.
//	       If a phenomenon card would leave the command zone, it remains
//	       in the command zone.
//	312.5. Each phenomenon card has a triggered ability that triggers
//	       when you encounter it. "When you encounter [this phenomenon]"
//	       means "When you move this card off a planar deck and turn it
//	       face up."
//	312.6. A face-up phenomenon card that's turned face down becomes a
//	       new object.
//	312.7. If a phenomenon card is face up in the command zone, and it
//	       isn't the source of a triggered ability that has triggered
//	       but not yet left the stack, the planar controller planeswalks
//	       the next time a player would receive priority. (This is a
//	       state-based action; see rule 704. See also rule 701.31,
//	       "Planeswalk.")
//	704.6f In a Planechase game, if a phenomenon card is face up in the
//	       command zone, and it isn't the source of a triggered ability
//	       that has triggered but not yet left the stack, the planar
//	       controller planeswalks. See rule 901, "Planechase."
//	701.31d The plane card that's turned face up is the plane the player
//	       planeswalks to. The plane card that's turned face down or that
//	       leaves the game is the plane the player planeswalks away from.
//	       The same is true with respect to phenomena.
//
// What the text settles:
//
//   - Turning a phenomenon face up by planeswalking is a planeswalk to it
//     (701.31d), so EventPlaneswalkTo is emitted as for a plane, and then
//     EventEncounter (312.5), which "when you encounter ~" watches
//     (effects.WhenYouEncounterThis). The starting plane's walk never
//     turns one up (CR 901.5, turnUpStartingPlaneLocked), so nothing is
//     encountered at setup.
//   - The planeswalk away is a state-based action (704.6f), the dungeon
//     completion's shape: it waits while an ability whose source is the
//     phenomenon is waiting to be put on the stack, being announced, on
//     the stack, or paused mid-resolution on a question (that ability has
//     not left the stack yet). It also waits while any question is open,
//     because no player receives priority then (312.7's "the next time a
//     player would receive priority"); that keeps a planeswalk already
//     paused on its own question (the bottom order, Susan Foreman's top
//     two) from being started twice.
//
// The communal deck (ADR 0216 §2, amended for slice 5): the setup asks
// the card database for planes and phenomena. A phenomenon joins only
// when the catalog gives it its triggered ability, so a table
// never meets a phenomenon that would do nothing (the ones C2 leaves out,
// those about the real world, stay out). CR 901.15a allows at most twice
// as many phenomena as players: the deck is shuffled with all of them in,
// and the phenomena beyond that number nearest the bottom are taken out,
// so which ones stay is as random as the shuffle and costs no extra draw
// from the planar stream.

// EventEncounter — a player encountered a phenomenon (CR 312.5): they
// moved it off the planar deck and turned it face up. Actor is that
// player, CardID the phenomenon. Emitted right after the
// EventPlaneswalkTo for the same card.
const EventEncounter EventKind = "encounter"

// IsPhenomenonCard reports whether a planar card is a phenomenon (CR 312)
// rather than a plane.
func IsPhenomenonCard(c *Card) bool { return c != nil && isPhenomenonCard(c) }

// hasEncounterAbility reports whether the catalog gives the phenomenon its
// triggered ability (CR 312.5). Most watch EventEncounter; a playtest card
// that prints "whenever you planeswalk here" watches EventPlaneswalkTo,
// which is the same moment (CR 701.31d), so any catalog trigger counts.
func hasEncounterAbility(c *Card) bool {
	return len(triggersOf(c)) > 0
}

// playablePlanarTemplates drops the phenomena the catalog gives no
// triggered ability (CR 312.5), keeping the order.
func playablePlanarTemplates(templates []Card) []Card {
	out := templates[:0:0]
	for i := range templates {
		if isPhenomenonCard(&templates[i]) && !hasEncounterAbility(&templates[i]) {
			continue
		}
		out = append(out, templates[i])
	}
	return out
}

// capPlanarTemplatesForCheck is the deck as CR 901.15a will see it once
// the phenomena over the cap are taken out (trimPlanarPhenomenaLocked):
// every plane and the first `limit` phenomena. Which phenomena stay is
// decided by the shuffle; for the size and name checks only their number
// matters, and every name is already different.
func capPlanarTemplatesForCheck(templates []Card, limit int) []Card {
	out := make([]Card, 0, len(templates))
	n := 0
	for i := range templates {
		if isPhenomenonCard(&templates[i]) {
			if n >= limit {
				continue
			}
			n++
		}
		out = append(out, templates[i])
	}
	return out
}

// trimPlanarPhenomenaLocked takes out of the shuffled planar deck every
// phenomenon beyond CR 901.15a's cap, keeping those nearest the top.
//
// Caller must hold g.mu (write).
func (g *Game) trimPlanarPhenomenaLocked(players int) {
	if g.PlanarDeck == nil {
		return
	}
	limit := MaxCommunalPlanarPhenomena(players)
	kept := 0
	cards := g.PlanarDeck.Cards
	// The deck is bottom first, top last: walk from the top.
	var drop []uuid.UUID
	for i := len(cards) - 1; i >= 0; i-- {
		if !isPhenomenonCard(&cards[i]) {
			continue
		}
		if kept < limit {
			kept++
			continue
		}
		drop = append(drop, cards[i].InstanceID)
	}
	for _, id := range drop {
		_, _ = g.PlanarDeck.Remove(id)
	}
}

// encounterLocked announces that `player` encountered the face-up
// phenomenon `c` (CR 312.5).
//
// Caller must hold g.mu (write).
func (g *Game) encounterLocked(player uuid.UUID, c *Card) {
	g.EmitEvent(Event{Kind: EventEncounter, Actor: player, CardID: c.InstanceID, PublicNames: map[uuid.UUID]string{c.InstanceID: c.Name}})
}

// phenomenonPlaneswalkSBALocked is CR 704.6f: a face-up phenomenon with
// no ability of it still to leave the stack makes the planar controller
// planeswalk. Reports whether a planeswalk began.
//
// Caller must hold g.mu in write mode.
func (g *Game) phenomenonPlaneswalkSBALocked() bool {
	if g.Planechase == nil || g.PlanarFaceUp == nil || len(g.PendingChoices) > 0 {
		return false
	}
	controller := g.Planechase.Controller
	if !g.playerInGameLocked(controller) {
		return false
	}
	for i := range g.PlanarFaceUp.Cards {
		c := &g.PlanarFaceUp.Cards[i]
		if !isPhenomenonCard(c) || g.roomAbilityOutstandingLocked(c.InstanceID) {
			continue
		}
		return g.PlaneswalkForEffect(controller) == nil
	}
	return false
}

// planarFaceShownLocked is the face a planar die's drawn number shows at
// this table: planarFaceOf, with a blank read as chaos while Chaotic
// Aether's effect lasts (PlanechaseState.BlankIsChaos).
//
// Caller must hold g.mu.
func (g *Game) planarFaceShownLocked(n int) string {
	face := planarFaceOf(n)
	if face == PlanarFaceBlank && g.Planechase != nil && g.Planechase.BlankIsChaos {
		return PlanarFaceChaos
	}
	return face
}

// SetBlankPlanarRollsAreChaosForEffect is Chaotic Aether's "each blank
// roll of the planar die is a {CHAOS} roll until a player planeswalks
// away from a plane". It does nothing at a table not playing Planechase.
//
// Caller must hold g.mu (write).
func (g *Game) SetBlankPlanarRollsAreChaosForEffect() {
	if g.Planechase == nil {
		return
	}
	g.Planechase.BlankIsChaos = true
}

// ModPlanarDieWalkIsChaos is Fixed Point in Time's "until your next turn,
// if a player would planeswalk as a result of rolling the planar die,
// chaos ensues instead" (ADR 0216 slice 5): a stored rule, because it
// outlives the phenomenon, which is planeswalked away from at once. Scope
// ScopeGame. Read by the planeswalking ability as it resolves (CR 901.8,
// planeswalkBody), which is the one planeswalk a planar die roll causes;
// a planeswalk any other effect causes is left alone. Reads nothing.
// On-disk identity: never renamed, never reused.
const ModPlanarDieWalkIsChaos ModKind = "planarDieWalkIsChaos"

// ModEachRollExtraDieIgnoreOne is Probability Flux's "until your next
// turn, if a player would roll one or more dice, instead they roll that
// many dice plus one and ignore one of the results" (ADR 0216 slice 5):
// every roll by any player, planar die included, gets one more die and
// the roller chooses one result to ignore, through the question Squid
// Fire Knight's shield asks (RollOneMoreAndIgnoreOne). Not spent: it
// applies once to each roll while it lasts (CR 614.5). Scope ScopeGame.
// Reads nothing. On-disk identity: never renamed, never reused.
const ModEachRollExtraDieIgnoreOne ModKind = "eachRollExtraDieIgnoreOne"

// planarDieWalkIsChaosLocked reports whether a ModPlanarDieWalkIsChaos
// rule is in force, and its source.
//
// Caller must hold g.mu.
func (g *Game) planarDieWalkIsChaosLocked() (uuid.UUID, bool) {
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		for _, m := range e.Mods {
			if m.Kind == ModPlanarDieWalkIsChaos {
				return e.Source.ID, true
			}
		}
	}
	return uuid.Nil, false
}

// applyEachRollExtraDie is ModEachRollExtraDieIgnoreOne's Replace: one
// more die, and the roller picks the result to ignore.
func applyEachRollExtraDie(e ScopedEffect, ev *ReplacementEvent) {
	label := e.Label
	if label == "" {
		label = e.SourceName
	}
	ev.RollOneMoreAndIgnoreOne(ev.RollPlayer, e.Source.ID, label)
}

// PlanarDieWalksAreChaosUntilYourNextTurnForEffect registers Fixed Point
// in Time's rule for `you`, the phenomenon's controller, until their next
// turn. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) PlanarDieWalksAreChaosUntilYourNextTurnForEffect(source, you uuid.UUID, label string) bool {
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, you,
		[]Mod{{Kind: ModPlanarDieWalkIsChaos}}, g.UntilYourNextTurnDuration(you), label)
}

// EachRollOneMoreDieUntilYourNextTurnForEffect registers Probability
// Flux's replacement for `you`, the phenomenon's controller, until their
// next turn. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) EachRollOneMoreDieUntilYourNextTurnForEffect(source, you uuid.UUID, label string) bool {
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, you,
		[]Mod{{Kind: ModEachRollExtraDieIgnoreOne}}, g.UntilYourNextTurnDuration(you), label)
}
