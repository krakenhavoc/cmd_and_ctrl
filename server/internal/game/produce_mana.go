package game

import (
	"errors"

	"github.com/google/uuid"
)

// produce_mana.go is the CR 614 window on the MANA PRODUCED (#1222).
//
// # What was missing, precisely
//
// Not the mana pipeline. Since #763 every mana in the game arrives
// through one of four sites and each of them already knows the colour
// it is adding, the restrictions it rides with and the player it
// belongs to. What there was no event for is the AMOUNT — "if a
// permanent you control would produce one or more mana, it produces
// twice as much of that mana instead" (Mana Reflection) is not a fact
// about a token going into a pool, it is a replacement of the
// production, and CR 106.12b is its own clause for exactly that
// reason.
//
// So RepEventProduceMana is opened once per production, before any of
// it is in the pool, the way RepEventMill is opened once per mill
// instruction and RepEventCreateTokens once per creation
// (ADR 0061 decision 1, ADR 0013 §5u). It carries COLOURS rather than
// a bare count because the cards say "twice as much of THAT mana".
//
// # The four sites, and why the colour is always settled
//
//	ActivateManaAbility      a single-option slot ("{T}: Add {G}")
//	ResolveManaChoice        a pipe slot's answered pick (Birds of
//	                         Paradise, Gilded Lotus's three of one)
//	materializePlanLocked    the auto-tap executor's own taps
//	addManaSlotsLocked       a spell's "Add {B}{B}{B}" (Dark Ritual)
//	                         and #763's triggered mana abilities
//
// Since #3939 a mana ability's WHOLE output is one production (CR
// 106.12b: the event "while such an ability is resolving and producing
// mana"): ActivateManaAbility and the executor produce every slot of one
// activation in one call, and an activation with colours to pick asks
// them one at a time on one choice and produces the lot on the last
// answer (PendingChoice.ManaSettled / ManaPicksLeft). That is what lets
// Damping Sphere count "two or more mana".
//
// All four reach produceManaLocked, which is the only place in the
// engine that mints a ManaToken and emits EventManaAdded. A slot whose
// colour is NOT yet known — a pipe waiting on a pick — does not open a
// window at its activation; the pick does, when it is answered. That
// is the same reason ADR 0074 §3 fires the triggered mana abilities
// from ResolveManaChoice: it is the only moment a Birds-style source's
// colour exists.
//
// # It can never pause
//
// Every event of this kind sets mustSettleNow, and this is the one
// kind for which that is a rules fact rather than a cost argument.
// CR 605.3b makes activating a mana ability a single indivisible step
// with no stack and no priority window inside it, so there is no point
// between paying the cost and producing the mana at which a player
// could be asked anything; and the auto-tapper's contract is "no
// further player decisions required", so a prompt raised halfway
// through materializePlanLocked would strand a half-tapped board in
// the middle of a cast.
//
// What that costs is the CR 616.1 ordering choice when two production
// replacements share a window. The engine makes it for the player: the
// order that makes the most mana (produce_mana_order.go). Multipliers
// alone commute, so there the gathered order stands. See ADR 0013 §5ab
// and ADR 0040, amendment of 2026-12-28.
//
// # And what that buys
//
// No tail. A mill, a token creation and a keyword action all carry one
// because their window can pause and the resume has to finish what the
// caller asked for; a production that cannot pause owes nothing to
// anybody across a boundary that does not exist. The three switches
// that name what a kind owes on a pause, a cancellation or a dropped
// prompt therefore all say "nothing, and here is why".
//
// # The planner prices through the same predicate
//
// A Mana Reflection board pays more per land, so the auto-tapper has to
// PLAN with the replaced amount or it taps twice what it needs (and,
// worse, reads a payable cast as unpayable in strict mode). The
// planner cannot open a real window — it runs under a read lock and
// must not touch the once-per-event map — so it prices with
// producedManaPreviewLocked, which walks exactly the same gathered
// AppliesTo / Replace pairs against a scratch event and keeps its own
// applied set. One predicate, two readers, no second copy of the rule.

