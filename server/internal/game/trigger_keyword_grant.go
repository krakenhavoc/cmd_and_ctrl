package game

import (
	"reflect"

	"github.com/google/uuid"
)

// trigger_keyword_grant.go is the trigger-order check's keyword write
// class (#8089, #8488, ADR 0018's ninety-ninth amendment): a batch item
// that gives creatures keywords and does nothing else to them.
//
// Two items do it. "Creatures you control gain flying until end of turn"
// locks in its set as it resolves (CR 611.2c): FootprintKeywordsOnYourCreatures.
// Offspring's token copy of a creature that prints "Golems you control
// have first strike" brings a static with it, which is never locked in
// (addTokenCopyOfSourceLocked).
//
// Such an item commutes with another only if the other neither reads a
// keyword nor changes who receives the grant. Both halves are allow-lists:
// the keywords nothing reads between two resolutions, the statics and
// records known to read none, and the steps known to read none and to
// change no set. Whatever is on none of them keeps the prompt.

// combatOnlyGrantKeywords are the keywords a grant may give and still be
// described. Every reader of them in this package is attacking, blocking,
// combat damage or the summoning-sickness rule, none of which happens
// while a batch of triggers resolves. The rest are left out for what reads
// them there: deathtouch, lifelink, infect, wither and toxic (damage a
// step deals), indestructible (destruction and state-based actions),
// hexproof, shroud, protection and ward (a target's legality, CR 608.2b),
// persist, undying and every keyword that is a triggered ability, and
// changeling and devoid, which are types and colours.
var combatOnlyGrantKeywords = map[string]bool{
	"flying": true, "reach": true, "menace": true, "vigilance": true,
	"trample": true, "first strike": true, "double strike": true, "haste": true,
}

// combatOnlyKeywords reports a non-empty list of combatOnlyGrantKeywords.
func combatOnlyKeywords(keywords []string) bool {
	for _, k := range keywords {
		if !combatOnlyGrantKeywords[k] {
			return false
		}
	}
	return len(keywords) > 0
}

// grantKeywordsDescribed reports a non-empty list of keywords a declared
// grant to a player's creatures may give and still be described: the
// combatOnlyGrantKeywords, plus indestructible (Salvation Colossus,
// #9903). Indestructible is read by destruction and by the state-based
// actions for lethal and deathtouch damage (CR 702.12b), so a grant of it
// is described only beside items whose steps destroy nothing, deal no
// damage and lower no toughness: keywordBlindSteps lists only such steps,
// and keywordGrantConflictLocked holds every other item to it. The
// creatures already on the battlefield were checked by the state-based
// actions before the batch was put on the stack (CR 117.5), so none has
// lethal damage marked as the first item resolves.
func grantKeywordsDescribed(keywords []string) (ok, indestructible bool) {
	for _, k := range keywords {
		switch {
		case combatOnlyGrantKeywords[k]:
		case k == "indestructible":
			indestructible = true
		default:
			return false, false
		}
	}
	return len(keywords) > 0, indestructible
}

// arrivingKeywordStatics reports statics a token copy may bring and still
// be described: each a layer-6 grant of combatOnlyGrantKeywords that
// declares it reads no keyword (StaticAbility.KeywordBlind) and nothing
// else. Flying is left out: a creature that has flying as it enters is
// tallied (TurnTally.EnteredFliers), so a token made before the static
// arrives and one made after differ.
func arrivingKeywordStatics(sts []StaticAbility) bool {
	for _, st := range sts {
		if st.Layer != Layer6Ability || !st.KeywordBlind || st.AppliesTo == nil || st.Apply == nil || !combatOnlyKeywords(st.GrantsKeywords) {
			return false
		}
		for _, k := range st.GrantsKeywords {
			if k == "flying" {
				return false
			}
		}
		st.Label, st.Layer, st.KeywordBlind, st.AppliesTo, st.Apply, st.GrantsKeywords = "", 0, false, nil, nil, nil
		if !reflect.ValueOf(st).IsZero() {
			return false
		}
	}
	return len(sts) > 0
}

// givesKeywords reports an item of the keyword write class.
func (a *triggerAccess) givesKeywords() bool { return a.keywordSet || a.keywordStatic || a.keywordOne }

