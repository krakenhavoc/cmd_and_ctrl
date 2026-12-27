package game

import (
	"github.com/google/uuid"
)

// oathbreaker.go is the Oathbreaker format in the engine (ADR 0249,
// #8522). Oathbreaker is not in the Comprehensive Rules. Its rules are
// the format's own, at oathbreakermtg.org/rules (read for ADR 0249 on
// 2026-12-26; the ADR says how), and where they borrow Commander's they
// use Commander's rules by analogy (CR 903):
//
//   - Each player's command zone holds an Oathbreaker (a planeswalker)
//     and a signature spell (an instant or sorcery). Both are commanders
//     to the engine (Card.IsCommander), so each is cast from the command
//     zone and each pays its own tax: {2} more for each earlier cast of
//     THAT card from the command zone (CR 903.8 by analogy).
//     Player.CommanderCasts is keyed by card, so the two taxes are
//     already separate.
//   - The Oathbreaker goes home by rule 906.10: "If an Oathbreaker would
//     be exiled from anywhere or put into its owner's hand, graveyard, or
//     library from anywhere, its owner may put it into the command zone
//     instead. This replacement effect may apply more than once to the
//     same event." That is commanderZoneReplacement (CR 903.9b's
//     built-in), widened at an Oathbreaker table to a graveyard and exile
//     (oathbreakerReturnReplacesLocked), so the Oathbreaker never reaches
//     either when its owner says yes. A cost that would sacrifice,
//     discard or exile it asks before anything is paid (#8655,
//     oathbreakerCostMovesLocked). Only a mana ability, which cannot stop
//     to ask, still lands it there, and CR 903.9a's state-based action
//     then asks, as a fallback. A "no" is not asked again
//     (ReplacementEvent.oathbreakerDeclined, and for a cost
//     clearOathbreakerDeclinedDueLocked).
//   - Oathbreakers are subject to the legend rule (906.3c). Nothing
//     exempts them: the CR 704.5j check reads every legendary permanent.
//   - Abilities that refer to cards owned outside the game don't function
//     (906.13): outsidePoolOpenLocked is closed for every player at an
//     Oathbreaker table, so a wish, learn, a companion and every other
//     reach outside the game finds nothing.
//   - The signature spell can be cast only while its owner controls
//     their Oathbreaker on the battlefield (signatureSpellRefusalLocked,
//     read by CastGateLocked, so the cast, the bot's enumerator and the
//     view's castable flag all agree).
//   - If the signature spell would go anywhere but the stack or the
//     command zone, it goes to the command zone instead. That is not a
//     choice, and the format says it takes precedence over other
//     replacements (buyback is its example): signatureSpellZoneReplacement
//     is Preemptive, and the stack exit routes it home before any
//     resolution exit is offered (routeStackCardToGraveyardLocked).
//   - There is no commander damage (FormatSpec.NoCommanderDamage).
//   - A card's "your commander" means the Oathbreaker alone (rule 906.14,
//     owner decision on #8522): card text reads CommanderForEffect and
//     CommanderCastsForEffect, which leave the signature spell out. The
//     format's own rules above still read IsCommander.
//   - 20 life and 60-card decks (the format row in format.go).
//
// Nothing here adds a field reachable from Game but the one card flag,
// Card.IsSignatureSpell, and a partner pair's spell-to-Oathbreaker map,
// Player.SignatureSpellOathbreakers (#8561, oathbreaker_partner.go). The
// snapshot carries both additively.

// OathbreakerStartingLife is each player's starting life total at an
// Oathbreaker table (ADR 0249).
const OathbreakerStartingLife = 20

// OathbreakerDeckSize is the exact size of an Oathbreaker deck, the
// Oathbreaker and the signature spell included (ADR 0249).
const OathbreakerDeckSize = 60

// signatureSpellNoOathbreaker is the cast gate's reason when a signature
// spell is cast without its Oathbreaker on the battlefield. Player-facing.
const signatureSpellNoOathbreaker = "You can cast your signature spell only while your Oathbreaker is on the battlefield under your control"

// SignatureSpell reports whether c is an Oathbreaker deck's signature
// spell: stamped so, and still a commander card (a token or a copy is
// neither, CR 903.3 by analogy).
func (c *Card) SignatureSpell() bool {
	return c != nil && c.IsSignatureSpell && c.IsCommander && !c.IsToken()
}

// CommanderForEffect reports whether a rule or an effect that refers to a
// commander means c: "your commander", "commanders you control", "a
// commander spell", "noncommander", a count of the times you've cast your
// commander, and every other such reference in a card's text. It is
// IsCommander, less an Oathbreaker deck's signature spell: official
// Oathbreaker rule 906.14 says "If another rule or effect refers to your
// commander, it instead refers to your Oathbreaker" (owner decision on
// #8522, 2026-12-26; ADR 0249). At any other table it is IsCommander.
//
// The format's own rules still read IsCommander, so the signature spell
// keeps them: it is cast from the command zone, pays its own tax (CR 903.8
// by analogy) and goes home. Only what a card says about "your commander"
// skips it.
func (c *Card) CommanderForEffect() bool {
	return c != nil && c.IsCommander && !c.SignatureSpell()
}