// produceManaLocked is the ONE body that puts mana in a pool. It opens
// the CR 614 window on the production, mints one ManaToken per mana the
// window settles on and emits one EventManaAdded per token, and
// returns the colours that actually arrived — which is what the four
// call sites feed to #763's triggered mana abilities.
//
// `colors` is the production as the ability or effect declared it, one
// entry per mana, every entry a settled colour. `restrictions` is the
// spend restriction each minted token carries; it is copied per token,
// because the catalog's slice is process-lifetime and a ManaToken is
// game state clone.go deep-copies for undo (#259). `riders` is the same
// argument for the ability's spend riders (#1547, mana_spend_rider.go).
//
// `kinds` is #1212's snapshot of WHAT the producing permanent was when
// it produced (`ManaToken.SourceKinds`), taken by the caller because
// only the caller knows which object to snapshot: the permanent as it
// was when it was tapped for the executor, the one the choice recorded
// for an answered pick, a live lookup for a spell. Collapsing the four
// mint sites into this body moved the STAMPING here and left the
// SNAPSHOTTING where #1212 put it, which is the half that has to stay
// per-site — and the replaced mana carries the same kinds as the
// printed mana, because CR 106.12b replaces how much mana is produced,
// not what produced it.
//
// `fromTap` says this production is part of tapping a permanent for
// mana (CR 106.12a) — the printed condition on Mana Reflection and
// Nyxbloom Ancient. See ReplacementEvent.ManaFromTap.
//
// `pending` is the auto-tapper's remaining colour requirements, or nil
// outside a cast. When it is set, this books one requirement for each
// mana the WINDOW ADDED beyond what the caller asked for: every one of
// those callers has already booked one requirement per mana the ability
// PRINTS (that is what pickColorForSlot and bookColorRequirement do at
// the call site), and the replaced surplus has to be booked too or the
// next slot re-pays a pip these tokens already cover (#273).
//
// Caller must hold g.mu in write mode.
func (g *Game) produceManaLocked(
	p *Player,
	source uuid.UUID,
	colors []string,
	restrictions []string,
	riders []ManaSpendRider,
	kinds ManaSourceKinds,
	fromTap bool,
	pending *[]ColorRequirement,
) []string {
	if p == nil {
		return nil
	}
	return g.produceManaTappedByLocked(p.ID, p, source, colors, restrictions, riders, kinds, fromTap, pending)
}

// produceManaTappedByLocked is produceManaLocked with the player who
// activated the ability (`tapper`, the "you" of a CR 106.12b
// replacement such as Mana Reflection's "If you tap a permanent for
// mana") apart from the player whose pool the mana enters (`p`). The
// two differ only for "Choose a player. That player adds …" (#6101,
// mana_chosen_player.go).
//
// Caller must hold g.mu in write mode.
func (g *Game) produceManaTappedByLocked(
	tapper uuid.UUID,
	p *Player,
	source uuid.UUID,
	colors []string,
	restrictions []string,
	riders []ManaSpendRider,
	kinds ManaSourceKinds,
	fromTap bool,
	pending *[]ColorRequirement,
) []string {
	if p == nil || len(colors) == 0 {
		return nil
	}
	produced := g.replaceProducedManaLocked(tapper, source, colors, fromTap)
	// #6210: "mana of a color of your choice instead" — the tap's colour.
	produced = resolveChosenManaColors(colors, produced, pending)
	// #1547: one production, one Production id on every rider it mints —
	// "when THAT mana is spent" is one activation's mana, however many
	// tokens a CR 106.12b doubler turned it into.
	riders = stampProduction(riders)
	lifeLoss := kinds.Has(ManaSourceLifeLoss)
	kinds, rainbow := splitRainbow(kinds)
	for _, color := range produced {
		if color == "" {
			continue
		}
		p.ManaPool.AddMana(ManaToken{
			Color:        color,
			Source:       source,
			Restrictions: copyRestrictions(restrictions),
			SourceKinds:  kinds,
			Rainbow:      rainbow,
			LifeLoss:     lifeLoss,
			Riders:       copyManaRiders(riders),
		})
		g.EmitEvent(Event{Kind: EventManaAdded, Actor: p.ID, Source: source, Colors: []string{color}})
	}
	if pending != nil {
		// Only the surplus: see the doc comment. Counted per colour,
		// not taken off the tail: a multiplication repeats each entry in
		// place, so a doubled {W}{U} is {W}{W}{U}{U}, whose tail is not
		// the surplus (#3939).
		bookProduced(colors, nil, produced, pending)
	}
	return produced
}

