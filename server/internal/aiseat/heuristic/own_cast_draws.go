package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_cast_draws.go extends Config.PriceLibraryClock (#6790,
// library_clock.go) to the draws a cast sets off on the bot's own
// battlefield and the draws already waiting on its own stack items
// (#10226).
//
// libraryDraws refused a draw only when the move's own declared draw ran
// past the library. In #3615's round 11 izzet-spellslinger decked itself
// at 32 life (Star seed 17630402): Archmage Emeritus drew three for every
// instant and sorcery cast or copied (Veyran and Harmonic Prodigy each add
// a trigger), Thousand-Year Storm copied each one, and the seat cast
// Incinerate at a library of 14 with Lightning Bolt's copy triggers still
// waiting under it. otc-quick-draw decked at 34 life (Emperor seed
// 17620205) under its own Lock and Load, which draws one more card for
// each instant and sorcery cast above it.
//
// With the switch:
//
//   - the bot's own stack items' declared draws are taken off the library
//     before any draw is priced: a spell's Draws (its X, and Lock and
//     Load's count of the turn's instants and sorceries), a triggered
//     item's row Draws, and a copy-on-cast trigger's copies times the
//     draws each copy sets off;
//   - a cast is refused, as a draw past the library is, when its own
//     declared draws, the bot's you_cast draw rows it sets off (times
//     Veyran's extra triggers for an instant or sorcery, and times the
//     copies its copy engines and storm make of it), and one card for
//     each Lock and Load waiting under it would leave no card in the
//     library. Under Config.CastCopiesCountOwnDraws (#10256) each copy
//     draws the spell's own declared draw as well: data179's
//     izzet-spellslinger cast Treasure Cruise at a library of 40 under
//     Thousand-Year Storm and Veyran (seed 17910804, seq 2755), and
//     its fourteen resolutions drew 42.
//
// Veyran's extra trigger is counted on the copy engines' triggers too (a
// cast of an instant or sorcery sets them off), and Harmonic Prodigy's
// (WizardExtraTriggers) on the rows of a Wizard or Shaman. The turn's
// instants and sorceries are counted off the log's recent tail, with every
// spell the seat's tally holds beyond that tail taken as one: in seed
// 17630402 the tail had lost three of the five. A row that fires on a cast
// alone is counted on the copies too (only magecraft says "or copy"). Each
// count is a ceiling, the safe side of a lost game.
// The item whose "you may" is being asked (state.asked) is resolving, and
// its draw is the one being priced, so it is not counted as waiting.

// drawsOneAndOtherSpells is game.DrawCountOneAndOtherInstantsSorceries.
const drawsOneAndOtherSpells = "one_and_other_instants_sorceries"

// castTriggerDrawsEach is the cards the bot's own you_cast rows draw it
// for one cast, or one copy, of c.
func (st *state) castTriggerDrawsEach(c *protocol.CardView) int {
	if c == nil {
		return 0
	}
	spell := isType(c, "instant") || isType(c, "sorcery")
	n, extra := 0, -1
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if !castEngineRow(r) || r.Purpose.Draws <= 0 || !rowSpellMatches(c, r.Purpose) {
				continue
			}
			fires := 1 + st.wizardExtra(b)
			if spell && castRowDoubled(r.Purpose) {
				if extra < 0 {
					extra = st.instantSorceryExtra(st.me)
				}
				fires += extra
			}
			n += r.Purpose.Draws * fires
		}
	}
	return n
}

// wizardExtra is the extra times Harmonic Prodigy and its like on the
// bot's battlefield make a trigger of source b trigger: a Shaman's, or
// another Wizard's.
func (st *state) wizardExtra(b *protocol.CardView) int {
	shaman, wizard := isType(b, "shaman"), isType(b, "wizard")
	if !shaman && !wizard {
		return 0
	}
	n := 0
	for _, d := range st.bfCards() {
		if d.Controller == st.me && d.Purpose != nil && d.Purpose.WizardExtraTriggers > 0 && (shaman || d.InstanceID != b.InstanceID) {
			n += d.Purpose.WizardExtraTriggers
		}
	}
	return n
}

