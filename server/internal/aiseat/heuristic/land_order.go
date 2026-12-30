package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func (p *Policy) landDropValue(st *state, m legal.Move) (float64, string) {
	// #6696 (landfall_library.go): a drop that empties the library.
	if p.landDropDecks(st) {
		return suicideValue, "land drop declined: its landfall draws and mills empty the library"
	}
	// #8237 (library_floor_lands.go): or take it under the clock's floor.
	if p.landDropUnderFloor(st) {
		return millCostDeclined, "land drop declined: its landfall takes the library under the clock's floor (#8237)"
	}
	v, why := p.landDropOrder(st, m)
	// #7124 (library_horizon.go): its landfall draws past the hand,
	// under the library horizon.
	if hv, ok := p.landDropHorizonValue(st, v, st.castSource(decode[castParams](m.Params).InstanceID)); ok {
		v = hv
		why += ": its landfall draws and mills dig under the library horizon"
	}
	// Only on the drop's ordinary price: a bounce land held back for the
	// turn's casts (PassThreshold + bounceAfterCasts) keeps its place.
	if p.cfg.OrderLandDrops && p.cfg.LandDropColours && v >= p.cfg.LandValue-1 {
		if c := st.castSource(decode[castParams](m.Params).InstanceID); c != nil {
			if b := p.landDropColourFit(st, c); b != 0 {
				v += b
			}
			// #6765 (cash_draw_land.go): a land the bot will cash in for a card.
			v += p.landDropDrawBonus(st, c)
			// #6900 (Config.LandDropReadsText): Bojuka Bog's exile.
			v += p.landDropExileValue(st, c)
			// #8031 (exile_land_hold.go): and kept while nothing is worth it.
			v -= p.exileLandHold(st, c)
			if p.fastlandWhileUntapped(st, c) {
				v += fastlandFirst
			}
			// #6765 (land_choice.go): a landfall subtype, a spare ability.
			v += p.landDropExtras(st, c)
			// #8436 (land_next_turn.go): the land next turn's casts need.
			v += p.landDropNextTurn(st, m, c)
		}
	}
	// #7989 (land_library_top.go): the free land on top of the library
	// before the one in hand.
	if lv := p.libraryTopLandValue(st, m, st.castSource(decode[castParams](m.Params).InstanceID), v); lv > 0 {
		v += lv
		why += ": the land on top of the library before the one in hand"
	}
	// land_lapsing.go: the land a lapsing grant offers before the one in hand.
	if lv := p.lapsingLandValue(st, m, st.castSource(decode[castParams](m.Params).InstanceID), v); lv > 0 {
		v += lv
		why += ": the land its grant lets lapse before the one in hand"
	}
	return v, why
}

func (p *Policy) landDropOrder(st *state, m legal.Move) (float64, string) {
	v := p.cfg.LandValue
	if !p.cfg.OrderLandDrops {
		return v, "land drop"
	}
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil {
		return v, "land drop"
	}
	if c.Purpose != nil && c.Purpose.ReturnsLandOnEntry {
		other := false
		for _, land := range st.bfCards() {
			if land.Controller == st.me && isLand(land) {
				other = true
				break
			}
		}
		if !other {
			// Still play it if it is the only land; this orders drops,
			// rather than changing the keep/mulligan or landfall policy.
			return v - 1, "land drop: bounce land has no other land to return"
		}
		if p.cfg.LandDropByTurnMana && bounceCostsACast(st) {
			return p.cfg.PassThreshold + bounceAfterCasts, "land drop: bounce land after the casts its returned land would pay for"
		}
	}
	if p.idleBounceLand(st, m, c) {
		return v + 0.25, "land drop: this turn's mana goes unused, the bounce land now"
	}
	if p.cfg.LandDropByTurnMana && p.idleTapland(st, m, c) {
		// #8492 (fetch_untap_later.go): Evolving Wilds before Fabled Passage.
		later := p.fetchUntapLaterCost(st, m, c)
		if p.cfg.IdleTaplandBeforeShock && p.landEntry(st, c) != "pay_life" {
			// Before an idle shockland too, whatever the colours.
			return v + 0.25 + taplandOverShock - later, "land drop: this turn's mana goes unused, the tapped land now"
		}
		return v + 0.25 - later, "land drop: this turn's mana goes unused, the tapped land now"
	}
	if p.cfg.LandDropByTurnMana && p.cfg.LandDropBySpend && p.landEntersUntapped(st, c) && p.landBuysPlay(st, c) {
		if (p.slowLandOnOffer(st, m) || p.lazyLandOnOffer(st, m)) && !p.taplandWaitsForThis(st, m, c) {
			return v + 0.25, "land drop: unlocks a spell's mana cost"
		}
		// #6765 (land_shock_life.go): the same play without the 2 life.
		if p.shockBuysNoMore(st, m, c) && !p.taplandWaitsForThis(st, m, c) {
			return v + 0.25, "land drop: the same mana as the shockland, no life paid"
		}
		return v, "land drop"
	}
	if p.landEntersUntapped(st, c) && (p.landUnlocksSpell(st, c) || p.cfg.LandDropByTurnMana && p.landUnlocksCommander(st, c)) {
		for _, other := range st.landChoices {
			if other.Kind != legal.KindLand || other.Source == m.Source {
				continue
			}
			alt := st.castSource(decode[castParams](other.Params).InstanceID)
			if alt != nil && p.landEntry(st, alt) == "tapped" {
				return v + 0.25, "land drop: unlocks a spell's mana cost"
			}
		}
	}
	return v, "land drop"
}