// bookProduced books against the auto-tapper's ledger what a production
// actually added (#3939). `asked` is the mana the caller asked the window
// for, `booked` the part of it the caller means to book (mana that funds
// a Costed entry's own cost books nothing, #2455), and `produced` what
// the window settled on.
//
// Each booked colour is booked if it arrived; a colour the window took
// away (Damping Sphere turning {W}{U} into {C}) is not. Then whatever
// arrived beyond what was asked — a doubler's surplus, the {C} a Sphere
// substituted — is booked too, colour by colour.
func bookProduced(asked, booked, produced []string, pending *[]ColorRequirement) {
	if pending == nil {
		return
	}
	arrived := make(map[string]int, len(produced))
	for _, c := range produced {
		arrived[c]++
	}
	for _, c := range booked {
		if arrived[c] > 0 {
			arrived[c]--
			bookColorRequirement(c, pending)
		}
	}
	unasked := make(map[string]int, len(asked))
	for _, c := range asked {
		unasked[c]++
	}
	for _, c := range produced {
		if unasked[c] > 0 {
			unasked[c]--
			continue
		}
		bookColorRequirement(c, pending)
	}
}

// replaceProducedManaLocked runs the CR 614 window on one production
// and returns the mana it settles on, or nil for a production replaced
// away entirely (CR 614.10).
//
// Caller must hold g.mu in write mode.
func (g *Game) replaceProducedManaLocked(playerID, source uuid.UUID, colors []string, fromTap bool) []string {
	ev := &ReplacementEvent{
		Kind:        RepEventProduceMana,
		Actor:       playerID,
		Source:      source,
		ManaPlayer:  playerID,
		ManaSource:  source,
		ManaFromTap: fromTap,
		// Its own backing array. The caller's slice is often the
		// catalog's or a loop variable's, and a doubler rewrites this
		// field in place.
		ManaColors: append([]string(nil), colors...),
		manaAsked:  colors,
		// CR 605.3b: no prompt can be raised inside a mana ability's
		// resolution, and the auto-tapper may not raise one at all.
		// See the file comment.
		mustSettleNow: true,
	}
	out, err := g.applyReplacementsLocked(ev)
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		// mustSettleNow forecloses errReplacementPending, so the only
		// way here is a genuinely broken pipeline. The production goes
		// through unreplaced — weaker than printed, never stronger, and
		// never a pool that silently lost its mana.
		g.clearReplacementEventLocked(ev.ID)
		return colors
	}
	defer g.clearReplacementEventLocked(ev.ID)
	if out == nil || out.Canceled {
		return nil
	}
	return out.ManaColors
}