// ownInstantsSorceriesCast is how many instants and sorceries the bot has
// cast this turn, c aside: those the log's recent tail shows, and every
// spell of the seat's tally the tail no longer shows.
func (st *state) ownInstantsSorceriesCast(c *protocol.CardView) int {
	if st.view == nil || st.seat == nil {
		return 0
	}
	turn := st.view.Turn.Seq
	logged, spells := 0, 0
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn != turn || e.Seat != st.seat.Seat || e.Kind != protocol.LogCast {
			continue
		}
		logged++
		if c != nil && e.CardID == c.InstanceID {
			continue
		}
		if lc := st.loggedCard(e.CardID); lc != nil && castIsOfKind(lc, "instant_or_sorcery") {
			spells++
		}
	}
	return spells + max(st.seat.SpellsCastThisTurn-logged, 0)
}

// castCopiesOf is how many copies of c cast now the bot's copy-on-cast
// engines (each of their triggers times Veyran's extra ones) and c's own
// storm make.
func (st *state) castCopiesOf(cfg Config, c *protocol.CardView) int {
	n := 0
	if cfg.PriceCastCopyEngines && st.seat != nil {
		per, earlier := 0, -1
		for _, b := range st.bfCards() {
			if b.Controller != st.me || b.Unimplemented {
				continue
			}
			for i := range b.AbilityRows {
				r := &b.AbilityRows[i]
				if r.Kind != "triggered" || r.Purpose == nil {
					continue
				}
				pay := r.Purpose.CastPayoff
				if pay == nil || pay.Copies <= 0 && !pay.CopiesEarlierCasts || !castIsOfKind(c, pay.Spells) {
					continue
				}
				if pay.MinManaValue > 0 && manaValue(c.ManaCost, 0) < pay.MinManaValue {
					continue
				}
				if pay.FirstEachTurn && st.castPayoffSpentThisTurn(b, c) {
					continue
				}
				per += max(pay.Copies, 0)
				if pay.CopiesEarlierCasts {
					if earlier < 0 {
						earlier = st.ownInstantsSorceriesCast(c)
					}
					per += earlier
				}
			}
		}
		n += per * (1 + st.instantSorceryExtra(st.me))
	}
	if c.Purpose != nil && c.Purpose.Storm > 0 {
		n += st.spellsCastThisTurn() * c.Purpose.Storm
	}
	if cfg.PriceGraveyardCopyCasts && st.seat != nil && (isType(c, "instant") || isType(c, "sorcery")) {
		n += st.graveyardCopyCasts(c) * (1 + st.instantSorceryExtra(st.me))
	}
	return n
}

// graveyardCopyCasts is how many copies the bot's own GraveyardCopy cast
// payoffs (Arcane Bombardment) cast if c is cast now: one for each card
// already exiled with the source, and one for the card it exiles from the
// graveyard if the graveyard holds an instant or sorcery. Each copy is
// cast, so it sets off the bot's you_cast rows (#10339: Niv-Mizzet,
// Parun drew four from a library of one for Swan Song and Bombardment's
// three copies, seed 19301002). A ceiling: "any number of the copies".
func (st *state) graveyardCopyCasts(c *protocol.CardView) int {
	n, fresh := 0, -1
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			r := &b.AbilityRows[i]
			if r.Kind != "triggered" || r.Purpose == nil {
				continue
			}
			pay := r.Purpose.CastPayoff
			if pay == nil || !pay.GraveyardCopy || !castIsOfKind(c, pay.Spells) {
				continue
			}
			if pay.FirstEachTurn && st.castPayoffSpentThisTurn(b, c) {
				continue
			}
			if fresh < 0 {
				fresh = 0
				for j := range st.seat.Graveyard.Cards {
					if g := &st.seat.Graveyard.Cards[j]; g.InstanceID != c.InstanceID && (isType(g, "instant") || isType(g, "sorcery")) {
						fresh = 1
						break
					}
				}
			}
			n += fresh
			for j := range st.view.Exile.Cards {
				if st.view.Exile.Cards[j].ExiledWith == b.InstanceID {
					n++
				}
			}
		}
	}
	return n
}

// ownDeclaredDraws is what purpose pp draws its controller, the bot, with
// x announced and `earlier` instants and sorceries cast before it this
// turn.
func ownDeclaredDraws(pp *protocol.PurposeView, x, earlier int) int {
	if pp == nil {
		return 0
	}
	n := max(pp.Draws, 0)
	if pp.DrawsIsX {
		n += max(x, 0)
	}
	if pp.DrawsCounted == drawsOneAndOtherSpells {
		n += 1 + earlier
	}
	return n
}