// foldKeyworded counts the creatures a keyword grant writes as written. It
// runs after markRulesLocked on purpose: what a keyword changes about the
// rules the other items resolve under is a question for the whole board
// (keywordReaderLocked), not for the creature's own abilities.
func (a *triggerAccess) foldKeyworded() {
	for id := range a.keyworded {
		if a.writes[id] {
			// Written some other way too, so not by keywords alone.
			delete(a.keyworded, id)
			continue
		}
		a.writes[id] = true
	}
}

// keywordTieSteps reports steps that commute with a keyword grant on the
// very creature they change, and with each other: +1/+1 counters put,
// pumps that lower nothing (a team's too), and more keywords. None reads a keyword.
func keywordTieSteps(steps []FootprintStep) bool {
	for _, s := range steps {
		switch s.Kind {
		case FootprintCounterOnSource, FootprintCounterOnSubject, FootprintCounterOnTargets,
			FootprintCounterOnEachCreature, FootprintCounterOnEachSubtype:
			if s.Counter != CounterPlusOne {
				return false
			}
		case FootprintPumpSource, FootprintPumpObject:
			if s.N < 0 {
				return false
			}
		case FootprintPumpEachCreature:
			// A team pump declares a footprint only when it lowers
			// nothing (PumpEachCreatureYouControl, Salvation Colossus
			// beside Aetherstorm Roc's counter, #9903). One narrowed to
			// the attackers with a keyword reads that keyword (Kangee,
			// Sky Warden, #8852), so a grant changes what it pumps.
			if s.N < 0 || s.WithKeyword != "" {
				return false
			}
		case FootprintKeywordsOnYourCreatures:
		case FootprintKeywordOnSubject:
			// Only as a grant of combat-only keywords to one attacker
			// (keywordOne, #8693); keyworded says it was read that way.
			if !combatOnlyKeywords(s.Keywords) {
				return false
			}
		case FootprintTapTargets, FootprintTapSource, FootprintEnergy:
			// A tap reads no keyword, and vigilance is read only as
			// attackers are declared; energy touches no creature.
		case FootprintPayEnergy:
			// "You may pay {E}{E}. When you do, ..." (Aetherstorm Roc,
			// #9903): the payment touches no creature, so it ties as
			// what it pays for does.
			if len(s.Paid) == 0 || !keywordTieSteps(s.Paid) {
				return false
			}
		default:
			return false
		}
	}
	return len(steps) > 0
}

// keywordBlindSteps reports steps that read no keyword and can't change
// which creatures a player controls, beyond a token entering, which the
// entry rule reads. A kind this does not list counts as one that could.
// None it lists destroys a permanent, deals damage or lowers a toughness,
// which a grant of indestructible relies on (grantKeywordsDescribed): a
// kind that does must not be added here.
func keywordBlindSteps(steps []FootprintStep) bool {
	for i := range steps {
		s := steps[i]
		switch s.Kind {
		case FootprintAddMana:
			// Mana, whatever it is counted from (Tesak's attackers, #9903):
			// a keyword changes no count it reads.
		case FootprintTapTargets:
			// Tapping reads no keyword; its targets are held to
			// targetsKeywordBlind (Aetherstorm Roc, #9903).
		case FootprintPayEnergy:
			// What the payment buys must be listed too; a payment that
			// declares nothing bought is not described.
			if len(s.Paid) == 0 || !keywordBlindSteps(s.Paid) {
				return false
			}
		case FootprintGainLife:
			if s.AmountFromSubject || s.AmountFromTarget {
				return false
			}
		case FootprintLoseLife, FootprintLoseLifeEachOpponent, FootprintDraw, FootprintDrawEachPlayer, FootprintScry,
			FootprintLeaverOpponentsDraw, FootprintLeaverOpponentsGainLife,
			FootprintEnergy, FootprintCreateToken, FootprintInvestigate, FootprintMonarch:
		case FootprintCondition:
			// A name check reads no keyword (Guardian Project, #9901).
			if s.Cond != FootprintCondEnteredNameUnshared {
				return false
			}
		default:
			if !keywordTieSteps(steps[i : i+1]) {
				return false
			}
		}
	}
	return true
}

// touchesNothing reports an item described as doing nothing (a declined
// "you may", an expired goad), as against one whose steps are not listed.
func (a *triggerAccess) touchesNothing() bool {
	return !a.writesAnything() && len(a.emits) == 0 && len(a.manaOf) == 0 && len(a.reads) == 0
}