func (p *Policy) landEntersUntapped(st *state, c *protocol.CardView) bool {
	if e := p.landEntry(st, c); e != "" {
		return e == "untapped"
	}
	// Basic lands need no catalog registration. Other unknown and
	// conditional entries keep the old price; never parse oracle text.
	return typeLineWord(c.TypeLine, "basic") && isLand(c)
}

// landUnlocksSpell reuses the turn planner's coloured, restricted and
// filter mana model. It checks ordinary printed costs in our hand,
// excluding additional costs and X. This is a sequencing estimate,
// not a future legal-move enumeration: taxes, discounts, targeting and
// other entry replacements can still change what is offered afterwards.
func (p *Policy) landUnlocksSpell(st *state, land *protocol.CardView) (unlocks bool) {
	if v, ok := st.landUnlocks[land.InstanceID]; ok {
		return v
	}
	if st.landUnlocks == nil {
		st.landUnlocks = map[string]bool{}
	}
	defer func() { st.landUnlocks[land.InstanceID] = unlocks }()
	if st.seat == nil {
		return false
	}
	return len(p.landUnlockedCards(st, land, true)) > 0
}

// landUnlockedCards is the hand cards that land makes payable and that
// are not payable now, as landUnlocksSpell reads them; first stops at the
// first one.
func (p *Policy) landUnlockedCards(st *state, land *protocol.CardView, first bool) []*protocol.CardView {
	if st.seat == nil {
		return nil
	}
	mm := p.manaModel(st)
	before := st.manaAvailable(mm)
	after := st.withUntappedLand(land).manaAvailable(mm)
	var out []*protocol.CardView
	for i := range st.seat.Hand.Cards {
		card := &st.seat.Hand.Cards[i]
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil || strings.Contains(card.ManaCost, "{X}") {
			continue
		}
		if p.cfg.LandSpellNeedsTarget && handCardHasNoTarget(card) {
			continue
		}
		if p.cfg.PriceLandWorth && !st.myTurn && !castableOffTurn(card) {
			// #7612: a Path to Exile's basic casts no creature on the
			// opponent's turn.
			continue
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.admits = st.castAdmits(card, "hand", card.ActiveFace, 0)
		if _, ok := payMana(append([]manaUnit(nil), before...), cost, nil); ok {
			continue
		}
		if _, ok := payMana(append([]manaUnit(nil), after...), cost, nil); ok {
			out = append(out, card)
			if first {
				return out
			}
		}
	}
	return out
}

// handCardHasNoTarget reports that a hand card's spell needs a target
// it has none of now (#6625): a target clause of at least one target
// whose legal set, as the server stamped it for this seat, is empty
// (CR 601.2c: a spell with no legal target can't be cast). A clause
// counted by X, and a counterspell's (target_mode stack_spell, held up
// for a spell to come), are not read.
func handCardHasNoTarget(card *protocol.CardView) bool {
	if card.TargetMode == "stack_spell" {
		return false
	}
	empty := func(lt *protocol.LegalTargetsView) bool {
		return lt != nil && lt.Min >= 1 && !lt.CountFromX && lt.Relation == nil && len(lt.Cards) == 0 && len(lt.Players) == 0
	}
	if empty(card.LegalTargets) {
		return true
	}
	for i := range card.Clauses {
		if empty(&card.Clauses[i]) {
			return true
		}
	}
	return false
}

// withUntappedLand is st with land on the battlefield, the bot's and
// untapped: the mana it would have after the drop.
func (st *state) withUntappedLand(land *protocol.CardView) *state {
	view := *st.view
	view.Battlefield.Cards = append(append([]protocol.CardView(nil), st.view.Battlefield.Cards...), *land)
	added := &view.Battlefield.Cards[len(view.Battlefield.Cards)-1]
	added.Controller, added.Tapped = st.me, false
	added.SummoningSick = isCreature(added) && !hasKeyword(added, "haste")
	future := *st
	future.view = &view
	return &future
}

// #6654: between land drops the price was the same for every untapped
// land, so the move order chose: a Mountain over the Forest a green hand
// needed, Rogue's Passage over a Forest, Treasure Vault over an Island,
// Silent Clearing over Scrubland. landDropColourFit is a tie-break under
// the sequencing prices above (each +0.25), never above them.

// Scale and cap of the colour tie-break, and what a land whose every
// coloured mana costs life gives up (Silent Clearing, Mana Confluence).
const (
	landDropColourScale = 0.05
	landDropColourCap   = 0.20
	landDropLifeCost    = 0.03
	// landDropPipCap caps one colour's demand: past three pips the hand
	// needs that colour, and more pips say nothing more.
	landDropPipCap = 3
)

// landDropColourFit is landColorFit's reading for a land the bot would
// PLAY rather than search for: each colour the land makes is worth the
// pips the hand and commander ask for in it (at most landDropPipCap)
// over one plus the sources already making it, and an unasked colour
// landColorUnneeded. A land that makes no colour itself but fetches one
// (Evolving Wilds, Prismatic Vista: no mana row, a row declaring lands)
// is worth the best single colour. The sum is scaled and capped, less
// landDropLifeCost when each coloured mana row costs life.
//
// With Config.LandDropReadsText (#6900, land_text.go) an Exotic
// Orchard's colours are the opponents' lands', and a land whose
// coloured mana costs life or damage is worth only the colours the hand
// asks for that the bot makes no source of: for any other, a painless
// land gives the same.
func (p *Policy) landDropColourFit(st *state, c *protocol.CardView) float64 {
	if c == nil || !isLand(c) || st.seat == nil {
		return 0
	}
	need, have := st.handColorNeed(), st.colorSources()
	hurts := p.colouredManaHurts(c)
	painOnlyNew := hurts && p.cfg.LandDropReadsText
	worth := func(k string) float64 {
		if painOnlyNew && (need[k] == 0 || have[k] > 0) {
			return 0
		}
		if need[k] == 0 {
			return landColorUnneeded
		}
		return float64(min(need[k], landDropPipCap)) / float64(1+have[k])
	}
	var fit float64
	colours := p.landDropColours(st, c)
	for k := range colours {
		fit += worth(k)
	}
	if len(colours) == 0 && len(c.ManaAbilities) == 0 && fetchesLand(c) {
		for _, k := range []string{"W", "U", "B", "R", "G"} {
			fit = max(fit, worth(k))
		}
	}
	v := min(landDropColourScale*fit, landDropColourCap)
	if len(colours) > 0 && hurts {
		v -= landDropLifeCost
	}
	return v
}

// fetchesLand reports whether one of the land's ability rows declares
// lands it puts onto the battlefield (a fetch).
func fetchesLand(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if pu := c.AbilityRows[i].Purpose; pu != nil && pu.Lands > 0 {
			return true
		}
	}
	return false
}

