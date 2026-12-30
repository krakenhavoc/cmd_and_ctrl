package game

import (
	"strings"

	"github.com/google/uuid"
)

// put_land_footprint.go — "you may put a land card from your hand onto
// the battlefield", read for the trigger-order check (#8572,
// FootprintPutLandFromHand).
//
// The check can't see which land the player will pick: it may be one the
// item itself draws first. And it must not tell the table what a hand
// holds. So, as discardPoolInertLocked does, it reads the player's hand
// and library as one pool, and describes the step only while every land
// in the pool is one it can describe. Whether a prompt appears then says
// something about the player's deck, never about their hand.
//
// A land can bring more than itself. Its own "When this enters" trigger
// goes on the stack above the items still waiting, so it resolves
// straight after the land's item in every order: the check reads it as
// part of that item, folding the row's steps in. What the land reads as
// it enters (a checkland's Forest) is a read of the item's too. A land
// that could do anything else keeps the prompt: Mortuary Mire's target
// can be a creature another item just sacrificed, Rivendell enters
// untapped only beside a legendary creature, Bojuka Bog takes a target.

// addPutLandFromHandLocked reads a FootprintPutLandFromHand step into a,
// or reports that some land in the controller's hand or library is one it
// can't describe.
//
// Caller must hold g.mu.
func (g *Game) addPutLandFromHandLocked(a *triggerAccess, t *StackItem) bool {
	you := t.Controller
	p := g.playerByIDLocked(you)
	// A static that adds a card type (Life and Limb's Saprolings, a
	// "lands are creatures") could make the land more than its card says.
	if p == nil || p.Eliminated || g.boardTypeChangesLocked().cardTypes {
		return false
	}
	a.cards[you] = true
	a.handMoves[you] |= lifeDown
	a.handPick = true
	types := map[string]bool{}
	any := false
	for _, z := range []*Zone{p.Hand, p.Library} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if !c.IsLand() {
				continue
			}
			any = true
			if !g.addPoolLandLocked(a, t, c) {
				return false
			}
			for _, w := range strings.Fields(c.TypeLine) {
				types[w] = true
			}
		}
	}
	if !any {
		// No land to put, now or after a draw: nothing enters.
		return true
	}
	// One land enters, so at most one payment is made.
	a.lifeLoss[you] += a.entryLife
	// One entry whose type line is every type any land of the pool has,
	// so an entry filter that would see one of them sees it.
	line := make([]string, 0, len(types))
	for w := range types {
		if w != "—" {
			line = append(line, w)
		}
	}
	a.entries = append(a.entries, footprintEntry{controller: you, typeLine: poolTypeLine(line)})
	a.emit(EventETB, EventZoneMove)
	return true
}

// poolTypeLine is a type line holding every word of words: the card types
// and supertypes before the dash, the rest after it.
func poolTypeLine(words []string) string {
	var front, back []string
	for _, w := range words {
		probe := Card{TypeLine: w}
		if probe.IsLand() || probe.IsCreature() || probe.IsArtifact() || probe.IsEnchantment() || strings.EqualFold(w, "Basic") || strings.EqualFold(w, "Legendary") || strings.EqualFold(w, "Snow") {
			front = append(front, w)
		} else {
			back = append(back, w)
		}
	}
	return strings.Join(front, " ") + " — " + strings.Join(back, " ")
}