// keywordGrantConflictLocked is the pairwise rules' preface for a batch
// with an item of the keyword write class: the reason its order could
// show, or the zero value. printed is how many of the items are the
// batch's own; the rest are the ones the check added for a "whenever you
// draw" row and its kind, whose conditions it does not hold to reading no
// keyword.
//
// Caller must hold g.mu.
func (g *Game) keywordGrantConflictLocked(items []*StackItem, accs []triggerAccess, printed int, eliminable map[uuid.UUID]bool) triggerOrderWhy {
	any, set := false, false
	for i := range accs {
		any = any || accs[i].givesKeywords()
		set = set || accs[i].keywordSet
	}
	if !any {
		return triggerOrderWhy{}
	}
	if card, reads := g.keywordReaderLocked(set); reads {
		return triggerOrderWhy{reason: TriggerOrderReasonBoardOpaque, card: card}
	}
	// A player who leaves takes their permanents and their control effects
	// with them (CR 800.4a), so who controls what changes partway.
	for _, p := range sortedIDs(eliminable) {
		return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
	}
	for i := range accs {
		if !accs[i].givesKeywords() {
			continue
		}
		for j := range accs {
			if i == j {
				continue
			}
			b := &accs[j]
			known := j < printed && keywordBlindSteps(b.steps)
			if len(b.steps) == 0 {
				known = b.touchesNothing()
			}
			if !known || !(targetsKeywordBlind(items[j]) || targetsOutsideGrant(items[j], &accs[i])) {
				return triggerOrderWhy{reason: TriggerOrderReasonUndescribed, card: g.whyCardNameLocked(items[j].SourceCardID)}
			}
		}
	}
	return triggerOrderWhy{}
}

// targetsKeywordBlind reports an item whose card targets, if it has any,
// were chosen under one clause that declares it reads no keyword
// (TargetSpec.KeywordBlind). "Target creature without flying" is checked
// again as the item resolves (CR 608.2b), so a grant of flying before it
// makes it do nothing.
func targetsKeywordBlind(t *StackItem) bool {
	cards := false
	for _, ref := range t.Targets {
		cards = cards || ref.Kind == TargetCard
	}
	if !cards {
		return true
	}
	if t.Params.Ability == nil {
		return false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*t.Params.Ability)
	return outcome == abilityRefMatched && row.Modes == nil && keywordBlindClause(row.Targets)
}

// targetsOutsideGrant reports an item whose card targets are none of the
// creatures a locked-in grant (FootprintKeywordsOnYourCreatures) writes:
// "tap target creature defending player controls" beside "other creatures
// you control gain indestructible" (Aetherstorm Roc beside Salvation
// Colossus, #9903). The grant's set is fixed as it resolves (CR 611.2c),
// and the caller holds the other item to steps that change no control, so
// no keyword it gives can reach a target. A grant a token copy's static
// brings (keywordStatic) reaches creatures that come later, so it is left
// to targetsKeywordBlind.
func targetsOutsideGrant(t *StackItem, grant *triggerAccess) bool {
	if !grant.keywordSet || grant.keywordStatic {
		return false
	}
	for _, ref := range t.Targets {
		if ref.Kind == TargetCard && (grant.writes[ref.ID] || grant.keyworded[ref.ID] || grant.reads[ref.ID]) {
			return false
		}
	}
	return true
}

// keywordBlindClause reports a single target clause that declares
// KeywordBlind and narrows its candidates by nothing but its predicate:
// every other field that judges a candidate is zero.
func keywordBlindClause(s *TargetSpec) bool {
	if s == nil || !s.KeywordBlind || len(s.Rest) > 0 {
		return false
	}
	c := *s
	c.KeywordBlind, c.Mode, c.Label, c.Zones, c.CardOK, c.Rest = false, "", "", nil, nil, nil
	c.Min, c.Max, c.Harmful, c.Beneficial = 0, 0, false, false
	return reflect.ValueOf(c).IsZero()
}

// keywordBlindModKinds are the mods of a scoped record that read no
// keyword: they set, add or remove a fixed characteristic of the objects
// the record names.
var keywordBlindModKinds = map[ModKind]bool{
	ModAddKeywords: true, ModRemoveKeywords: true, ModCantHaveKeywords: true,
	ModSetColors: true, ModAddColors: true, ModSetBasePower: true, ModSetBaseToughness: true,
	ModModifyPT: true, ModSwitchPT: true, ModAddRestrictions: true, ModGoad: true,
}