// producedManaPreviewLocked is the READ-ONLY half of the same window:
// how much mana a production of `colors` by `source` would actually
// become, asked without touching the game.
//
// The auto-tap PLANNER is its only caller, and it needs exactly this:
// gatherTapSources runs inside ReadSnapshot under a read lock, so it
// may neither mint an event ID nor write the once-per-event map that
// applyReplacementsLocked keeps — and a planner that ignored the window
// would tap two lands for a cost one Mana-Reflected land pays.
//
// It walks the SAME gathered effects the real window walks
// (gatherActiveReplacementsLocked) and fires the SAME Replace
// functions, with its own applied set standing in for the map, so the
// planner and the executor cannot drift apart. That is sound only
// because a RepEventProduceMana replacement rewrites the event and
// nothing else — the contract written on ReplacementEvent.ManaColors,
// and the reason the preview skips any effect that would ask its
// controller a question (there is nobody to ask during planning, and
// the real window skips them too, under mustSettleNow).
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) producedManaPreviewLocked(playerID, source uuid.UUID, colors []string, fromTap bool) []string {
	if len(colors) == 0 {
		return nil
	}
	ev := &ReplacementEvent{
		Kind:       RepEventProduceMana,
		Actor:      playerID,
		Source:     source,
		ManaPlayer: playerID,
		ManaSource: source,
		// CR 106.12a: whether this production is a TAP for mana. True
		// for every battlefield source the planner gathers, and false
		// for the one kind that is not a permanent at all — a Spirit
		// Guide exiled out of a hand (#1228). It decides whether
		// "whenever you tap a permanent for mana" replacements see
		// the production at all, so passing the wrong one would price
		// a Mana-Reflected Spirit Guide at two {R}.
		ManaFromTap:   fromTap,
		ManaColors:    append([]string(nil), colors...),
		manaAsked:     colors,
		mustSettleNow: true,
	}
	// ev.ID stays zero, so gatherActiveReplacementsLocked reads a nil
	// applied map and re-offers everything each pass; this is the set
	// that stands in for it (CR 614.5).
	applied := make(map[ReplacementEffectID]bool, 2)
	for iter := 0; iter < maxReplacementIters; iter++ {
		if ev.Canceled {
			return nil
		}
		gathered := g.gatherActiveReplacementsReadOnlyLocked(ev)
		chosen := g.bestManaReplacementLocked(ev, gathered, func(a activeReplacement) bool {
			return applied[a.id] || asksItsOwnQuestion(a.effect)
		})
		if chosen < 0 {
			break
		}
		// CR 616.1f: one effect, then re-gather — the same loop shape
		// applyFirstGatheredLocked gives the un-prompted paths, and the
		// same order (bestManaReplacementLocked) mustSettleNow settles on.
		applied[gathered[chosen].id] = true
		if gathered[chosen].effect.Replace != nil {
			// The error is dropped rather than logged: emitting would
			// be a write, and this is the read-only path. A misbehaving
			// replacement is reported by the real window when the mana
			// is actually produced.
			_ = gathered[chosen].effect.Replace(ev, g, gathered[chosen].source)
		}
	}
	if ev.Canceled {
		return nil
	}
	return ev.ManaColors
}

// producesManaReplacementsExistLocked reports whether ANY replacement
// on the board watches a mana production. It is the planner's cheap
// gate: pricing every slot of every source costs a gather per colour
// per slot, and on the ~every board where no such card is out the
// answer is no and the planner skips the whole pass.
//
// Deliberately asks only the WATCH key and not AppliesTo, which is the
// same pre-filter gatherActiveReplacementsLocked applies first: a false
// here means no effect of the kind can possibly apply, and a true means
// the full pricing pass is worth running.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) producesManaReplacementsExistLocked() bool {
	return g.manaReplacementsExistLocked(manaReplacementAny)
}

// manaRaisingReplacementsExistLocked is producesManaReplacementsExistLocked
// asked about the AMOUNT alone (#7794): a replacement declared
// ManaNeverMore, which only recolours mana or makes less of it (Damping
// Sphere, Contamination, Hall of Gemstone's colour for the turn), is
// skipped, so a count of the most mana a player could make stays exact
// beside one. Mana Reflection and every undeclared replacement still
// count. The planners keep the wider question: they book colours too.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) manaRaisingReplacementsExistLocked() bool {
	return g.manaReplacementsExistLocked(manaReplacementRaising)
}

// manaLoweringReplacementsExistLocked asks for the others, the ones
// declared ManaNeverMore: beside none of them, the order production
// replacements apply in never matters (bestManaReplacementLocked).
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) manaLoweringReplacementsExistLocked() bool {
	return g.manaReplacementsExistLocked(manaReplacementLowering)
}