// CommanderCastsForEffect is how many times `player` has cast their
// commander from the command zone this game, as a card's text counts it
// ("for each time you've cast your commander from the command zone this
// game"): Player.CommanderCasts summed over every commander they cast,
// partners included, less the casts of a signature spell (rule 906.14,
// CommanderForEffect). The signature spell's own tax still reads its own
// entry. Zero for a player who is not seated.
//
// Caller must hold g.mu.
func (g *Game) CommanderCastsForEffect(player uuid.UUID) int {
	p := g.playerByIDLocked(player)
	if p == nil {
		return 0
	}
	n := 0
	for id, casts := range p.CommanderCasts {
		if c := g.findCardByIDLocked(id); c != nil && c.SignatureSpell() {
			continue
		}
		n += casts
	}
	return n
}

// isOathbreakerTableLocked reports whether the table plays Oathbreaker.
func (g *Game) isOathbreakerTableLocked() bool {
	return g.Settings.FormatSpec().Oathbreaker
}

// oathbreakerReturnReplacesLocked reports whether rule 906.10's
// replacement covers c on its way to a graveyard or exile: c is an
// Oathbreaker (a commander card that is not a signature spell, which has
// its own mandatory return) at an Oathbreaker table. Everywhere else a
// commander headed there is CR 903.9a's, after the move (ADR 0115).
//
// Caller must hold g.mu.
func (g *Game) oathbreakerReturnReplacesLocked(c Card) bool {
	return g.isOathbreakerTableLocked() && c.IsCommander && !c.IsToken() && !c.SignatureSpell()
}

// clearCommanderReturnDueLocked clears CR 903.9a's mark on a card its
// owner has already declined to send home (rule 906.10, ADR 0249 rule
// 6), wherever the move put it.
//
// Caller must hold g.mu.
func (g *Game) clearCommanderReturnDueLocked(cardID uuid.UUID) {
	if c := g.findCardByIDLocked(cardID); c != nil {
		c.CommanderReturnDue = false
	}
}

// stampSignatureSpellsLocked marks p's signature spell as the game
// begins at an Oathbreaker table: the command-zone commander card whose
// type line is an instant or a sorcery. The deck check
// (deck.validateOathbreaker) has already said there is one of each; a
// table that skipped it (a sandbox deck) just gets every such card
// stamped. At any other table it clears the stamp, so a restarted game
// whose format changed in the lobby holds no stale one.
//
// Caller must hold g.mu (write).
func (g *Game) stampSignatureSpellsLocked(p *Player) {
	if p == nil || p.Command == nil {
		return
	}
	oath := g.isOathbreakerTableLocked()
	for i := range p.Command.Cards {
		c := &p.Command.Cards[i]
		c.IsSignatureSpell = oath && c.IsCommander && !c.IsToken() && (c.IsInstant() || c.IsSorcery())
	}
	// #8561: a partner pair's spells, each with its own Oathbreaker.
	g.pairSignatureSpellsLocked(p)
}

// controlsOwnOathbreakerLocked reports whether player controls their
// own Oathbreaker on the battlefield: a commander card of theirs that is
// not their signature spell.
//
// Caller must hold g.mu.
func (g *Game) controlsOwnOathbreakerLocked(player uuid.UUID) bool {
	return g.controlsOathbreakerLocked(player, uuid.Nil)
}

// controlsOathbreakerLocked is controlsOwnOathbreakerLocked narrowed to
// one Oathbreaker, by instance ID, when want is set: a partner deck's
// signature spell needs its own (#8561).
//
// Caller must hold g.mu.
func (g *Game) controlsOathbreakerLocked(player, want uuid.UUID) bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if want != uuid.Nil && c.InstanceID != want {
			continue
		}
		if c.IsCommander && !c.SignatureSpell() && !c.IsToken() &&
			c.Controller == player && c.CommanderPlayer() == player {
			return true
		}
	}
	return false
}

// signatureSpellRefusalLocked is the Oathbreaker clause of the cast gate:
// a signature spell can be cast only while its caster controls their own
// Oathbreaker on the battlefield. Nil for every other card.
//
// Caller must hold g.mu.
func (g *Game) signatureSpellRefusalLocked(caster uuid.UUID, card Card) *CantCastError {
	if !card.SignatureSpell() {
		return nil
	}
	// #8561: a partner deck's spell needs its own Oathbreaker.
	if own := g.signatureSpellOathbreakerLocked(&card); own != uuid.Nil {
		if g.controlsOathbreakerLocked(caster, own) {
			return nil
		}
		return &CantCastError{Reason: signatureSpellNoOwnOathbreaker}
	}
	if g.controlsOwnOathbreakerLocked(caster) {
		return nil
	}
	return &CantCastError{Reason: signatureSpellNoOathbreaker}
}