// keywordReaderLocked reports the first thing in the game that could read
// a creature's keywords, or, when set is given, change which creatures a
// player controls, while a batch resolves: a static that does not declare
// KeywordBlind, a scoped record outside keywordBlindModKinds or with an
// end of its own, a replacement or another own-rules slot, a static one
// permanent gives another, an Aura on a creature (its "enchant creature
// without flying" is a state-based check, CR 704.5m), and with set any
// effect in layers 1 to 4 but one that only adds subtypes. The continuous
// effects are the layer pass's own gather, so a source it learns of later
// is read here too, and an effect of a type not listed counts.
//
// Caller must hold g.mu in write mode.
func (g *Game) keywordReaderLocked(set bool) (card string, reads bool) {
	for i := range g.ScopedEffects {
		se := &g.ScopedEffects[i]
		// The board check has read these: attack and block rules, damage
		// prevention and exile-instead records.
		if se.Scope != ScopeNone || plainPreventionRecord(se) || pinnedExileInsteadRecord(se) {
			continue
		}
		switch se.Duration.Kind {
		case UntilEndOfTurn, UntilYourNextTurn, UntilEndOfCombat, Indefinite:
		default:
			return se.SourceName, true
		}
		for _, m := range se.Mods {
			if !keywordBlindModKinds[m.Kind] {
				return se.SourceName, true
			}
		}
	}
	// The scoped effects lead the gather, and are read above.
	scoped := len(g.scopedContinuousEffectsLocked())
	for _, eff := range g.activeStaticAbilitiesLocked()[scoped:] {
		switch e := eff.(type) {
		case keywordCounterEffect, suspectedEffect, honeCounterEffect, basePTCounterEffect:
			// Each a fixed change to the one permanent it names.
		case staticContinuousEffect:
			st := &e.ability
			blind := (st.KeywordBlind || st.OwnAttackPermission) && !st.RemovesAbilities && !st.CantGainAbilities &&
				len(st.GrantAbilities) == 0 && st.Borrows == nil && !st.SharesEquipmentBonuses
			if !blind || (set && st.Layer <= Layer4Type && !(st.Layer == Layer4Type && st.SubtypesOnly)) {
				if e.source != nil {
					return whyCardName(*e.source), true
				}
				return "", true
			}
		default:
			return "", true
		}
	}
	found := false
	other := func(c *Card) bool {
		d := catalogDef(catalogAbilityKeyOf(c))
		if d == nil {
			return false
		}
		rest := *d
		rest.Static = nil
		if allEntryOnly(rest.Replacements) {
			rest.Replacements = nil
		}
		global, own := defBearsRules(&rest)
		return global || own
	}
	g.forEachCommandSourceLocked(func(src *Card) bool {
		if other(src) {
			card, found = whyCardName(*src), true
		}
		return !found
	})
	if found || g.Battlefield == nil {
		return card, found
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if other(c) || (c.AttachedTo.Kind == TargetCard && c.AttachedTo.ID != uuid.Nil && c.HasSubtype("Aura")) {
			return whyCardName(*c), true
		}
		// A backstop: every effect that hands out a bundle is refused
		// above, as a static with GrantAbilities, a grantAbilities mod or
		// an effect type not listed.
		for _, ga := range layeredGrants(c) {
			if len(bundleStatics(ga.Key)) > 0 {
				return whyCardName(*c), true
			}
		}
	}
	return "", false
}

// addKeywordsOnYourCreaturesLocked reads a FootprintKeywordsOnYourCreatures
// step into a: every creature the controller controls, through the layers,
// is given keywords, and the set itself is read.
//
// Caller must hold g.mu.
func (g *Game) addKeywordsOnYourCreaturesLocked(a *triggerAccess, you uuid.UUID, s FootprintStep) bool {
	if ok, _ := grantKeywordsDescribed(s.Keywords); !ok {
		return false
	}
	if a.keyworded == nil {
		a.keyworded = map[uuid.UUID]bool{}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == you && c.IsCreature() {
			a.keyworded[c.InstanceID] = true
		}
	}
	a.creatureSetReads = true
	a.keywordSet = true
	return true
}
