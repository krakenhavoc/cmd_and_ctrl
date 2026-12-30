package heuristic

import (
	"math"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_bottom.go is Config.OpeningBottom: which cards a keep after a
// mulligan puts on the bottom of the library (CR 103.5, ADR 0168's
// London mulligan).
//
// The pick is a choose_cards over the bot's own hand, and before this it
// went through valueKeptInHand, the discard's per-card price. That price
// has no opening in it: with no mana source on the battlefield every land
// keeps DiscardLandFloor, and a mana rock keeps its board price,
// ManaSource (1.00), below every creature and every spell's price. So the
// bot put its ramp on the bottom: Thought Vessel under Myr Battlesphere
// (seed 123007), Talisman of Hierarchy under Spawning Pit (123071), Three
// Visits under Abrade (123173). And a hand with too many lands kept them
// all, since each land was worth the floor whatever the others were.
//
// With the switch on, the answer is priced by the hand it keeps as a
// whole:
//
//   - The kept lands that make mana by themselves (makesManaAlone) come
//     first. Up to openingLandsWanted of them keep DiscardLandFloor each,
//     the next one half of it, and any beyond that, or any land that
//     makes no mana alone past the wanted count, a surplus land's
//     landWantedValue. With OpeningBottomSpells a land past the wanted
//     count keeps nothing while the keep holds fewer than two spells,
//     and a keep that holds the wanted lands takes no discount below for
//     the lands it bottoms: five lands and one spell is not a six-card
//     opening (#3615 mull1, seeds 155006, 160005, 155019).
//   - Each colour the kept spells' pips need and the kept lands and
//     ramp make is worth openingColourCover: bottoming the only black
//     source of a black hand costs that. With OpeningBottomSpells it is
//     the other way round, each needed colour nothing kept makes costs
//     openingColourCover and a covered one is neutral: the bonus made
//     a spell worth keeping for the colour it added to the need, so
//     seed 160008 bottomed Talisman of Hierarchy and kept Benthic
//     Anomaly, a seven-drop, beside two lands.
//   - A mana rock, mana creature or land search the kept lands can cast
//     by the turn after the kept lands run out (openingRamp) keeps at
//     least DiscardLandFloor: in a Commander opening it is a land drop.
//     Only the cheapest one does; a second keeps at least half of it
//     (seed 123051 kept Cursed Mirror beside Arcane Signet and bottomed
//     Path to Exile at the full floor).
//   - Every other spell keeps its handKeepValue, discounted again for
//     each mana more it is short when only the kept lands count as
//     future land drops: the discard's price counts the land going to
//     the bottom.
//
// Off is valueKeptInHand's per-card price, as before; BaselineConfig and
// the arena's `heuristic-oldbottoms` turn it off.

// openingColourCover is what a kept hand's lands and ramp making a colour
// its spells need is worth, per colour.
const openingColourCover = 0.5

// openingLandsWanted is how many lands a kept hand of n cards keeps at
// full price: four in a six-card hand, three in a five, two in a
// smaller one. A Commander opening wants its fourth land for the
// commander; past these the next land keeps half and the rest are
// surplus.
func openingLandsWanted(n int) int {
	switch {
	case n >= 6:
		return 4
	case n == 5:
		return 3
	}
	return 2
}

// openingLandsNoCommander is the most lands a keep wants at full price
// when the seat has no commander (Config.OpeningLandsWithoutCommander,
// #3615 bot267): a 60-card deck's six-card keep wants three lands, as
// a five-card one does. openingLandsWanted's fourth is the commander's.
const openingLandsNoCommander = 3

// hasCommander reports whether the seat's command zone holds a
// commander. While the mulligans are open a Commander seat's commander
// is always there; a Standard or Limited seat has none.
func (st *state) hasCommander() bool {
	if st.seat == nil {
		return false
	}
	for i := range st.seat.Command.Cards {
		if st.seat.Command.Cards[i].IsCommander {
			return true
		}
	}
	return false
}

// openingRampCoverFrom is the smallest wanted land count kept ramp
// covers one of (Config.OpeningRampCoversLand): a six-card or larger
// keep. A smaller keep's lands are all it has.
const openingRampCoverFrom = 4

// Config.OpeningRampCoversLand (#6768) is the opening's side of
// surplus_land.go's RockCoversLand. A six-card keep wanted four lands at
// DiscardLandFloor and a fifth at half of it, whatever ramp it kept, so a
// mana rock it casts early (openingRamp) kept the floor of a land drop
// and every land kept its own as well. The opening audit's seed 123048
// (boros-voltron, one mulligan) kept four lands, Boros Garrison among
// them, Sol Ring and Sword of Vengeance, and put Swords to Plowshares,
// the hand's only answer, on the bottom: Swords keeps its mana value, 1,
// below a fourth land's 2.5. With the switch on, a keep of six or more
// that holds such ramp counts it as the wanted count's last land, so the
// fourth land is a surplus land (landWantedValue) and the land goes to
// the bottom. A five-card keep's three lands are untouched.

// isOpeningBottom reports whether ch is the London mulligan's bottom
// pick over the bot's own hand: a choose_cards to the bottom of the
// library while the mulligans are open.
func (st *state) isOpeningBottom(ch *protocol.PendingChoiceView) bool {
	return ch != nil && ch.ChooseDestination == chooseLibraryBottom && st.view != nil &&
		st.view.MulligansOpen && st.seat != nil && ch.FromPlayer == st.me
}

// chooseLibraryBottom is game.ChooseLibraryBottom on the wire: the named
// cards go to the bottom of their owner's library.
const chooseLibraryBottom = "library_bottom"

// openingBottomValue scores one answer to the London mulligan's bottom
// pick by the hand it keeps. The second return is false when the switch
// is off or the prompt is not that pick.
func (p *Policy) openingBottomValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.OpeningBottom || !st.isOpeningBottom(ch) {
		return 0, false
	}
	hand := st.seatHand()
	held := make(map[string]bool, len(hand))
	for i := range hand {
		held[hand[i].InstanceID] = true
	}
	for i := range ch.Options {
		if !held[ch.Options[i].InstanceID] {
			return 0, false
		}
	}
	var lands, spells []*protocol.CardView
	extra := 0.0
	for i := range hand {
		c := &hand[i]
		if slices.Contains(named, c.InstanceID) {
			if p.cfg.OpeningBottomKeepsDuals && isLand(c) {
				extra += openingExtraColours(c)
			}
			continue
		}
		if isLand(c) {
			lands = append(lands, c)
		} else {
			spells = append(spells, c)
		}
	}
	// bot312 (Config.OpeningBottomKeepsDuals): a tie between lands
	// bottoms the one that makes fewer colours.
	return p.openingKeepValue(st, lands, spells) - extra*openingDualTieBreak, true
}

