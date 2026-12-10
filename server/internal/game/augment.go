package game

import (
	"strings"

	"github.com/google/uuid"
)

// augment.go — Unstable's host and augment (S7-09, #6479), on ADR 0223's
// merged permanents.
//
// Host and augment are in no edition of the Comprehensive Rules C2 pins
// (MagicCompRules 20260925.txt has neither word as a rule). What this file
// does is what the cards' own reminder text says, with the Unstable release
// notes' combining rules as the engine's reading of it (paraphrased here,
// not quoted):
//
//	Augment {cost} ({cost}, Reveal this card from your hand: Combine it
//	with target host. Augment only as a sorcery.)
//
//   - An augment card has an incomplete triggered ability: a trigger
//     condition and no effect. A host has the ability "When this creature
//     enters, [effect]." Combined, the creature has the augment's trigger
//     condition with the host's effect, and no longer has the host's
//     "When this creature enters" ability.
//   - The combined creature is one creature, the host's own object: it did
//     not enter the battlefield, keeps its counters, damage, attachments
//     and continuous effects, and is not newly under anyone's control.
//   - Its name is the augment's name followed by the host's; its power and
//     toughness are the host's changed by the augment's (+1/+1 is one more
//     each); it has the colors, card types and creature types of both and
//     every ability of both; its mana cost is the host's (an augment has
//     none). It is no longer a host, so it cannot be augmented again.
//   - When it leaves the battlefield, both cards go to the new zone.
//
// # The shape
//
// The activation is an ordinary activated ability that works from the hand
// (ActivatedAbilityShape.Zones, the Forecast shape) with the reveal cost
// and sorcery timing; its target clause is "target host". The card files
// declare it with effects.Augment.
//
// The combine (CombineAugmentForEffect) reuses mutate's merged permanent:
// the host keeps its InstanceID and carries both cards in Card.MergedFrom,
// so leaving the battlefield is mutate's and meld's split (splitMergedForMove)
// with no new code. The combined characteristics are written onto the flat
// printed fields as a copiable effect (augmentedValues), with the host's
// own values stashed in PrintedSelf the way applyMergedValues stashes them,
// and recorded on the host's own MergedFrom entry, so a creature that later
// mutates over or under the combined creature still sees the combination.
//
// The text is a composite catalog key, as for mutate: the combined creature
// keeps the host's oracle ID and gains one derived part,
// AugmentPartKey(augment, host), which the catalog answers with
// AugmentPartDef: every ability of the augment card, and the combined
// trigger, built from the augment's AugmentTrigger and the host's
// HostEffect row and stamped with the part's own key, so a combined trigger
// on the stack names its row and restores with no new effect key. The same
// part, read by mergedCatalogDef, drops the host's HostEffect row
// (dropAugmentedHostRows). A copy of the combined creature copies the flat
// fields, part included, so a Clone of it has the combined text.
//
// # Out of scope
//
//   - Augmenting a host that is already a merged permanent (a mutated
//     creature whose topmost card is a host): the combination is written
//     onto the permanent, but a later mutate onto it re-derives its
//     characteristics from its components without it.

// HostSupertype is the word "Host" on a host card's type line.
const HostSupertype = "Host"

// AugmentKey is the label of an augment card's activated ability, the
// stack line's first word.
const AugmentKey = "Augment"

// AugmentPartPrefix marks a granted-ability part as "an augment card's
// abilities, combined with a host". It carries GrantKeyPrefix, so GrantKey
// leaves it alone.
const AugmentPartPrefix = GrantKeyPrefix + "augment:"

// augmentPartSeparator joins the augment's catalog key to the host's in an
// AugmentPartKey. Neither an oracle ID nor a face suffix contains it.
const augmentPartSeparator = "@"

// AugmentPartKey is the part for an augment card whose catalog key is
// `augment` combined with a host whose catalog key is `host`. Empty when
// either is empty.
func AugmentPartKey(augment, host string) string {
	a, h := BaseCatalogKey(augment), BaseCatalogKey(host)
	if a == "" || h == "" {
		return ""
	}
	return AugmentPartPrefix + a + augmentPartSeparator + h
}

// AugmentPartLender is the augment's and the host's catalog keys an
// AugmentPartKey part names.
func AugmentPartLender(part string) (augment, host string, ok bool) {
	if !strings.HasPrefix(part, AugmentPartPrefix) {
		return "", "", false
	}
	augment, host, ok = strings.Cut(part[len(AugmentPartPrefix):], augmentPartSeparator)
	if !ok || augment == "" || host == "" {
		return "", "", false
	}
	return augment, host, true
}

// IsAugmentDef reports whether a definition is an augment card's: its
// incomplete ability is a triggered one (AugmentTrigger) or, since S8-24,
// an activated one (AugmentActivated).
func IsAugmentDef(d *CardDef) bool {
	return d != nil && (d.AugmentTrigger != nil || d.AugmentActivated != nil)
}

