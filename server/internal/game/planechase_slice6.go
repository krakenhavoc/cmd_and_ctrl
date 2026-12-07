package game

import (
	"github.com/google/uuid"
)

// planechase_slice6.go is ADR 0216 slice 6 (S82 GAP8 seam S8-07, #6479):
// the planar pieces the slice-6 planes print that slices 2–5 left out.
// The rules, quoted from the September 25, 2026 edition AGENTS.md §6
// pins:
//
//	311.7. Each plane card has a triggered ability that triggers
//	       "Whenever chaos ensues." [...] This ability triggers if the
//	       chaos symbol is rolled on the planar die (see rule 901.9b), if
//	       a resolving spell or ability says that chaos ensues, or if a
//	       resolving spell or ability states that chaos ensues for a
//	       particular object. In the last case, the chaos ability can
//	       trigger even if that plane card is still in the planar deck
//	       but revealed. A chaos ability is controlled by the current
//	       planar controller.
//	901.7. Any abilities of a face-up plane card or phenomenon card in
//	       the command zone function from that zone. The card's static
//	       abilities affect the game, its triggered abilities may
//	       trigger, and its activated abilities may be activated.
//	901.11. [...] Continuous effects with durations that last until a
//	       player planeswalks end. [...]
//
// Three pieces, each data on existing records, none a new route from
// Game to a func:
//
//   - Triggered mana abilities of a face-up plane (CR 901.7, CR 605.1b):
//     the mana-trigger gate and judge walk the face-up planar cards
//     beside the battlefield (planarManaTriggerSourcesLocked). Mana
//     Flare's shape on a plane is The Fertile Lands of Saulvinia.
//   - "Until a player planeswalks" (CR 901.11): the duration kind
//     UntilAPlayerPlaneswalks, and the phase-out that lasts as long
//     (Card.PhaseInOnPlaneswalk, Unyaro). Both end in
//     turnPlanarCardFaceUpLocked, the one place a player planeswalks to
//     a card, before EventPlaneswalkTo is announced.
//   - Chaos ensuing for one named planar card (CR 311.7's last case):
//     EventChaosEnsues with CardID set. The harvester reads that card
//     where it is, the planar deck included, and a chaos ability fires
//     only on the card named (effects' chaosEnsued).

// planarManaTriggerSourcesLocked is every face-up planar card, the
// planar half of the mana-trigger walk (CR 901.7). Their Controller is
// the planar controller (setPlanarControllerLocked), so "you" on a plane
// needs no special case. Nil at a table without Planechase.
//
// Caller must hold g.mu.
func (g *Game) planarManaTriggerSourcesLocked() []*Card {
	if g.Planechase == nil || g.PlanarFaceUp == nil {
		return nil
	}
	out := make([]*Card, 0, len(g.PlanarFaceUp.Cards))
	for i := range g.PlanarFaceUp.Cards {
		out = append(out, &g.PlanarFaceUp.Cards[i])
	}
	return out
}

// UntilAPlayerPlaneswalksDuration is "until a player planeswalks" (CR
// 901.11). Needs no game state.
func UntilAPlayerPlaneswalksDuration() Duration { return Duration{Kind: UntilAPlayerPlaneswalks} }

// endPlayerPlaneswalksDurationsLocked ends every UntilAPlayerPlaneswalks
// duration and phases in every permanent that phased out until a player
// planeswalks (CR 901.11): `player` has just planeswalked. Written to
// fresh slices, as endCreatureSpellCastDurationsLocked writes, then a
// sweep.
//
// Caller must hold g.mu (write).
func (g *Game) endPlayerPlaneswalksDurationsLocked() {
	g.endDurationsMatchingLocked(func(d Duration) bool { return d.Kind == UntilAPlayerPlaneswalks && !d.Ended })
	// A player static so ended (Celestine Reef's game-end gates, Eloren
	// Wilds' cast ban) leaves now, not at the next layer pass.
	g.sweepPlayerStaticsLocked(false)
	if g.PhasedOut == nil {
		return
	}
	var in []uuid.UUID
	for i := range g.PhasedOut.Cards {
		if c := &g.PhasedOut.Cards[i]; c.PhaseInOnPlaneswalk && !c.PhasedOutIndirect {
			in = append(in, c.InstanceID)
		}
	}
	if len(in) == 0 {
		return
	}
	g.sweepPhaseInBarsLocked()
	g.phaseInLocked(g.withIndirectlyPhasedAttachmentsLocked(in))
}