// openingKeepValue is the worth of keeping lands and spells as an
// opening hand (openingBottomValue's price).
func (p *Policy) openingKeepValue(st *state, lands, spells []*protocol.CardView) float64 {
	cfg := p.cfg
	// The lands that make mana alone rank first.
	slices.SortStableFunc(lands, func(a, b *protocol.CardView) int {
		ma, mb := makesManaAlone(a), makesManaAlone(b)
		switch {
		case ma && !mb:
			return -1
		case mb && !ma:
			return 1
		}
		return 0
	})
	manaLands := 0
	for _, l := range lands {
		if makesManaAlone(l) {
			manaLands++
		}
	}
	want := openingLandsWanted(len(lands) + len(spells))
	// bot267 (Config.OpeningLandsWithoutCommander): with no commander
	// the keep wants three, and the land after them keeps its half
	// price only for a kept spell that costs more than three.
	halfSlot := true
	if cfg.OpeningLandsWithoutCommander && want > openingLandsNoCommander && !st.hasCommander() {
		want = openingLandsNoCommander
		halfSlot = slices.ContainsFunc(spells, func(c *protocol.CardView) bool {
			return manaValue(c.ManaCost, 0) > openingLandsNoCommander
		})
	}
	// A late land's price, whatever the library holds: what an opening
	// hand bottoms is read by openingLandsWanted, not by the top end the
	// library keeps (LandsWantedReadsLibrary, #8666).
	surplus := st.w.ManaSource * 0.3
	// #6768 (Config.OpeningRampCoversLand): kept ramp is the wanted
	// count's last land.
	covered := cfg.OpeningRampCoversLand && want >= openingRampCoverFrom && slices.ContainsFunc(spells, func(c *protocol.CardView) bool {
		return openingRamp(c, lands, manaLands)
	})
	var v float64
	for i, l := range lands {
		switch {
		case covered && i >= want-1:
			// The ramp makes this land's mana: it is a surplus land,
			// with no half-price slot after it.
			v += surplus
		case i >= want && cfg.OpeningBottomSpells && len(spells) < 2:
			// Past the wanted lands beside one spell or none: a
			// spell is worth more than another land here.
		case !makesManaAlone(l) && i >= want:
			v += surplus
		case i < want:
			v += cfg.DiscardLandFloor
		case i == want && halfSlot:
			v += cfg.DiscardLandFloor / 2
		default:
			v += surplus
		}
	}
	// What the kept mana makes: the lands, and the ramp they cast.
	makes := map[string]bool{}
	wild := false
	for _, l := range lands {
		if !makesManaAlone(l) {
			continue
		}
		colors, anyColour := handLandColours(l, cfg.KeepReadsFetchTypes)
		if anyColour {
			wild = true
		}
		for k := range colors {
			makes[k] = true
		}
	}
	need := map[string]bool{}
	sources := st.manaSources()
	// The cheapest ramp keeps a land drop's price; a second piece
	// keeps half of it, since the first already makes the mana.
	slices.SortStableFunc(spells, func(a, b *protocol.CardView) int {
		return manaValue(a.ManaCost, 0) - manaValue(b.ManaCost, 0)
	})
	if cfg.OpeningRampByMana {
		// The ramp that makes the most mana keeps the full price.
		slices.SortStableFunc(spells, func(a, b *protocol.CardView) int {
			return openingRampRank(b, lands, manaLands) - openingRampRank(a, lands, manaLands)
		})
	}
	ramps := 0
	// With OpeningBottomSpells a keep that already holds the lands it
	// wants takes no discount for the lands it bottoms: those were
	// surplus, and the library holds the rest of the deck's.
	enough := cfg.OpeningBottomSpells && manaLands >= want
	for _, c := range spells {
		kv := st.handKeepValue(cfg, c)
		// handKeepValue counts every land in hand as a future drop;
		// the bottomed ones are not.
		// #8822 (split_keep_price.go): both sides read the soonest half.
		pc := st.splitKeepCard(cfg, c, sources, "")
		if extra := keptShortHalves(cfg, st, c, lands, sources) - st.manaShort(cfg, pc, sources, ""); extra > 0 && cfg.DiscardByDistance && !enough {
			kv *= math.Pow(cfg.DistanceDiscount, float64(extra))
		} else if enough && cfg.DiscardByDistance && cfg.OpeningBottomKeepsColours {
			// #9506: the lands are enough, but not of every colour.
			if cs := keptColourShort(st, c, lands); cs > 0 {
				kv *= math.Pow(cfg.DistanceDiscount, float64(cs))
			}
		}
		if openingRamp(c, lands, manaLands) {
			floor := openingRampFloor(cfg, c)
			if ramps > 0 {
				floor /= 2
			}
			ramps++
			kv = max(kv, floor)
			for k := range producedColors(c) {
				makes[k] = true
			}
		}
		v += kv
		for k := range colorPips(c.ManaCost) {
			need[k] = true
		}
	}
	// #8590 (opening_bottom_plays.go): a keep its own lands cast nothing in.
	v -= p.openingNoPlay(lands, spells)
	for k := range need {
		covered := wild || makes[k]
		switch {
		case cfg.OpeningBottomSpells && !covered:
			// A colour the kept spells need and nothing kept makes
			// costs the cover; a covered one is neutral, so a spell
			// is not kept for the colour it adds to the need.
			v -= openingColourCover
		case !cfg.OpeningBottomSpells && covered:
			v += openingColourCover
		}
	}
	return v
}