// AugmentPartDef is the definition an AugmentPartKey part `key` resolves
// to: every ability of the augment card (`augment`), and for each of the
// host's HostEffect rows the combined row, the augment's condition with
// that row's effect. `hostName` and `augmentName` make the combined row's
// label. Every triggered row is stamped with `key`, so a combined trigger
// on the stack names this part and restores from it. Nil when the augment
// is not an augment card.
func AugmentPartDef(key string, augment, host *CardDef, augmentName, hostName, text string) *CardDef {
	if !IsAugmentDef(augment) {
		return nil
	}
	d := *augment
	d.GrantText = text
	d.MergedComponent = true
	d.AugmentTrigger = nil
	d.AugmentActivated = nil
	d.AugmentText = ""
	rows := append([]TriggeredAbility(nil), augment.Triggered...)
	activated := append([]ActivatedAbilityShape(nil), augment.Activated...)
	if host != nil {
		for _, h := range host.Triggered {
			if !h.HostEffect {
				continue
			}
			h.HostEffect = false
			label := augmentName + hostName + " — " + augment.AugmentText + " " + hostEffectText(h.Key, hostName)
			if augment.AugmentActivated != nil {
				// S8-24: "{cost}: [the host's effect]".
				if a, ok := augmentedActivatedRow(*augment.AugmentActivated, h, label); ok {
					activated = append(activated, a)
				}
				continue
			}
			row := augment.AugmentTrigger(h, label)
			row.Key = label
			row.HostEffect = false
			rows = append(rows, row)
		}
	}
	d.Triggered = rows
	d.Activated = activated
	IdentifyCatalogRows(key, &d)
	return &d
}

// augmentedActivatedRow is S8-24's combined activated ability: the
// augment's cost and timing (`shape`) with the host row's targets, modes
// and effect. A "you may" on the host row ("When this creature enters,
// you may …") becomes the ability's resolution-time question. Not ok when
// the host row has no effect of its own to lend (its stack item is built
// some other way).
func augmentedActivatedRow(shape ActivatedAbilityShape, h TriggeredAbility, label string) (ActivatedAbilityShape, bool) {
	if h.Effect == nil {
		return ActivatedAbilityShape{}, false
	}
	shape.Label = label
	shape.Targets = h.Targets
	shape.Modes = h.Modes
	shape.Effect = h.Effect
	shape.Purpose = h.Purpose
	if h.OptionalPrompt != nil && shape.MayQuestion == "" {
		shape.MayQuestion = h.OptionalPrompt.Question
		if shape.MayQuestion == "" {
			shape.MayQuestion = label
		}
	}
	return shape, true
}

// hostEffectText is a host row's label without its "<name> — " prefix: the
// effect half the combined label reads.
func hostEffectText(label, hostName string) string {
	if rest, ok := strings.CutPrefix(label, hostName+" — "); ok {
		return rest
	}
	if _, rest, ok := strings.Cut(label, " — "); ok {
		return rest
	}
	return label
}

// dropAugmentedHostRows is the other half of an augment part: the host's
// HostEffect rows are gone from a composite key that carries the part
// naming that host, wherever in the key they came from (the host's own
// base, or a merged part lending it). A new slice; d is otherwise
// untouched.
func dropAugmentedHostRows(d *CardDef, grants []string) *CardDef {
	if d == nil || len(d.Triggered) == 0 {
		return d
	}
	var hosts []string
	for _, g := range grants {
		if _, host, ok := AugmentPartLender(g); ok {
			hosts = append(hosts, host)
		}
	}
	if len(hosts) == 0 {
		return d
	}
	keep := make([]TriggeredAbility, 0, len(d.Triggered))
	for _, t := range d.Triggered {
		if t.HostEffect && containsString(hosts, BaseCatalogKey(t.row.key)) {
			continue
		}
		keep = append(keep, t)
	}
	d.Triggered = keep
	return d
}

// IsHostPtr reports whether a permanent is a host: a creature with the
// Host supertype, read through the layers.
func IsHostPtr(c *Card) bool {
	return c != nil && c.IsCreature() && c.HasSupertype(HostSupertype)
}

// augmentedValues is the combined creature's copiable values: the host's
// (`host`) with the augment's (`aug`) combined in, per the file comment.
// `part` is the AugmentPartKey the text gains.
func augmentedValues(host, aug PrintedValues, part string) PrintedValues {
	v := host.Clone()
	v.Name = aug.Name + host.Name
	v.TypeLine = augmentedTypeLine(host.TypeLine, aug.TypeLine)
	v.Power += aug.Power
	v.Toughness += aug.Toughness
	v.Colors = unionStrings(v.Colors, aug.Colors)
	v.ColorIdentity = unionStrings(v.ColorIdentity, aug.ColorIdentity)
	for _, kw := range aug.Keywords {
		if !containsFold(v.Keywords, kw) {
			v.Keywords = append(v.Keywords, kw)
		}
	}
	if part != "" {
		v.GrantedAbilities = append(v.GrantedAbilities, part)
	}
	// The augment's own copy grants are its abilities too.
	v.GrantedAbilities = append(v.GrantedAbilities, aug.GrantedAbilities...)
	return v
}

