package game

import "github.com/google/uuid"

// autotap_held_cost.go — #7677: a held card is weighed at what it would
// cost to cast now, not at what is printed on it.
//
// A payment keeps mana for the cards its player still holds (the held
// cards' judge, autotap_held.go, and the generic recruit's colour hold,
// handNeedsFor). Read at the printed cost, a commander its tax puts out
// of reach still had two lands kept for it, and a card a Goblin
// Electromancer brings into reach was given up.

// heldCostLocked is what casting `c` out of `zone` (`controller`'s hand
// or command zone) would cost now, X as zero: priceCastLocked's total,
// with the commander tax and the board's increases and reductions in it,
// for a cast that announces nothing, or, off its player's turn, only the
// optional cost that lets it be cast at instant speed (#9668,
// heldWindowCostsLocked). ok is false for a cost that cannot
// be read.
//
// The printed cost stands, as before, for a card the pricer refuses, and
// for one that a "next spell you cast" promise reprices: the payment
// being planned may be the spell that spends the promise.
//
// Caller must hold g.mu.
func (g *Game) heldCostLocked(controller uuid.UUID, c *Card, zone ZoneKind) (ParsedCost, bool) {
	// tap47 (#8165): a card cast out of the graveyard or exile has no
	// printed price there to fall back on.
	if zone == ZoneGraveyard || zone == ZoneExile {
		return g.heldOffHandCostLocked(controller, c, zone)
	}
	printed, err := ParseCost(c.ManaCost)
	if err != nil {
		return ParsedCost{}, false
	}
	p := g.playerByIDLocked(controller)
	// #9668: off its player's turn, a card that is cast at instant speed
	// only by paying more for it is priced with that cost announced.
	window := g.heldWindowCostsLocked(controller, c, zone)
	if len(g.nextSpellCostModifiersLocked(controller, *c)) == 0 {
		if price, err := g.priceCastLocked(controller, *c, CastSpellParams{FromZone: string(zone), OptionalCosts: window}); err == nil {
			return price.Total, true
		}
	}
	tax, _ := commanderTaxLocked(p, *c, string(zone))
	printed.Generic += tax
	if window != nil {
		if withWindow, err := AdditionalCostMana(printed, nil, g.OptionalCostsForCastLocked(controller, *c), window, nil); err == nil {
			printed = withWindow
		}
	}
	return printed, true
}

// handNeedMemo keeps one player's handNeeds for the length of one payment,
// or of one read-only pass (ManaSourceMemo). The generic recruit asks for
// them on every solve, and pricing a card walks the battlefield.
type handNeedMemo struct {
	g          *Game
	controller uuid.UUID
	needs      []handNeed
}

// handNeeds is handNeedsFor for the payment this wish belongs to, priced
// once: per pass when the wish reads a pass's memo, per payment otherwise.
func (w *autoTapWish) handNeeds(g *Game, controller uuid.UUID) []handNeed {
	if w == nil {
		return withoutShutSignatures(g, controller, uuid.Nil, handNeedsFor(g, controller))
	}
	if w.needs == nil || w.needs.g != g || w.needs.controller != controller {
		if m := w.sources; m != nil && m.g == g {
			w.needs = m.handNeeds(controller)
		} else {
			w.needs = newHandNeedMemo(g, controller)
		}
	}
	return withoutShutSignatures(g, controller, w.paidCard(), w.withoutSpentNeeds(withoutPaid(w.needs.needs, w.paidCard())))
}

// withoutShutSignatures is `needs` less each signature spell `controller`
// can't cast now (tap72, #8677; tap67's heldSignatureShutLocked for the
// held judge, #8600): one with no Oathbreaker of theirs out to unlock
// it, unless `paid` is that Oathbreaker, which unlocks it once it
// resolves. The generic recruit held a colour back for it, so a shut
// signature spell changed which source paid.
//
// Caller must hold g.mu.
func withoutShutSignatures(g *Game, controller, paid uuid.UUID, needs []handNeed) []handNeed {
	var out []handNeed
	for i := range needs {
		n := &needs[i]
		if !n.sigLocked || g.paysForOwnOathbreakerLocked(controller, paid, n.sigOathbreaker) {
			if out != nil {
				out = append(out, *n)
			}
			continue
		}
		if out == nil {
			out = make([]handNeed, 0, len(needs)-1)
			out = append(out, needs[:i]...)
		}
	}
	if out == nil {
		return needs
	}
	return out
}

// heldCardMemo is handNeedMemo for the held cards' judge, which a payment
// builds up to five times over.
type heldCardMemo struct {
	g          *Game
	controller uuid.UUID
	cards      []heldCard

	// looked, restricted and casts are restrictedWish's answers (#7676):
	// whether the payer controls a source of restricted mana, and each
	// held card's own cast.
	looked, restricted bool
	casts              map[uuid.UUID]*autoTapWish
	// abilities is the same for each held ability (tap50, #8226).
	abilities map[heldAbilityRow]*autoTapWish

	// after is heldResolvedCostsFor's answer, read once (tap41).
	after     map[uuid.UUID]ParsedCost
	afterRead bool
}

