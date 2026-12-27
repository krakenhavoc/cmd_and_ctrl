package game

import "slices"

// autotap_shape.go is what the auto-tapper refuses of a mana ability by
// its shape alone (#8121), in one place for the two that need it: the
// pickers in autotap.go, which call these functions, and the view, which
// sends the answer as ManaAbilityView.AutoTapSkips. A bot pays its casts
// only through the auto-tapper, so a row it never plans is no mana to the
// bot, and one list means a new exclusion reaches both.
//
// What depends on the board stays in autotap.go: the zone, a spent exhaust
// ability, life or energy the player is short of, an imposed sacrifice,
// counters the permanent no longer holds, and restricted mana the payment
// does not admit. The view has its own fields for most of those.

// AutoTapNeverPlans reports whether no board and no payment lets the
// auto-tapper plan this ability: Hourglass of the Lost's opaque rider,
// Spectral Searchlight's chosen player, Ashnod's Altar's sacrifice. The
// player may still activate it by hand.
//
// False does not promise a plan: see the list above, and the costed
// planner's own exclusions (autoTapCostedPrice), which a cost modifier can
// lift by pricing the mana away.
func (a ManaAbilityShape) AutoTapNeverPlans() bool {
	if !ManaAbilityFunctionsFromZone(a, ZoneBattlefield) {
		return a.exilePickerRefusesShape()
	}
	return a.tapperRefusesShape() ||
		(a.RemoveCounters != nil && !counterRemovalPrinted(a.RemoveCounters)) ||
		restrictionsNeverPlanned(a.Restrictions)
}

// AutoTapNeverPlansRow is AutoTapNeverPlans for a published row, which the
// tapper also passes over when it was lent for one use a turn.
func AutoTapNeverPlansRow(a ManaAbilityShape, o AbilityOrigin) bool {
	return o.lentOncePerTurn() || a.AutoTapNeverPlans()
}

// lentOncePerTurn reports a borrowed row that may be activated once each
// turn, which no plan books (ADR 0155 Decision 7).
func (o AbilityOrigin) lentOncePerTurn() bool {
	return o.Borrowed && o.Lent != nil && o.Lent.EachOncePerTurn
}