// manaReplacementClass narrows manaReplacementsExistLocked by
// ReplacementEffect.ManaNeverMore.
type manaReplacementClass uint8

const (
	manaReplacementAny manaReplacementClass = iota
	manaReplacementRaising
	manaReplacementLowering
)

func (c manaReplacementClass) admits(neverMore bool) bool {
	return c == manaReplacementAny || neverMore == (c == manaReplacementLowering)
}

// manaReplacementsExistLocked is the body of all three.
func (g *Game) manaReplacementsExistLocked(class manaReplacementClass) bool {
	counts := func(r *ReplacementEffect) bool {
		return eventKindMatches(r.Watches, RepEventProduceMana) && class.admits(r.ManaNeverMore)
	}
	for i := range g.BuiltinReplacements {
		if counts(&g.BuiltinReplacements[i]) {
			return true
		}
	}
	if g.scopedManaReplacementsLocked(class) {
		return true
	}
	for i := range g.testReplacements {
		if counts(&g.testReplacements[i]) {
			return true
		}
	}
	if CatalogReplacements == nil || g.Battlefield == nil {
		return false
	}
	// #7234: through pointers. This runs once per costed payment search,
	// and copying every permanent (a Card is over a kilobyte) into the
	// key read was most of its time on a big board. The designation gate
	// is read after the watch, so a replacement that watches something
	// else costs no copy either; both are plain reads.
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		reps := CatalogReplacements(catalogAbilityKeyOf(c))
		for j := range reps {
			if counts(&reps[j]) && reps[j].ActiveWhen.Active(*c) {
				return true
			}
		}
	}
	// A replacement of a card in a command zone works from there (a
	// vanguard's, CR 902.7, ADR 0232), and the window gathers it as it does a
	// permanent's, so the planner must price it too.
	found := false
	g.forEachEmblemLocked(func(src *Card) bool {
		reps := CatalogReplacements(catalogAbilityKeyOf(src))
		for j := range reps {
			if counts(&reps[j]) && reps[j].ActiveWhen.Active(*src) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// priceProducedSlotsLocked rewrites a source's produced-mana slots with
// the amounts the CR 614 window would settle on, so the auto-tap
// planner books what the source will REALLY make.
//
// The rewriting is expressed in the grammar the planner already
// understands (ProducedManaEntry), which is what keeps the change to
// one function:
//
//   - a single-option slot that doubles becomes TWO slots of that
//     colour, exactly as ParseProducedMana already expands "{G2}";
//   - a multi-option slot that doubles becomes ONE slot with per-option
//     Amounts — a "two mana of any one color" pick, which is #779's
//     shape and which appendTapSource already expands into one
//     candidate per colour. That is the honest model: a Mana-Reflected
//     Birds of Paradise is still ONE pick, so it cannot pay {W}{U}.
//   - a slot the window empties is dropped, and a source left with no
//     slots is not a mana source (gatherTapSources drops it before
//     tapping it, the CR 903.4f posture);
//   - an option the window turns into mana of ONE other colour is booked
//     as that colour (#1997, Hall of Gemstone's "lands tapped for mana
//     produce mana of the chosen color instead"): a Forest under red is
//     an {R} slot, and a {W}/{U} dual's two options both become {R}, one
//     option. The executor still produces from the printed slot and the
//     real window recolours it, so the pool holds what the plan booked.
//
// Slots are returned unchanged when nothing changes, which is every
// board with no production replacement on it.
//
// The EXECUTOR does not price. It produces from the printed slots and
// lets the real window apply the amount (produceManaLocked) — pricing
// there as well would multiply twice. What it takes from the plan
// instead is the booked COLOUR, which is the only thing a priced slot
// tells it that a printed one cannot; see materializePlanLocked.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) priceProducedSlotsLocked(
	playerID, cardID uuid.UUID,
	slots []ProducedManaEntry,
	fromTap bool,
) []ProducedManaEntry {
	if whole, ok := g.priceWholeOutputLocked(playerID, cardID, slots, fromTap); ok {
		return whole
	}
	out := make([]ProducedManaEntry, 0, len(slots))
	changed := false
	for _, slot := range slots {
		amounts := make(map[string]int, len(slot.Options))
		var recolor map[string]string
		differs := false
		// #6210: a land the window makes "mana of a color of your
		// choice" is a five-colour source, the colour picked at the tap.
		if len(slot.Options) > 0 {
			first := slot.Options[0]
			if n, ok := g.producesChosenColorLocked(playerID, cardID, repeatColor(first, slot.AmountFor(first)), fromTap); ok {
				changed = true
				entry := ProducedManaEntry{Options: append([]string(nil), AllColors...)}
				if n > 1 {
					entry.Amounts = make(map[string]int, len(AllColors))
					for _, c := range AllColors {
						entry.Amounts[c] = n
					}
				}
				out = append(out, entry)
				continue
			}
		}
		for _, color := range slot.Options {
			base := slot.AmountFor(color)
			made := g.producedManaPreviewLocked(playerID, cardID, repeatColor(color, base), fromTap)
			n := len(made)
			amounts[color] = n
			if n != base {
				differs = true
			}
			// #1997: the window changed the COLOUR, to one other colour.
			if to, ok := oneManaColor(made); ok && to != color {
				if recolor == nil {
					recolor = make(map[string]string, len(slot.Options))
				}
				recolor[color] = to
				differs = true
			}
		}
		as := func(color string) string {
			if to, ok := recolor[color]; ok {
				return to
			}
			return color
		}
		if !differs {
			out = append(out, slot)
			continue
		}
		if slot.DifferentColors() {
			// #2558: N different colours that a replacement multiplies
			// is a shape the planner's grammar cannot say (two of each
			// of two colours, still one pick). Decline the source, the
			// weaker direction: the player taps it by hand and the real
			// window applies.
			return nil
		}
		changed = true
		if len(slot.Options) == 1 {
			color := slot.Options[0]
			for k := 0; k < amounts[color]; k++ {
				out = append(out, ProducedManaEntry{Options: []string{as(color)}})
			}
			continue
		}
		live := ProducedManaEntry{Amounts: map[string]int{}}
		for _, color := range slot.Options {
			if amounts[color] <= 0 {
				// A colour the window produces none of is not on offer;
				// ParseProducedMana drops a zero-amount option for the
				// same reason.
				continue
			}
			to := as(color)
			if prev, seen := live.Amounts[to]; seen {
				// Two printed options that come out as one colour are
				// one option (#1997); the pick makes the larger amount.
				if amounts[color] > prev {
					live.Amounts[to] = amounts[color]
				}
				continue
			}
			live.Options = append(live.Options, to)
			live.Amounts[to] = amounts[color]
		}
		if len(live.Options) == 0 {
			continue
		}
		if len(live.Options) == 1 {
			// One option left: ordinary slots, the parser's own shape for
			// a single-option amount.
			to := live.Options[0]
			for k := 0; k < live.Amounts[to]; k++ {
				out = append(out, ProducedManaEntry{Options: []string{to}})
			}
			continue
		}
		out = append(out, live)
	}
	if !changed {
		return slots
	}
	return out
}

// priceWholeOutputLocked prices a source of two or more slots as the
// ONE production its activation is (#3939, CR 106.12b), for a
// replacement that reads the whole output rather than each mana:
// Damping Sphere's "if a land is tapped for two or more mana, it
// produces {C} instead". Pricing slot by slot, Ancient Tomb's two {C}
// slots are one mana each and the Sphere never applies, so the planner
// would count on two mana from a land that makes one.
//
// It previews the whole output, a representative colour standing in for
// each pick (its first option), against the same output previewed slot
// by slot. When the two agree, which is every board with no such
// replacement (a doubler is per mana, so it agrees), it reports false and
// the per-slot pricing below runs as it always has. When they disagree:
//
//   - a source whose every slot is a fixed colour becomes one fixed slot
//     per mana the whole preview settled on (Ancient Tomb under a Sphere
//     is one {C} slot);
//   - a source with a pick is declined (nil), the weaker direction and
//     #2558's posture: the planner's grammar cannot say "two picks that
//     become one {C}", so the player taps it by hand and the real window
//     applies.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) priceWholeOutputLocked(
	playerID, cardID uuid.UUID,
	slots []ProducedManaEntry,
	fromTap bool,
) ([]ProducedManaEntry, bool) {
	if len(slots) < 2 {
		return nil, false
	}
	var whole, perSlot []string
	fixed := true
	for _, slot := range slots {
		if len(slot.Options) == 0 {
			continue
		}
		var mana []string
		if slot.DifferentColors() {
			n := slot.DistinctCount(slot.Options)
			if n > len(slot.Options) {
				n = len(slot.Options)
			}
			mana = append(mana, slot.Options[:n]...)
			fixed = false
		} else {
			if len(slot.Options) != 1 {
				fixed = false
			}
			mana = repeatColor(slot.Options[0], slot.AmountFor(slot.Options[0]))
		}
		whole = append(whole, mana...)
		perSlot = append(perSlot, g.producedManaPreviewLocked(playerID, cardID, mana, fromTap)...)
	}
	settled := g.producedManaPreviewLocked(playerID, cardID, whole, fromTap)
	if sameManaMultiset(settled, perSlot) {
		return nil, false
	}
	if !fixed {
		return nil, true
	}
	out := make([]ProducedManaEntry, 0, len(settled))
	for _, c := range settled {
		out = append(out, ProducedManaEntry{Options: []string{c}})
	}
	return out, true
}

// sameManaMultiset reports whether a and b hold the same mana, in any
// order.
func sameManaMultiset(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	n := make(map[string]int, len(a))
	for _, c := range a {
		n[c]++
	}
	for _, c := range b {
		n[c]--
		if n[c] < 0 {
			return false
		}
	}
	return true
}

// firstSlotOffering is the index of the first MULTI-OPTION slot that
// offers `color`, or oneColorSlotNone.
//
// It is how the executor finds the slot a plan booked a colour for when
// the printed slots do not show it as a one-colour pick — a Birds of
// Paradise under Mana Reflection (#1222). Multi-option only, because a
// printed single-option slot is not a pick and nothing was booked for
// it; first, because the planner refuses a source with two pickable
// slots outright (oneColorSlotUnplannable), so a plan that names a
// colour at all names it for exactly one of them.
func firstSlotOffering(slots []ProducedManaEntry, color string) int {
	if color == "" {
		return oneColorSlotNone
	}
	for i, slot := range slots {
		if len(slot.Options) > 1 && colorOffered(slot.Options, color) {
			return i
		}
	}
	return oneColorSlotNone
}

// repeatColor is n copies of one colour — the produced-mana list a slot
// of amount n adds, and the shape every caller of produceManaLocked
// builds.
// oneManaColor reports the one colour every mana of `made` shares, or
// false for no mana or mana of two colours.
func oneManaColor(made []string) (string, bool) {
	if len(made) == 0 {
		return "", false
	}
	for _, c := range made[1:] {
		if c != made[0] {
			return "", false
		}
	}
	return made[0], true
}

// maxRepeatColor bounds one slot's mana. No real effect comes near it;
// it keeps a runaway amount from sizing an allocation (CodeQL
// go/uncontrolled-allocation-size).
const maxRepeatColor = 1 << 20

func repeatColor(color string, n int) []string {
	if color == "" || n <= 0 {
		return nil
	}
	if n > maxRepeatColor {
		n = maxRepeatColor
	}
	// No capacity hint: CodeQL does not see the clamp above as a bound,
	// and append grows the slice just as well.
	var out []string
	for i := 0; i < n; i++ {
		out = append(out, color)
	}
	return out
}