// colouredManaCostsLife reports whether every tap mana row of the land
// that makes a colour also costs life.
func colouredManaCostsLife(c *protocol.CardView) bool {
	seen := false
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || !strings.ContainsAny(ab.Produced, "WUBRG") {
			continue
		}
		if ab.LifeCost == 0 {
			return false
		}
		seen = true
	}
	return seen
}

// landEntry is the land's own entry as the bot would play it now: its
// purpose's land_entry, or for a fastland (land_entry_other_lands_at_most
// N, #6654) "untapped" while the bot controls N or fewer lands and
// "tapped" after, with Config.LandDropColours on. Empty when unknown.
// "untapped" for a tapped one the bot's Amulet of Vigor untaps at once
// (tapped_entries.go, #7631).
func (p *Policy) landEntry(st *state, c *protocol.CardView) string {
	e := p.ownLandEntry(st, c)
	if e == "tapped" && p.untapsEnteringLands(st) {
		return "untapped"
	}
	return e
}

// ownLandEntry is landEntry on the land's own text alone.
func (p *Policy) ownLandEntry(st *state, c *protocol.CardView) string {
	if c == nil || c.Purpose == nil {
		return ""
	}
	if c.Purpose.LandEntry != "" || !p.cfg.LandDropColours {
		return c.Purpose.LandEntry
	}
	if e, ok := p.revealLandEntry(st, c); ok {
		return e
	}
	if types := c.Purpose.LandEntryUnlessLandTypes; types != "" && p.cfg.CheckLandEntry {
		// A checkland (#6775): untapped while the bot controls a land of
		// one of the types it names.
		if st.controlsLandTyped(c.InstanceID, strings.Fields(types)) {
			return "untapped"
		}
		return "tapped"
	}
	if n := c.Purpose.LandEntryOtherLandsAtLeast; n > 0 && p.cfg.CheckLandEntry {
		// A slowland (#6775): untapped once the bot controls n others.
		if st.myLands(c.InstanceID) >= n {
			return "untapped"
		}
		return "tapped"
	}
	if n := c.Purpose.LandEntryBasicsAtLeast; n > 0 && p.cfg.BattleLandEntry {
		// A battle land (#6765): untapped once the bot controls n basics.
		if st.myBasics(c.InstanceID) >= n {
			return "untapped"
		}
		return "tapped"
	}
	if n := c.Purpose.LandEntryOpponentsAtLeast; n > 0 && p.cfg.BondLandEntry {
		// A bond land (#8246): untapped while the bot has n opponents
		// still in the game (CR 800.4a).
		if st.liveOpponents() >= n {
			return "untapped"
		}
		return "tapped"
	}
	if c.Purpose.LandEntryOtherLandsAtMost <= 0 {
		return c.Purpose.LandEntry
	}
	if st.myLands(c.InstanceID) <= c.Purpose.LandEntryOtherLandsAtMost {
		return "untapped"
	}
	return "tapped"
}