// addPoolLandLocked reads what the land card c could do as an item of t's
// controller puts it onto the battlefield: its entry replacements, and
// the rows that trigger on its own entry. False for a land that could do
// anything the check does not read.
//
// Caller must hold g.mu.
func (g *Game) addPoolLandLocked(a *triggerAccess, t *StackItem, c *Card) bool {
	if UnimplementedOf(c) || len(c.GrantedAbilities) > 0 {
		return false
	}
	// The legend rule (CR 704.5j) would take one of two of a name.
	if c.IsLegendary() && g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			if o := &g.Battlefield.Cards[i]; o.Controller == t.Controller && o.Name == c.Name {
				return false
			}
		}
	}
	key := catalogAbilityKeyOf(c)
	for _, k := range tokenKeywordWatches(key, c.Keywords) {
		a.landWatches[k] = true
	}
	d := catalogDef(key)
	if d == nil {
		return true
	}
	// An "as this enters" clause is a choice the check does not read.
	if d.AsEnters != nil || d.AsEntersOthers != nil {
		return false
	}
	if landEatsPermanents(d) {
		return false
	}
	rest := *d
	rest.Triggered, rest.Replacements = nil, nil
	if global, own := defBearsRules(&rest); global || own {
		return false
	}
	for i := range d.Replacements {
		if !addPoolLandEntryLocked(a, t.Controller, &d.Replacements[i]) {
			return false
		}
	}
	watches := map[EventKind]bool{}
	emitted := map[EventKind]bool{}
	for i := range d.Triggered {
		r := &d.Triggered[i]
		if r.State != "" || len(r.Watches) == 0 || !battlefieldRow(r) {
			return false
		}
		if !triggerWatches(r.Watches, EventETB) {
			for _, k := range r.Watches {
				a.landWatches[k] = true
				watches[k] = true
			}
			continue
		}
		// A row that can trigger on the land's own entry. Its item
		// resolves above the rest of the batch.
		if r.Build != nil || r.Targets != nil || r.TargetsFrom != nil || r.TargetsFromReadsBoard || r.Modes != nil || r.OptionalPrompt != nil || len(r.Footprint) == 0 {
			return false
		}
		sub := newTriggerAccess(t.Controller)
		sub.landWatches = a.landWatches
		nonlandTokens := true
		for _, s := range r.Footprint {
			if !foldableLandEntryStep(s) || !g.addFootprintStepLocked(&sub, t, s, nil) || !g.addFootprintStepLocked(a, t, s, nil) {
				return false
			}
			nonlandTokens = nonlandTokens && (s.Kind != FootprintCreateToken || s.TokenNonland)
		}
		for k := range sub.emits {
			emitted[k] = true
		}
		if r.Enters {
			continue
		}
		// "Whenever this land or another land you control enters" (Field
		// of the Dead) goes on to see the entries of the items after it.
		for _, k := range r.Watches {
			a.landWatches[k] = true
			// Its own nonland tokens are not lands entering.
			if k == EventETB && r.EntryWatch.Land && nonlandTokens {
				continue
			}
			watches[k] = true
		}
	}
	// A row of the land's that sees what the land's own trigger did would
	// make a further item, which nothing here reads.
	for k := range emitted {
		if watches[k] {
			return false
		}
	}
	return true
}

// addPoolLandEntryLocked reads one replacement of a land in the pool: a
// plain "enters tapped", a shockland's payment, or an "enters tapped
// unless" that counts or names lands you control, or opponents. False for
// any other: Rivendell's reads a creature another item could sacrifice.
func addPoolLandEntryLocked(a *triggerAccess, you uuid.UUID, r *ReplacementEffect) bool {
	if !r.EntryOnly {
		return false
	}
	switch {
	case r.SelfEntersTapped:
	case r.EntryLifeCost > 0:
		a.life[you] |= lifeDown
		a.entryLife = max(a.entryLife, r.EntryLifeCost)
		a.emit(EventChangeLife)
	case r.SelfUntappedWithOtherLandsAtMost > 0, r.SelfUntappedWithOtherLandsAtLeast > 0,
		r.SelfUntappedWithBasicsAtLeast > 0, r.SelfUntappedWithLandTypes != "", r.SelfUntappedWithOpponentsAtLeast > 0:
		// Opponents only leave by elimination, which asks for a land read.
		a.landReads = true
	default:
		return false
	}
	return true
}