// augmentedTypeLine is the host's type line without "Host", with the
// augment's card types and creature types added.
func augmentedTypeLine(host, aug string) string {
	hs, ht, hsub := ParseTypeLine(host)
	_, at, asub := ParseTypeLine(aug)
	var super []string
	for _, s := range hs {
		if s != HostSupertype {
			super = append(super, s)
		}
	}
	types := unionStrings(ht, at)
	subs := unionStrings(hsub, asub)
	return composeTypeLine(super, types, subs)
}

// CombineAugmentForEffect combines the augment card `augmentID`, in its
// owner's hand (or in exile: Strutting Turkey), with the host `hostID` on the battlefield, for `actor`
// (the player who augmented). Reports whether it combined: false, and
// nothing changes, when the card is no longer in that hand, is not an
// augment card, or the host is gone or no longer a host.
//
// Neither card enters the battlefield (no zone move, no ETB): the augment
// card leaves the hand as a new object and becomes part of the host, and
// EventAugment fires.
//
// Caller must hold g.mu, inside a resolution.
func (g *Game) CombineAugmentForEffect(actor, augmentID, hostID uuid.UUID) bool {
	return g.combineAugmentLocked(actor, augmentID, hostID, false)
}

// CombineAugmentFromGraveyardForEffect is "Combine this card from your
// graveyard with target host" (Zombified, S8-24): CombineAugmentForEffect
// for an augment card in its owner's graveyard, and only there. False,
// and nothing changes, when the card has left that graveyard.
//
// Caller must hold g.mu, inside a resolution.
func (g *Game) CombineAugmentFromGraveyardForEffect(actor, augmentID, hostID uuid.UUID) bool {
	return g.combineAugmentLocked(actor, augmentID, hostID, true)
}

// combineAugmentLocked is the combine itself, from a hand or the exile
// zone, or (fromGraveyard) from a graveyard.
func (g *Game) combineAugmentLocked(actor, augmentID, hostID uuid.UUID, fromGraveyard bool) bool {
	host := findBattlefieldCard(g, hostID)
	if !IsHostPtr(host) {
		return false
	}
	if fromGraveyard {
		var yard *Zone
		for _, p := range g.Seats {
			if p != nil && p.Graveyard != nil && p.Graveyard.Contains(augmentID) {
				yard = p.Graveyard
				break
			}
		}
		if yard == nil {
			return false
		}
		return g.combineAugmentFromZoneLocked(actor, augmentID, hostID, yard)
	}
	var hand *Zone
	for _, p := range g.Seats {
		if p != nil && p.Hand != nil && p.Hand.Contains(augmentID) {
			hand = p.Hand
			break
		}
	}
	if hand == nil && g.Exile != nil && g.Exile.Contains(augmentID) {
		// An exiled augment card combines too (Strutting Turkey): the
		// zone it is combined from is a hand or the exile zone.
		hand = g.Exile
	}
	if hand == nil {
		return false
	}
	return g.combineAugmentFromZoneLocked(actor, augmentID, hostID, hand)
}

// combineAugmentFromZoneLocked combines the augment card `augmentID` in
// `hand` (the zone it is combined from) with the host `hostID`.
func (g *Game) combineAugmentFromZoneLocked(actor, augmentID, hostID uuid.UUID, hand *Zone) bool {
	var augCard *Card
	for i := range hand.Cards {
		if hand.Cards[i].InstanceID == augmentID {
			augCard = &hand.Cards[i]
		}
	}
	if augCard == nil || !IsAugmentDef(CatalogLookup(BaseCatalogKey(catalogKeyOf(augCard)))) {
		return false
	}
	scratch := &Zone{Kind: ZoneExile}
	if _, err := MoveCard(hand, scratch, augmentID); err != nil {
		return false
	}
	comp := scratch.Cards[0]
	comp.Controller = comp.Owner
	comp.ManaAbilities, comp.ActivatedAbilities = nil, nil
	host := findBattlefieldCard(g, hostID)
	if host == nil {
		return false
	}
	hostVals := CopiableValuesOf(*host)
	part := AugmentPartKey(catalogKeyOf(&comp), underlyingTextKeyOf(host))
	v := augmentedValues(hostVals, CopiableValuesOf(comp), part)
	if !IsMergedPtr(host) {
		self := Card{
			InstanceID:  host.InstanceID,
			ObjectEpoch: host.ObjectEpoch,
			Owner:       host.Owner,
			Controller:  host.Owner,
			IsCommander: host.IsCommander,
			NeedsEffect: host.NeedsEffect,
		}
		self.setPrintedValues(v)
		host.MergedFrom = []Card{self}
	}
	host.MergedFrom = append(host.MergedFrom, comp)
	if host.PrintedSelf == nil {
		own := printedValuesOf(*host)
		host.PrintedSelf = &own
	}
	host.setPrintedValues(v.withTokenStatus(IsTokenPtr(host)))
	g.layerVersion.Add(1)
	g.EmitEvent(Event{
		Kind:   EventAugment,
		CardID: hostID,
		Source: comp.InstanceID,
		Actor:  actor,
		Label:  comp.Name,
	})
	return true
}