// liveOpponents counts the bot's opponents still in the game.
func (st *state) liveOpponents() int {
	n := 0
	for _, o := range st.opps {
		if !o.Eliminated {
			n++
		}
	}
	return n
}

// controlsLandTyped reports whether the bot controls a land, other than
// the one with instance ID except, whose type line names one of types
// (a shockland or a Triome counts as its basic types).
func (st *state) controlsLandTyped(except string, types []string) bool {
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isLand(c) || c.InstanceID == except {
			continue
		}
		for _, t := range types {
			if typeLineWord(c.TypeLine, t) {
				return true
			}
		}
	}
	return false
}

// myLands counts the lands the bot controls, other than the one with
// instance ID except.
func (st *state) myLands(except string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isLand(c) && c.InstanceID != except {
			n++
		}
	}
	return n
}

// myBasics counts the basic lands the bot controls, other than the one
// with instance ID except.
func (st *state) myBasics(except string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isLand(c) && c.InstanceID != except && typeLineWord(c.TypeLine, "Basic") {
			n++
		}
	}
	return n
}

// fastlandWhileUntapped is the land-drop bonus for a fastland that
// enters untapped now (#6654): with N or fewer other lands it is as good
// as any untapped land this turn, and once the bot has more it is a
// tapland, so it goes before a land that enters untapped whenever it is
// played. Spirebluff Canal is played before Command Tower or a Snarl.
func (p *Policy) fastlandWhileUntapped(st *state, c *protocol.CardView) bool {
	if c == nil || c.Purpose == nil || c.Purpose.LandEntry != "" || !p.cfg.LandDropColours {
		return false
	}
	n := c.Purpose.LandEntryOtherLandsAtMost
	return n > 0 && st.myLands(c.InstanceID) <= n
}

// taplandOverShock is what a land that only ever enters tapped adds
// over an idle shockland on a turn whose mana buys nothing
// (Config.IdleTaplandBeforeShock): more than the colour tie-break's cap
// (landDropColourCap), so a shockland of the colour the hand wants
// still waits for the turn it can enter untapped.
const taplandOverShock = 0.25

// fastlandFirst is what fastlandWhileUntapped adds to a land drop: less
// than a colour the hand lacks (landDropColourFit), more than a tie.
const fastlandFirst = 0.05