// landEatsPermanents reports a land with an ability that costs a
// sacrificed permanent other than itself (High Market, Phyrexian Tower).
// Put onto the battlefield before another item sacrifices or destroys a
// creature, it lets its controller use the creature first. The check sets
// aside what players do between two resolutions, but this is the known
// play the order is for, so such a deck keeps the prompt.
func landEatsPermanents(d *CardDef) bool {
	for i := range d.ManaAbilities {
		if d.ManaAbilities[i].SacrificeOther != nil {
			return true
		}
	}
	for i := range d.Activated {
		if c := &d.Activated[i].Cost; c.SacrificeOther != nil || c.SacrificeAll {
			return true
		}
	}
	return false
}

// foldableLandEntryStep reports a step of a land's own entry row that
// means the same thing resolved against the item that put the land there:
// one about its controller alone, or their lands.
func foldableLandEntryStep(s FootprintStep) bool {
	if s.AmountFromItem || s.AmountFromEvent || s.AmountFromSubject || s.AmountFromTarget || s.AmountFromCastCount || s.AmountFromCast != "" || s.TokenSizeFromCast != "" || s.AmountFromNontokenDeaths || s.AmountFromDefendersYouControl || len(s.Options) > 0 || len(s.PlayerReads) > 0 {
		return false
	}
	switch s.Kind {
	case FootprintCreateToken, FootprintGainLife, FootprintScry, FootprintSurveil, FootprintReturnLandYouControl:
		return true
	case FootprintCondition:
		return s.Cond == FootprintCondLands
	}
	return false
}

// addReturnLandYouControlLocked reads a FootprintReturnLandYouControl
// step: its controller picks one of their lands as it resolves, so every
// one of them is read and may be written.
//
// Caller must hold g.mu.
func (g *Game) addReturnLandYouControlLocked(a *triggerAccess, you uuid.UUID) bool {
	a.landReads = true
	a.handPick = true
	a.cards[you] = true
	a.beyondDraw[you] = true
	// The land it returns is no creature when none of yours is one and no
	// static on the board could make one, for a row that sees only
	// creatures leave (TriggeredAbility.LeaveWatch, #10017).
	noCreature := !g.boardTypeChangesLocked().cardTypes
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != you || !c.IsLand() {
				continue
			}
			a.reads[c.InstanceID] = true
			a.writes[c.InstanceID] = true
			if c.IsCreature() {
				noCreature = false
			}
			if !c.IsToken() {
				a.cards[c.Owner] = true
				a.handMoves[c.Owner] |= lifeUp
				a.beyondDraw[c.Owner] = true
			}
		}
	}
	a.leaverNotCreature = noCreature
	a.emit(EventCardsChosen, EventZoneMove, EventLTB, EventUnattach)
	a.leaverNotCreature = false
	return true
}

// changesLandsOfLocked reports whether a writes a land player p controls,
// which an item that reads p's lands (landReads) could see. A land a puts
// onto the battlefield is entryJoinsReadSetLocked's.
//
// Caller must hold g.mu.
func (g *Game) changesLandsOfLocked(a *triggerAccess, p uuid.UUID) bool {
	if a.emits[EventControlChanged] {
		return true
	}
	for id := range a.writes {
		if c, ok := g.LookupCardForEffect(id); !ok || (c.Controller == p && c.IsLand()) {
			return true
		}
	}
	return false
}

// footprintSparesGraveyard reports a footprint that neither reads nor
// changes a graveyard, so a card another item puts into one is the same
// before it as after it. A kind it does not list counts as touching one.
// A surveil or a mill folded in from a land is graveyardFeed's.
func footprintSparesGraveyard(a *triggerAccess) bool {
	for _, s := range a.steps {
		switch s.Kind {
		case FootprintGainLife, FootprintLoseLife, FootprintDraw, FootprintDrawEachPlayer, FootprintScry, FootprintCreateToken,
			FootprintInvestigate, FootprintPutLandFromHand, FootprintReturnLandYouControl, FootprintUntapUpToLands,
			FootprintLeaverOpponentsDraw, FootprintLeaverOpponentsGainLife:
		default:
			return false
		}
	}
	return len(a.steps) > 0 && !a.graveyardFeed && !a.graveyardReads
}