// heldAfter is heldResolvedCostsFor for the payment this wish belongs
// to, read once: nil for a payment whose spell would leave no held card's
// cost changed.
func (w *autoTapWish) heldAfter(g *Game, controller uuid.UUID) map[uuid.UUID]ParsedCost {
	if w == nil || w.held == nil || w.held.g != g || w.held.controller != controller {
		return nil
	}
	if !w.held.afterRead {
		w.held.afterRead = true
		w.held.after = heldResolvedCostsFor(g, controller, w.paidCard(), w.held.cards)
	}
	return w.held.after
}

// heldCards is heldCardsFor for the payment this wish belongs to, priced
// once.
func (w *autoTapWish) heldCards(g *Game, controller uuid.UUID) []heldCard {
	if w == nil {
		return heldCardsFor(g, controller, uuid.Nil)
	}
	if w.held == nil || w.held.g != g || w.held.controller != controller {
		w.held = &heldCardMemo{g: g, controller: controller, cards: heldCardsForWish(g, controller, w)}
	}
	return w.held.cards
}

func newHandNeedMemo(g *Game, controller uuid.UUID) *handNeedMemo {
	return &handNeedMemo{g: g, controller: controller, needs: handNeedsFor(g, controller)}
}

// handNeeds is the pass's one reading of `controller`'s hand, kept by the
// pass memo a cast memo hangs from.
func (m *ManaSourceMemo) handNeeds(controller uuid.UUID) *handNeedMemo {
	if m.parent != nil {
		return m.parent.handNeeds(controller)
	}
	if n, ok := m.needs[controller]; ok {
		return n
	}
	if m.needs == nil {
		m.needs = map[uuid.UUID]*handNeedMemo{}
	}
	n := newHandNeedMemo(m.g, controller)
	m.needs[controller] = n
	return n
}

// heldCardsRead is heldCards for a caller that must not leave them on the
// wish: the judge reads more of a wish that holds them (restrictedWish,
// heldAfter). It reads the ones already there, which it must not write to,
// and prices the hand afresh otherwise (#8623).
func (w *autoTapWish) heldCardsRead(g *Game, controller uuid.UUID) []heldCard {
	if w != nil && w.held != nil && w.held.g == g && w.held.controller == controller {
		return w.held.cards
	}
	return heldCardsForWish(g, controller, w)
}

// withoutPaid is `needs` less the card being paid for (#6704).
func withoutPaid(needs []handNeed, paid uuid.UUID) []handNeed {
	if paid == uuid.Nil {
		return needs
	}
	for i := range needs {
		if needs[i].card == paid {
			out := make([]handNeed, 0, len(needs)-1)
			return append(append(out, needs[:i]...), needs[i+1:]...)
		}
	}
	return needs
}

// heldPricer prices the held cards for one payment (tap41, #8091). A held
// card is cast after the spell being paid for, and by then that spell has
// become cast (CR 601.2i) and is counted in its caster's tally for the
// turn. So a reduction for "the first artifact spell you cast each turn"
// (Artificer Class) that the paid spell uses up is not the held card's
// any more: under Artificer Class, a held {1}{G} artifact costs {1}{G}
// after an artifact is cast, not {G}.
//
// The held card is priced as before (heldCostLocked). When that price
// differs from its printed cost and commander tax, so that some cost
// modifier is reading it, it is priced again on a trial copy of the game
// in which the paid spell is counted in the caster's tally. A held card
// no modifier touches, or a payment that is not for a spell, costs no
// copy.
type heldPricer struct {
	g          *Game
	controller uuid.UUID
	paid       *Card    // the spell being paid for; nil for none
	from       ZoneKind // the zone it is cast from
	after      *Game    // the trial copy, made on first need
	lent       bool
	tried      bool
	// touched is set once a held card's price differs from its printed
	// cost and tax: some cost modifier reads it.
	touched bool
}

// newHeldPricerLocked is the pricer for a payment by `controller` for
// `paid` (uuid.Nil for a payment that is not a cast). Release it with
// close.
//
// Caller must hold g.mu.
func (g *Game) newHeldPricerLocked(controller, paid uuid.UUID) *heldPricer {
	hp := &heldPricer{g: g, controller: controller}
	if paid == uuid.Nil {
		return hp
	}
	// The auto-tap runs before the card moves to the stack (CR 601.2a's
	// move is made once the cast is paid for), so the card is read where
	// it is now.
	if c, zone := g.findCardAndZoneLocked(paid); c != nil {
		cp := *c
		hp.paid, hp.from = &cp, zone
	}
	return hp
}