// openingDualTieBreak is what each colour past its first that a
// bottomed land makes costs the answer (Config.OpeningBottomKeepsDuals):
// small enough that it only decides between answers whose prices tie.
const openingDualTieBreak = 0.001

// openingExtraColours is how many colours past the first land c makes
// by itself: one for a dual, none for a basic or a colourless land, and
// four for a land whose mana names no colour and is not colourless
// only (Command Tower's "any colour"). A basic, the land a keep has the
// most of, costs nothing to bottom, so a tie between it and a spell
// goes as before.
func openingExtraColours(c *protocol.CardView) float64 {
	if !makesManaAlone(c) || len(c.ManaAbilities) == 0 {
		return 0
	}
	k := len(producedColors(c))
	if k == 0 && !colorlessOnly(c) {
		k = 5
	}
	return float64(max(k-1, 0))
}

// openingRamp reports whether c is ramp the kept lands cast early: a
// nonland card that nets mana every turn (repeatableMana: a rock, a
// Signet or a dork), a spell that puts lands onto the battlefield, or a
// permanent with an ability row that does (Sakura-Tribe Elder), whose
// mana value is at most the kept lands that make mana plus one and
// whose coloured pips those lands cover.
func openingRamp(c *protocol.CardView, lands []*protocol.CardView, manaLands int) bool {
	if c == nil || isLand(c) || c.ManaCost == "" || manaValue(c.ManaCost, 0) > manaLands+1 {
		return false
	}
	if repeatableMana(c) <= 0 && (c.Purpose == nil || c.Purpose.Lands <= 0) && !landSearchRow(c) {
		return false
	}
	pay := make([]protocol.CardView, 0, len(lands)+1)
	for _, l := range lands {
		pay = append(pay, *l)
	}
	pay = append(pay, *c)
	return castableBy(pay, -1, true)
}