// endDurationsMatchingLocked sets Ended on every player static and
// scoped effect whose duration `matches`, written to fresh slices (the
// backing arrays are shared with the undo snapshots), and sweeps the
// scoped statics so the layer pass drops them at once.
//
// Caller must hold g.mu (write).
func (g *Game) endDurationsMatchingLocked(matches func(Duration) bool) {
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		hit := false
		for _, st := range p.Statics {
			if matches(st.Duration) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		next := make([]PlayerStatic, len(p.Statics))
		for i, st := range p.Statics {
			if matches(st.Duration) {
				st.Duration.Ended = true
			}
			next[i] = st
		}
		p.Statics = next
	}
	found := false
	for _, e := range g.ScopedEffects {
		if matches(e.Duration) {
			found = true
			break
		}
	}
	if !found {
		return
	}
	next := make([]ScopedEffect, len(g.ScopedEffects))
	for i, e := range g.ScopedEffects {
		if matches(e.Duration) {
			e.Duration.Ended = true
		}
		next[i] = e
	}
	g.ScopedEffects = next
	g.sweepScopedStaticsLocked(false)
}

// PhaseOutUntilAPlayerPlaneswalksForEffect is "they phase out until a
// player planeswalks" (Unyaro): the named permanents and everything
// attached to them phase out (CR 702.26g), off the untap step's clock,
// and phase in as the next player planeswalks. A named permanent not on
// the battlefield is skipped. Caller must hold g.mu (write).
func (g *Game) PhaseOutUntilAPlayerPlaneswalksForEffect(source uuid.UUID, ids ...uuid.UUID) {
	g.phaseOutLocked(source, ids, phaseOutOptions{UntilPlaneswalk: true})
}

// ChaosEnsuesForPlanarCardForEffect is "chaos ensues on that plane" (CR
// 311.7's last case): the chaos ability of the one planar card `card`
// triggers, controlled by the planar controller, whether that card is
// face up or still in the planar deck (revealed). `player` controls the
// effect and `source` is its card. Nothing happens at a table without
// Planechase or for a card in neither place.
//
// Caller must hold g.mu (write).
func (g *Game) ChaosEnsuesForPlanarCardForEffect(player, source, card uuid.UUID) {
	if g.Planechase == nil || !g.playerInGameLocked(player) || card == uuid.Nil {
		return
	}
	c, ok := g.planarCardForChaosLocked(card)
	if !ok {
		return
	}
	g.EmitEvent(Event{Kind: EventChaosEnsues, Actor: player, Source: source, CardID: card,
		PublicNames: map[uuid.UUID]string{card: c.Name}})
}

// planarCardForChaosLocked is the planar card `id`, face up or in the
// planar deck, with the planar controller as its controller (CR 311.7).
//
// Caller must hold g.mu.
func (g *Game) planarCardForChaosLocked(id uuid.UUID) (Card, bool) {
	if c, ok := g.faceUpPlanarCardLocked(id); ok {
		return *c, true
	}
	if g.PlanarDeck == nil {
		return Card{}, false
	}
	for _, c := range g.PlanarDeck.Cards {
		if c.InstanceID == id {
			c.Controller = g.Planechase.Controller
			return c, true
		}
	}
	return Card{}, false
}

// harvestChaosForPlanarDeckCardLocked is the harvester's walk for chaos
// ensuing on a card still in the planar deck (CR 311.7): that card alone,
// as if face up, under the planar controller. A card face up is already
// walked with the face-up zone.
//
// Caller must hold g.mu in write mode (the notify path does).
func (g *Game) harvestChaosForPlanarDeckCardLocked(pass *harvestPass) {
	ev := pass.ev
	if ev.Kind != EventChaosEnsues || ev.CardID == uuid.Nil || g.PlanarDeck == nil {
		return
	}
	if _, up := g.faceUpPlanarCardLocked(ev.CardID); up {
		return
	}
	c, ok := g.planarCardForChaosLocked(ev.CardID)
	if !ok {
		return
	}
	g.harvestFromZone(pass, &Zone{Kind: ZoneCommand, Owner: c.Owner, Cards: []Card{c}})
}

