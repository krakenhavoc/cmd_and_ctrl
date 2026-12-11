package game

import (
	"slices"
	"sync"

	"github.com/google/uuid"
)

// chaos_in_place.go — S82 GAP12 (#6479), Polis the Planeshifter:
//
//	"When Polis the Planeshifter enters the battlefield, choose a plane at
//	 random from among all planechase planes. Polis the Planeshifter has
//	 all abilities of the last chosen plane. (Rolls of the planar die
//	 don't affect Polis.)
//	 {W}{U}{B}{R}{G}: Flip a coin. If you win the flip, do Polis the
//	 Planeshifter's chaos ensues effect. If you lose the flip, choose a
//	 new plane for Polis the Planeshifter."
//
// # The chosen plane
//
// The plane is chosen from the catalog's planes (owner answer Q2 (a): a
// random catalog pick is drawn from the cards the engine implements, so
// whatever is chosen does something; owner answer Q39 had the missing
// planes built first). It is stored as the permanent's chosen card name
// (Card.ChosenName), which a player already sees on the card, which the
// snapshot already carries, which ends when the permanent leaves (CR
// 400.7) and which is not a copiable value (CR 707.2): a copy of Polis
// chooses its own plane as it enters. Nothing new is stored.
// ChosenPlaneLender turns the name back into the plane's printed
// template, and a layer-6 static gives the permanent that plane's whole
// text box (GiveTextBoxOf, TextBoxPartDef).
//
// # Doing a chaos ensues effect in place
//
// "Do Polis the Planeshifter's chaos ensues effect" is not chaos ensuing
// (CR 311.7): nothing triggers, and no ability is put on the stack for
// players to respond to. The effect of the permanent's own chaos
// ability (every triggered row it has that "chaos ensues" triggers, CR
// 311.7) is done as part of the resolution that says so. The row's
// announcement is the ordinary one, so its modes, its targets and a
// "you may" asked before the stack are chosen now, by the permanent's
// controller, through the very prompts a trigger uses (CR 603.3c,
// 603.3d); the context carries InPlace, and once the announcement is
// complete the item is resolved at once (placeAnnouncedTriggerLocked)
// instead of being queued. The item names its catalog row (ADR 0041
// P9) like any triggered item, so a table paused inside it is a
// restore point, and nothing is stored on the Game: the closure census
// does not move. A row with a target clause it cannot fill does nothing
// (CR 603.3d's removal, read for an ability that is never put on the
// stack).

// placeAnnouncedTriggerLocked is where an announced trigger goes once
// its modes and targets are chosen: onto the pending-trigger queue, or,
// for an ability done in place, through its resolution now.
//
// Caller must hold g.mu in write mode.
func (g *Game) placeAnnouncedTriggerLocked(item *StackItem, tc TriggerContext) {
	if !tc.InPlace {
		g.queueHarvestedTriggerLocked(item)
		return
	}
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	if item.Kind == "" {
		item.Kind = StackItemTriggered
	}
	// No object is put on the stack, so nothing "becomes the target" of
	// one (CR 115.10 is about spells and abilities on the stack).
	item.TargetsAnnouncePending = false
	g.stampSourceObjectLocked(item)
	g.rememberChosenModeLocked(item)
	g.resolveAbilityItemLocked(item)
}

// IsChaosEnsuesRow reports whether `t` is a chaos ability (CR 311.7):
// a triggered row that an effect's "chaos ensues" triggers for `source`.
func IsChaosEnsuesRow(t TriggeredAbility, source *Card) bool {
	if !slices.Contains(t.Watches, EventChaosEnsues) || t.AppliesTo == nil || source == nil {
		return false
	}
	return t.AppliesTo(Event{Kind: EventChaosEnsues}, source, Characteristic{}, nil)
}

// DoChaosEnsuesEffectForEffect is "do <permanent>'s chaos ensues effect"
// for the permanent `sourceID`, done by `controller` as part of the
// resolution in progress: each chaos ability the permanent has (its
// abilities as they are now, or, once it has left the battlefield, as
// they last were, CR 608.2h) is announced in place and resolved at once,
// in printed order. Reports how many were begun; a permanent with no
// chaos ability does nothing.
//
// Caller must hold g.mu in write mode.
func (g *Game) DoChaosEnsuesEffectForEffect(controller, sourceID uuid.UUID) int {
	source, ok := g.chaosEffectSourceLocked(sourceID)
	if !ok {
		return 0
	}
	if controller != uuid.Nil {
		source.Controller = controller
	}
	def := catalogDef(catalogAbilityKeyOf(&source))
	if def == nil {
		return 0
	}
	lki := source.Effective()
	tc := TriggerContext{
		Event:   Event{Kind: EventChaosEnsues, Actor: source.Controller, CardID: source.InstanceID, Source: source.InstanceID},
		InPlace: true,
	}
	n := 0
	for _, t := range def.Triggered {
		if !IsChaosEnsuesRow(t, &source) {
			continue
		}
		n++
		g.dispatchTriggerFromContextLocked(tc, source, lki, t, doublerRef{})
	}
	return n
}