// keptShort is manaShort with only the kept lands counted as future
// drops: how many mana c is short with the sources on the battlefield
// and the lands the keep holds.
func keptShort(st *state, c *protocol.CardView, lands []*protocol.CardView, sources int) int {
	colors := map[string]int{}
	for _, l := range lands {
		for k := range producedColors(l) {
			colors[k]++
		}
	}
	short := manaValue(c.ManaCost, 0) - sources - len(lands)
	have := st.colorSources()
	colorShort := 0
	for k, n := range colorPips(c.ManaCost) {
		if gap := n - have[k] - colors[k]; gap > 0 {
			colorShort += gap
		}
	}
	return max(short, colorShort, 0)
}

// keptColourShort is the coloured half of keptShort: how many of c's
// coloured pips the battlefield's sources and the kept lands leave
// unmade (Config.OpeningBottomKeepsColours, #9506). A dual counts for
// each colour it makes.
func keptColourShort(st *state, c *protocol.CardView, lands []*protocol.CardView) int {
	colors := map[string]int{}
	for _, l := range lands {
		for k := range producedColors(l) {
			colors[k]++
		}
	}
	have := st.colorSources()
	short := 0
	for k, n := range colorPips(c.ManaCost) {
		if gap := n - have[k] - colors[k]; gap > 0 {
			short += gap
		}
	}
	return short
}

// landSearchRow reports whether one of c's ability rows declares that it
// puts lands onto the battlefield: Sakura-Tribe Elder's sacrifice.
func landSearchRow(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if pr := c.AbilityRows[i].Purpose; pr != nil && pr.Lands > 0 {
			return true
		}
	}
	return false
}