// RevealTopPlanarCardsForEffect reveals the top `n` cards of the planar
// deck (fewer when it holds fewer) and returns their IDs, top first.
// Nothing moves; each card becomes known to every seat and is announced
// by name (EventPlanarReveal), as RevealPlanarCardsUntilPlanesForEffect
// does. Stairs to Infinity reveals one, Pools of Becoming three. Nil at
// a table not playing Planechase.
//
// Caller must hold g.mu (write).
func (g *Game) RevealTopPlanarCardsForEffect(player uuid.UUID, n int) []uuid.UUID {
	if g.Planechase == nil || n <= 0 {
		return nil
	}
	deck := g.planarDeckForLocked(player)
	viewers := g.seatIDsLocked()
	var out []uuid.UUID
	for i := len(deck.Cards) - 1; i >= 0 && len(out) < n; i-- {
		c := &deck.Cards[i]
		c.AddKnowersAll(viewers)
		out = append(out, c.InstanceID)
		g.EmitEvent(Event{Kind: EventPlanarReveal, Actor: player, CardID: c.InstanceID, PublicNames: map[uuid.UUID]string{c.InstanceID: c.Name}})
	}
	return out
}

// PutRevealedPlanarCardsOnBottomForEffect is "put the revealed cards on
// the bottom of your planar deck in any order": `player` picks which
// goes first while more than one is left (a keyed pick, so the pause is
// a restore point), as Norn's Seedcore's rest goes. A card no longer in
// the planar deck is skipped.
//
// Caller must hold g.mu (write).
func (g *Game) PutRevealedPlanarCardsOnBottomForEffect(player uuid.UUID, ids []uuid.UUID) {
	if g.Planechase == nil {
		return
	}
	g.putRevealedPlanarCardsOnBottomLocked(player, ids)
}

// FaceUpPlanarCardForEffect is a copy of the face-up planar card `id`, or
// ok false when it is not face up. Caller must hold g.mu.
func (g *Game) FaceUpPlanarCardForEffect(id uuid.UUID) (Card, bool) {
	c, ok := g.faceUpPlanarCardLocked(id)
	if !ok {
		return Card{}, false
	}
	return *c, true
}

// planarSelfDoubler is the doubling Fractured Realities leaves on a planar
// card (Card.PlanarTriggersTwice): one more instance of each of its own
// triggered abilities (CR 603.2d), named after the phenomenon. Nil for
// every other source.
func planarSelfDoubler(source Card) []doublerRef {
	if !source.PlanarTriggersTwice {
		return nil
	}
	return []doublerRef{{id: source.InstanceID, name: "Fractured Realities"}}
}

// clearPlanarTriggersTwiceLocked takes Fractured Realities' doubling off
// the planar card `id`, wherever it is in the planar zones.
//
// Caller must hold g.mu (write).
func (g *Game) clearPlanarTriggersTwiceLocked(id uuid.UUID) {
	for _, z := range []*Zone{g.PlanarDeck, g.PlanarFaceUp} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == id {
				z.Cards[i].PlanarTriggersTwice = false
			}
		}
	}
}

// PlaneswalkToRevealedTriggeringTwiceForEffect is Fractured Realities'
// "simultaneously planeswalk to both of them. [...] For each of those
// planes, if a triggered ability of that plane triggers, that ability
// triggers an additional time. (This includes abilities that trigger when
// you planeswalk there.)": PlaneswalkToRevealedForEffect with each plane
// of `to` marked first, so the planeswalk to it already triggers twice.
// A planeswalk that does not happen (a replacement, CR 701.31a's planar
// controller) leaves no mark behind. Reports whether it planeswalked.
//
// Caller must hold g.mu (write).
func (g *Game) PlaneswalkToRevealedTriggeringTwiceForEffect(player uuid.UUID, to []uuid.UUID) bool {
	if g.Planechase == nil || g.PlanarDeck == nil {
		return false
	}
	for i := range g.PlanarDeck.Cards {
		for _, id := range to {
			if g.PlanarDeck.Cards[i].InstanceID == id {
				g.PlanarDeck.Cards[i].PlanarTriggersTwice = true
			}
		}
	}
	moved := g.PlaneswalkToRevealedForEffect(player, to)
	if !moved {
		for _, id := range to {
			if !g.planarFaceUpLocked().Contains(id) {
				g.clearPlanarTriggersTwiceLocked(id)
			}
		}
	}
	return moved
}