// cost is heldCostLocked for held card `c` in `zone`, read after the
// paid spell is cast.
func (hp *heldPricer) cost(c *Card, zone ZoneKind) (ParsedCost, bool) {
	parsed, ok := hp.g.heldCostLocked(hp.controller, c, zone)
	if !ok || hp.paid == nil {
		return parsed, ok
	}
	printed, err := ParseCost(c.ManaCost)
	if err != nil {
		return parsed, ok
	}
	if p := hp.g.playerByIDLocked(hp.controller); p != nil {
		tax, _ := commanderTaxLocked(p, *c, string(zone))
		printed.Generic += tax
	}
	if parsed.String() == printed.String() && parsed.XReduced == 0 {
		return parsed, ok
	}
	hp.touched = true
	after := hp.afterLocked()
	if after == nil {
		return parsed, ok
	}
	if again, ok := after.heldCostLocked(hp.controller, c, zone); ok {
		return again, true
	}
	return parsed, ok
}

// afterLocked is the trial copy with the paid spell counted in its
// caster's cast tally, as castSpellLocked counts it.
func (hp *heldPricer) afterLocked() *Game {
	if hp.tried {
		return hp.after
	}
	hp.tried = true
	trial, lent := hp.g.cloneForTrialLocked()
	hp.after, hp.lent = trial, lent
	if trial.SpellsCastThisTurn == nil {
		trial.SpellsCastThisTurn = make(map[uuid.UUID]CastTally)
	}
	tally := trial.SpellsCastThisTurn[hp.controller]
	tally.Total++
	if !hp.paid.IsCreature() {
		tally.Noncreature++
	}
	if hp.from != "" && !FromOwnHand(hp.controller, hp.paid.Owner, hp.from) {
		tally.NotFromHand++
	}
	if hp.from == ZoneExile {
		tally.FromExile++
	}
	tally, _, _ = trial.tallyCastSpellLocked(tally, hp.paid, hp.from)
	trial.SpellsCastThisTurn[hp.controller] = tally
	trial.layerVersion.Add(1)
	return trial
}

// close returns the trial copy's log, if one was made.
func (hp *heldPricer) close() {
	if hp.after != nil {
		hp.g.returnTrialLog(hp.lent)
		hp.after = nil
	}
}

// heldResolvedCostsFor is what held cards `held` would cost once `paid`,
// a permanent spell `controller` is paying for, has resolved: the cast
// counted in the caster's tally as heldPricer counts it, and the
// permanent on the battlefield. Only the cards whose cost that changes
// are in it, and it is nil when none is.
//
// It is read only for a permanent spell with a cost modifier of its own
// (Foundry Inspector, Goblin Electromancer's creature) or beside a held
// card some modifier already reads (affinity for artifacts, which an
// artifact being cast adds to). The held-card judge breaks a tie with it
// (heldScore.afterPayable): a payment that leaves a held card payable now
// is never traded for one the spell would bring into reach, since the
// spell may not resolve.
//
// Caller must hold g.mu.
func heldResolvedCostsFor(g *Game, controller, paid uuid.UUID, held []heldCard) map[uuid.UUID]ParsedCost {
	if paid == uuid.Nil || len(held) == 0 {
		return nil
	}
	c, _ := g.findCardAndZoneLocked(paid)
	if c == nil || c.IsLand() || c.IsInstant() || c.IsSorcery() {
		return nil
	}
	hp := g.newHeldPricerLocked(controller, paid)
	defer hp.close()
	if len(CostModifiersFor(c.OracleID)) == 0 {
		// Is any held card's price read by a modifier now?
		for _, h := range held {
			hc, hz := g.findCardAndZoneLocked(h.card)
			if hc == nil {
				continue
			}
			if _, ok := hp.cost(hc, hz); ok && hp.touched {
				break
			}
		}
		if !hp.touched {
			return nil
		}
	}
	after := hp.afterLocked()
	if after == nil {
		return nil
	}
	perm := *c
	// A stand-in id derived from the card's, so the copy draws nothing
	// from the game's id stream and stays apart from the card in hand.
	perm.InstanceID = uuid.NewSHA1(paid, []byte("tap41 resolved"))
	perm.Controller = controller
	perm.Tapped = true
	after.Battlefield.PushTop(perm)
	after.layerVersion.Add(1)
	var out map[uuid.UUID]ParsedCost
	for _, h := range held {
		hc, hz := g.findCardAndZoneLocked(h.card)
		if hc == nil {
			continue
		}
		cost, ok := after.heldCostLocked(controller, hc, hz)
		if !ok {
			continue
		}
		cost = cost.unfolded()
		cost.XSlots = 0
		if cost.String() == h.cost.String() {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]ParsedCost{}
		}
		out[h.card] = cost
	}
	return out
}