// chaosEffectSourceLocked is the permanent whose chaos ensues effect is
// done: the live object, or its last-known record (CR 608.2h) with the
// abilities it had then.
//
// Caller must hold g.mu.
func (g *Game) chaosEffectSourceLocked(id uuid.UUID) (Card, bool) {
	if c := findBattlefieldCard(g, id); c != nil {
		g.RecomputeLayersIfStaleLocked()
		if c := findBattlefieldCard(g, id); c != nil {
			return *c, true
		}
	}
	info, ok := g.LastKnownPermanentForEffect(id)
	if !ok {
		return Card{}, false
	}
	card, found := g.LookupCardForEffect(id)
	if !found {
		return Card{}, false
	}
	ch := info.Characteristic
	card.Controller = info.Controller
	card.ObjectEpoch = info.Epoch
	card.effective = &ch
	return card, true
}

// CatalogPlaneTemplates is every catalog plane (CR 311) as a printed
// template, in oracle-ID order: the planar card source's planes that the
// catalog implements. Nil with no card source.
func CatalogPlaneTemplates() []Card {
	return rebuildPlaneTemplates().list
}

// ChosenPlaneLender is the printed template of the plane named
// `name` among the catalog planes, the lender of "has all abilities of
// the last chosen plane". False for a name no catalog plane has.
func ChosenPlaneLender(name string) (*Card, bool) {
	if name == "" {
		return nil, false
	}
	planeTemplatesMu.Lock()
	p := planeTemplatesCache
	planeTemplatesMu.Unlock()
	if p == nil || p.byName[name] == 0 {
		// A name the cache has not seen: read the card source again
		// (it is installed once at boot; a test may install another).
		p = rebuildPlaneTemplates()
	}
	i := p.byName[name]
	if i == 0 {
		return nil, false
	}
	c := p.list[i-1]
	return &c, true
}

// planeTemplateSet is the catalog planes and an index by name (the
// position plus one, so the zero value is "absent").
type planeTemplateSet struct {
	list   []Card
	byName map[string]int
}

var (
	planeTemplatesMu    sync.Mutex
	planeTemplatesCache *planeTemplateSet
)

// rebuildPlaneTemplates reads the catalog planes from the installed
// planar card source. A package cache, never a field of Game: it is a
// read of the card database, like the source itself.
func rebuildPlaneTemplates() *planeTemplateSet {
	set := &planeTemplateSet{byName: map[string]int{}}
	if PlanarCards != nil {
		for _, c := range PlanarCards.PlanarCards(PlanarPlanes) {
			if !IsPlaneTypeLine(c.TypeLine) || IsCatalogCard == nil || !IsCatalogCard(c.OracleID) {
				continue
			}
			set.list = append(set.list, c)
			set.byName[c.Name] = len(set.list)
		}
	}
	planeTemplatesMu.Lock()
	planeTemplatesCache = set
	planeTemplatesMu.Unlock()
	return set
}

// ChooseRandomPlaneForEffect chooses a plane at random from among the
// catalog planes for the permanent `sourceID` and stores it as its
// chosen card name (SetChosenNameForEffect, which logs the choice). With
// `newPlane`, the plane it has now is left out ("choose a new plane"),
// unless it is the only one. Drawn from the keyed pick stream, so an undo
// or a restore replays the same plane. Returns the plane's name, empty
// when there is no catalog plane or the permanent has left.
//
// Caller must hold g.mu in write mode.
func (g *Game) ChooseRandomPlaneForEffect(controller, sourceID uuid.UUID, newPlane bool) string {
	c := findBattlefieldCard(g, sourceID)
	if c == nil {
		return ""
	}
	planes := CatalogPlaneTemplates()
	pool := make([]string, 0, len(planes))
	for i := range planes {
		if newPlane && planes[i].Name == c.ChosenName && len(planes) > 1 {
			continue
		}
		pool = append(pool, planes[i].Name)
	}
	if len(pool) == 0 {
		return ""
	}
	name := pool[g.ChooseIndexAtRandomForEffect(RandomDraw{Player: controller, Source: sourceID}, len(pool))]
	g.SetChosenNameForEffect(sourceID, name)
	return name
}

// CatalogLookupComposite is the definition a catalog key resolves to, a
// composite key ("<card>|grant:<part>…") merged with every part as the
// engine's readers see it. Nil for a key nothing answers.
func CatalogLookupComposite(key string) *CardDef { return catalogDef(key) }