// commanderDamageCountsLocked reports whether a commander's damage is
// tallied at this table (CR 903.10a). Oathbreaker has none.
//
// Caller must hold g.mu.
func (g *Game) commanderDamageCountsLocked() bool {
	return !g.Settings.FormatSpec().NoCommanderDamage
}

// signatureSpellZoneReplacement sends a signature spell that would go
// anywhere but the stack or the command zone to its owner's command zone
// instead (ADR 0249). Mandatory, and Preemptive, because the format puts
// it ahead of every other replacement.
var signatureSpellZoneReplacement = ReplacementEffect{
	Watches:    []EventKind{EventZoneMove, EventDiscardCard},
	Preemptive: true,
	AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
		if !isExitMove(ev.Kind) {
			return false
		}
		switch ev.NewZone {
		case ZoneCommand, ZoneStack:
			return false
		}
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || !card.SignatureSpell() {
			return false
		}
		owner := g.playerByIDLocked(card.CommanderPlayer())
		return owner != nil && !owner.Eliminated
	},
	Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return nil
		}
		ev.NewZone = ZoneCommand
		ev.NewZoneOwner = card.CommanderPlayer()
		return nil
	},
	Controller: func(ev *ReplacementEvent, g *Game, _ *Card) uuid.UUID {
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return uuid.Nil
		}
		return card.CommanderPlayer()
	},
	Label: "Signature spell returns to the command zone",
}

// oathbreakerCostMovesLocked is rule 906.10 for a COST (#8655): the
// cards a payment is about to put into a graveyard or exile that are an
// Oathbreaker at an Oathbreaker table, each paired with that zone, for
// askCostCommanderLocked. Since ADR 0115 the ask-first gate takes only
// hand and library moves, and a commander sacrificed, discarded or
// exiled to pay a cost is offered the command zone afterwards (CR
// 903.9a). Rule 906.10 is a replacement for those moves as well, so the
// Oathbreaker is asked BEFORE the payment, the same way a returned
// commander is, and on a yes it never reaches the graveyard or exile:
// the answer rides each move (zoneRoute.commanderAnswer) and the
// built-in applies as a mandatory replacement there. At any other table,
// and for every other card, it returns nothing, so Commander is
// unchanged.
//
// A mana ability asks too when a player activates it directly (#8675,
// manaActivationMayParkLocked): it parks before it begins, as a CR 602
// activation does. One activated inside a resolution or while a prompt is
// open still cannot ask: CR 605.3a gives it no window, and there is no
// announcement of its own to make again. An Oathbreaker paid to one of
// those lands first and CR 903.9a asks afterwards.
//
// Caller must hold g.mu.
func (g *Game) oathbreakerCostMovesLocked(to ZoneKind, ids ...uuid.UUID) []costCommanderMove {
	if !g.isOathbreakerTableLocked() {
		return nil
	}
	var out []costCommanderMove
	for _, id := range ids {
		c, ok := g.LookupCardForEffect(id)
		if !ok || !g.oathbreakerReturnReplacesLocked(c) {
			continue
		}
		out = append(out, costCommanderMove{card: id, to: to})
	}
	return out
}

// clearOathbreakerDeclinedDueLocked is the cost half of a "no" to rule
// 906.10 (#8655): the owner answered before the payment, so the
// Oathbreaker that landed in a graveyard or exile is not asked again by
// CR 903.9a. A commander at any other table keeps its mark.
//
// Caller must hold g.mu.
func (g *Game) clearOathbreakerDeclinedDueLocked(cardID uuid.UUID) {
	c := g.findCardByIDLocked(cardID)
	if c == nil || !c.CommanderReturnDue || !g.oathbreakerReturnReplacesLocked(*c) {
		return
	}
	c.CommanderReturnDue = false
}

// manaActivationMayParkLocked reports whether a mana ability activated now
// can park on rule 906.10's question before it begins (#8675, ADR 0249
// §9): no resolution is running on the Go stack (resolutionDepth) and no
// prompt is open, so the activation is the player's own move and nothing
// waits on its mana. A
// mana ability activated to answer a prompt, or by an effect mid-
// resolution, cannot: its mana is wanted now (CR 605.3a), and it keeps
// the CR 903.9a fallback.
//
// Caller must hold g.mu.
func (g *Game) manaActivationMayParkLocked() bool {
	return g.resolutionDepth == 0 && len(g.PendingChoices) == 0
}