// pendingOwnDraws is the cards the bot's own stack items still draw it,
// and how many of them draw one more for each instant or sorcery cast
// above them (Lock and Load).
func (st *state) pendingOwnDraws() (draws, growers int) {
	if st.view == nil || st.seat == nil {
		return 0, 0
	}
	earlier := -1
	casts := func() int {
		if earlier < 0 {
			earlier = st.ownInstantsSorceriesCast(nil)
		}
		return earlier
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.ID == st.asked {
			continue
		}
		switch it.Kind {
		case "spell":
			c := st.stackCard(it.SourceCardID)
			if c == nil || c.Purpose == nil {
				continue
			}
			if c.Purpose.DrawsCounted == drawsOneAndOtherSpells {
				growers++
				// The spell itself is in the turn's casts, unless it is a copy.
				draws += ownDeclaredDraws(c.Purpose, it.XValue, max(casts()-1, 0))
				continue
			}
			draws += ownDeclaredDraws(c.Purpose, it.XValue, 0)
		case "activated":
			// #10300: an activation's declared draws, and a
			// "sacrificed_power" row's (Greater Good) by the power of what
			// its cost sacrificed, which the item carries.
			_, row := st.stackItemRow(it)
			if row == nil || row.Purpose == nil {
				continue
			}
			draws += ownDeclaredDraws(row.Purpose, it.XValue, 0)
			if row.Purpose.DrawsCounted == "sacrificed_power" {
				draws += max(it.SacrificedPower, 0)
			}
		case "triggered":
			pp := st.stackAbilityPurpose(it)
			if pp == nil {
				continue
			}
			draws += ownDeclaredDraws(pp, it.XValue, 0)
			if pay := pp.CastPayoff; pay != nil && (pay.Copies > 0 || pay.CopiesEarlierCasts) {
				copies := max(pay.Copies, 0)
				if pay.CopiesEarlierCasts {
					copies += max(casts()-1, 0)
				}
				draws += copies * st.castTriggerDrawsEach(&protocol.CardView{TypeLine: "Instant"})
			}
		}
	}
	return draws, growers
}

// ownLibraryLeft is the bot's library less what its own stack items will
// still draw it, under Config.PriceLibraryClock.
func (st *state) ownLibraryLeft(cfg Config) float64 {
	lib := float64(st.seat.Library.Count)
	if !cfg.PriceLibraryClock {
		return lib
	}
	pending, _ := st.pendingOwnDraws()
	return max(lib-float64(pending), 0)
}

// castDecksOwnLibrary reports whether casting c now draws the bot, with
// what its own stack still draws it, past the last card of its library.
func (st *state) castDecksOwnLibrary(cfg Config, c *protocol.CardView) bool {
	if !cfg.PriceLibraryClock || c == nil || isLand(c) || st.seat == nil || st.seat.Library.Kind != "library" {
		return false
	}
	spell := isType(c, "instant") || isType(c, "sorcery")
	n, copies := 0, -1
	copiesOf := func() int {
		if copies < 0 {
			copies = st.castCopiesOf(cfg, c)
		}
		return copies
	}
	if each := st.castTriggerDrawsEach(c); each > 0 {
		n += each
		if spell {
			n += each * copiesOf()
		}
	}
	pending, growers := st.pendingOwnDraws()
	if spell {
		n += growers
	}
	own := ownDeclaredDraws(c.Purpose, 0, st.ownInstantsSorceriesCast(c))
	if cfg.CastCopiesCountOwnDraws && spell && own > 0 && copiesOf() > 0 {
		// #10256: each copy draws the spell's own draw too (Treasure
		// Cruise under Thousand-Year Storm and Veyran).
		n += own * copies
	}
	if n <= 0 {
		// Nothing the cast sets off draws: its own declared draw is
		// libraryDraws', priced with the stack's draws taken off.
		return false
	}
	n += own
	left := st.seat.Library.Count - pending - n
	if cfg.DrawsKeepNextTurn {
		// #7174: a library its next draw step empties is lost as well.
		return left < 1
	}
	return left < 0
}