// tapperRefusesShape is autoTapAcceptsBesidesManaCost's half that reads
// the ability and nothing else.
func (a ManaAbilityShape) tapperRefusesShape() bool {
	// S82: a mana ability that waits on an "unless any player pays"
	// offer (Rhystic Cave) is never planned: it is activated only as an
	// instant, never mid-payment (rhystic_mana.go).
	if a.UnlessAnyPlayerPays != "" {
		return true
	}
	// #1242: a {T} OR the source itself. A sacrifice-ONLY ability
	// (a Gold token, an Eldrazi Spawn) is a plan entry like any
	// other now — the executor reads ab.TapCost to decide whether
	// to tap it. See the demand in the doc above.
	//
	// #1621: OR nothing at all, bounded by a declared "once each
	// turn" (Vivi Ornitier's {0}) — the last-resort tier.
	if !a.TapCost && !a.SacrificeCost && !autoTapFreeOncePerTurn(a) {
		return true
	}
	// #1215: the sacrifice-OTHER half only. Sacrificing the source
	// itself is plannable — see the bullet above.
	if a.SacrificeOther != nil {
		return true
	}
	// ADR 0130 §4 (owner decision 3): an exert is a cost the PLAYER
	// chooses, so the planner never pays one on its own — not as a last
	// resort, not at all. Arena of Glory's "{R}, {T}, Exert this land"
	// and Oasis Ritualist's "{T}, Exert this creature" are paid only
	// when the player activates the row; the same permanents' plain
	// "{T}: Add …" rows stay ordinary candidates. The cast gate, the
	// preview and the enumerator ask this same predicate, so none of
	// them counts an exert row's mana as mana the seat can auto-pay.
	if a.ExertCost {
		return true
	}
	// #2392: a life cost is plannable — the automatic payment pays it
	// (CR 119.4: only from a life total at least that large; CR 119.8:
	// not at all while the total can't change) — and so is a rider
	// that declares the damage it deals. #4185: and so is one that
	// declares the life it gains (The Great Henge), which spends
	// nothing. #4189: and one that declares what it does to each
	// opponent (Grove of the Burnwillows, Zhur-Taa Druid). An opaque
	// rider stays out: the planner cannot know what it does.
	if a.Rider != nil && !a.riderDeclared() {
		return true
	}
	// #789: a cost that PUTS a counter on the source spends a
	// resource the player never agreed to spend, exactly as a
	// life cost does — Devoted Druid's -1/-1 is permanent and
	// the planner must not decide to take it. A cost that
	// REMOVES counters may be plannable; whether this particular
	// one is depends on the permanent, so it is asked separately
	// by manaCounterCostPlannable.
	if a.AddCounter != nil {
		return true
	}
	// #758: a cost that taps OTHER permanents spends a resource
	// the player was never asked about — auto-tapping Springleaf
	// Drum would tap a creature that was being kept back to
	// block. The same bar the life cost fails, and the planner
	// has no way to weigh it.
	if !a.TapOthers.Empty() {
		return true
	}
	// #1213: a discard cost, on the same ground one zone over —
	// auto-tapping Skirge Familiar would pitch a card the player
	// never offered, and WHICH card is a decision the planner
	// makes none of. A hand-clicked Skirge Familiar is a mana
	// source; an auto-tapped one is not.
	//
	// #1600: "Discard your hand" asks no WHICH, and is refused all
	// the same — on two further grounds. Throwing away a hand to pay
	// for a spell is a resource the player never agreed to spend,
	// even when the hand is empty and the price is nothing. And both
	// printed cards (Lion's Eye Diamond, Diamond Lion) say "Activate
	// only as an instant": the planner runs in the middle of a cast,
	// which is exactly where they may not be activated, and it cannot
	// read that out of their Condition closure. This line is the
	// whole of what keeps them out of a plan.
	if a.DiscardCards != nil {
		return true
	}
	// #1283: the exile-a-card clause, on the discard's ground one
	// verb over — Cadaverous Bloom asks which card leaves the hand.
	if a.ExileCards != nil {
		return true
	}
	// #6125: an X to announce (Wizard's Rockets, Springjack Pasture) —
	// how much to pay is the player's decision.
	if a.DemandsX() {
		return true
	}
	// #6101: "Choose a player. That player adds …" (Spectral
	// Searchlight) — which player is the activator's decision, and the
	// colour is the chosen player's. Never planned, whoever it would
	// choose (owner decision on #6101).
	if a.ChosenPlayerAdds {
		return true
	}
	// #5458 (S82): {Q} (Pili-Pala) untaps its source, which would have to
	// be tapped first: never a source the planner pays with.
	if a.UntapCost {
		return true
	}
	// #6085: "Reveal any number of …" (Rosheen, Roaring Prophet) asks
	// which cards to show, and keeping them hidden is the player's call.
	if a.RevealCards != nil {
		return true
	}
	// #1600: and the exile-a-permanent clause one zone over — Food
	// Chain asks which creature leaves the battlefield, and exiling a
	// creature the player was keeping is a decision the planner makes
	// none of.
	if !a.ExilePermanents.Empty() {
		return true
	}
	// #5397: an either/or cost (forage, Thornvault Forager) asks which
	// way to pay — three cards from the graveyard or a Food — and
	// spending either is a decision the planner makes none of. A
	// hand-clicked forage row is a mana source; an auto-tapped one is
	// never.
	if a.Branched() {
		return true
	}
	return false
}

// exilePickerRefusesShape is autoManaExileAccepts' half that reads the
// ability and nothing else.
func (a ManaAbilityShape) exilePickerRefusesShape() bool {
	// The payment, and the whole of it. TapCost and
	// SacrificeCost are unpayable here (effects.Register refuses
	// them at boot) and a costless mana source would be an
	// infinite one, so the picker demands the exile rather than
	// merely tolerating it.
	if !a.ExileSelf || a.TapCost || a.SacrificeCost || a.SacrificeOther != nil {
		return true
	}
	if a.LifeCost > 0 || a.EnergyCost > 0 || a.ExertCost || a.Rider != nil {
		return true
	}
	if len(a.Restrictions) > 0 || a.RestrictionsFunc != nil {
		return true
	}
	if a.AddCounter != nil || a.RemoveCounters != nil {
		return true
	}
	if !a.TapOthers.Empty() || a.DiscardCards != nil || a.ExileCards != nil || a.RevealCards != nil || !a.ExilePermanents.Empty() || a.Branched() {
		return true
	}
	return false
}

// counterRemovalPrinted reports whether a RemoveCounters component leaves
// the planner nothing to choose: the counters come off the source, and
// their kind and number are printed (manaCounterCostPlannable's first two
// conditions).
func counterRemovalPrinted(rc *CounterRemovalCost) bool {
	return rc.From == nil && !rc.Among && !rc.Variable && rc.Counter != "" && rc.N >= 1
}

// restrictionsNeverPlanned reports whether spend restrictions carry the
// symbol-level tag no plan can book (autoTapAdmitsRestricted): Jegantha's
// "can't be spent to pay generic mana costs".
func restrictionsNeverPlanned(rs []string) bool {
	return slices.Contains(rs, ManaRestrictNoGeneric)
}
