package game

import (
	"errors"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// emblem.go is CR 114: the one object that exists only in the command
// zone, has no characteristics at all, and cannot be interacted with.
//
//	114.1  An emblem is a marker that represents an object that has no
//	       characteristics other than the abilities defined by the
//	       effect that created it.
//	114.2  Emblems exist in the command zone.
//	114.3  Abilities of emblems function in the command zone.
//	114.4  An emblem is neither a card nor a permanent.
//	114.5  "You get an emblem with [ability]" — the emblem is put into
//	       its owner's command zone, and its owner is its controller.
//
// ADR 0064 has the decisions. The short version:
//
//   - An emblem is an ordinary `Card` with a synthetic catalog key,
//     `"emblem:" + <the creating card's CatalogKey>`. That key IS its
//     identity, so CatalogLookup / CatalogStaticAbilities /
//     CatalogTriggers / CatalogAbilityKey work on it unchanged and no
//     field is added to Card.
//
//   - It lives in `Player.Emblems`, a SECOND command-zone slice beside
//     `Player.Command`. It is the command zone (CR 114.2); the split is
//     because every existing reader of Command.Cards means "commander
//     card" — the cast enumerator, the commander tax, the admin move
//     verb, ReplaceDeck, and the CR 704.5d token sweep that would
//     DELETE anything token-shaped sitting there.
//
//     The split is not a workaround, it is the enforcement: ZoneRef is
//     {Kind, Owner} with no discriminator, so zoneFromRefLocked,
//     routeDestinationLocked, castSourceZoneLocked, findCardZoneLocked
//     and findCardByIDLocked all resolve {command, owner} to
//     p.Command. An emblem therefore cannot be cast, moved, targeted,
//     sacrificed or destroyed, because no verb in the engine can name
//     it — which is exactly CR 114.
//
//   - Its statics join the layer pass's source list
//     (emblemContinuousEffectsLocked, called from
//     activeStaticAbilitiesLocked) and its triggers join the
//     harvester's zone walk (harvestFromEmblemsLocked, called from
//     triggerHarvester.OnEvent). One line each, no second pass.
//
//   - The only thing that removes one is CR 800.4a, its owner leaving
//     the game (leave_game.go).

// EmblemKeyPrefix marks a catalog key as an emblem's rather than a
// card's. A real Scryfall oracle ID is a UUID, so the prefix can never
// collide with one, and `effects.Register` files the emblem's CardDef
// under this key in the same map cards use.
const EmblemKeyPrefix = "emblem:"

// ErrNoEmblemRegistered is returned by CreateEmblemForEffect when the
// card whose ability is resolving declares no emblem. It means the
// card file is wrong — an ability said "you get an emblem" and no
// Spec.Emblem says what is on it — so it is an error rather than a
// silent no-op.
var ErrNoEmblemRegistered = errors.New("game: no emblem is registered for this source")

// EmblemKey is the catalog key of the emblem a card creates, derived
// from the card's own CatalogKey. A multi-face card gets the right one
// for free: a back face registers under "<oracle>#1", so its emblem is
// "emblem:<oracle>#1".
func EmblemKey(sourceKey string) string {
	if sourceKey == "" {
		return ""
	}
	return EmblemKeyPrefix + sourceKey
}

// EmblemVariantKey is the catalog key of the n-th emblem a card creates,
// for the rare card whose abilities create different emblems (Kaya, Ghost
// Haunter's −1 and −2, S82 S9-20): n 1 is EmblemKey's, and n 2 or more is
// that key with "+<n>". Like EmblemKey it can never collide with a card's
// key, and the emblem object carries it as its OracleID, so the catalog
// finds the right abilities through the ordinary lookup.
func EmblemVariantKey(sourceKey string, n int) string {
	if sourceKey == "" || n <= 1 {
		return EmblemKey(sourceKey)
	}
	return EmblemKey(sourceKey) + "+" + strconv.Itoa(n)
}

// IsEmblem reports whether this object is an emblem (CR 114) rather
// than a card or a token.
//
// It reads the catalog key rather than a flag on Card, because the key
// IS the identity: CR 114.1 says an emblem has no characteristics
// other than the abilities the effect defined, and the key is the
// handle on those abilities. A second source of truth would only be
// something for the first to disagree with later.
func (c Card) IsEmblem() bool {
	return strings.HasPrefix(c.OracleID, EmblemKeyPrefix)
}

// EmblemDef is the presentation half of an emblem's catalog entry: the
// name the board and the log give it, and the ability text a player
// reads on hover. The abilities themselves are the ordinary Static and
// Triggered slots of the same CardDef.
//
// Set only on an emblem's own def (the one filed under EmblemKey), so
// `CardDef.Emblem != nil` is how the engine tells an emblem's def from
// a card's.
type EmblemDef struct {
	// Label names the emblem: "Elspeth, Sun's Champion emblem".
	Label string
	// Text is the emblem's printed ability, verbatim.
	Text string
	// Lines are the emblem's abilities line by line, each with the
	// count it is gained at — set only on an emblem whose abilities
	// switch on one by one (the Ring, CR 701.54c, ADR 0114 §2). For
	// such an emblem, EmblemsForPlayer derives Text from the lines it
	// has right now, because the emblem has no other text (CR 114.1).
	Lines []EmblemLine
	// Boon marks a one-time boon (ADR 0099 amendment 2026-11-24,
	// #5948): an Alchemy object that works like an emblem — it is the
	// player's, lives beside their emblems and has one triggered
	// ability — but is used up the first time that ability triggers.
	// The catalog makes every boon trigger "triggers only once"
	// (TriggeredAbility.OnlyOnce), and the harvest removes the boon as
	// soon as its trigger has been claimed (sweepSpentBoonsLocked), so
	// a boon never triggers twice and never lingers on the board.
	Boon bool
}

// EmblemLine is one line of an emblem whose abilities are gained in
// order: its text and the count at which the emblem gains it (CR
// 701.54c: "as long as the Ring has tempted that player N or more
// times").
type EmblemLine struct {
	Text string
	At   int
}

// EmblemView is one emblem as the projection and the tests read it.
// Derived, never stored: Label and Text come from the catalog on every
// read, so a text fix in a card file reaches a game already in
// progress.
type EmblemView struct {
	InstanceID uuid.UUID
	Label      string
	Text       string
	// Level is how many times the Ring has tempted the emblem's owner
	// (Card.RingTemptations, ADR 0114 §2); 0 for every other emblem.
	Level int
	// Lines are the catalog's EmblemDef.Lines, every one of them, so a
	// display can show the lines not gained yet beside the ones that
	// are (ADR 0114 owner decision 1). Nil for an ordinary emblem.
	Lines []EmblemLine
}

// CreateEmblemForEffect is CR 114.5's "you get an emblem": the one
// seam that makes one. `sourceCardID` is the card whose ability is
// resolving; the emblem it creates is the one that card's Spec
// declares.
//
// The source is looked up in EVERY zone, not just the battlefield: a
// planeswalker can be killed in response to its own ultimate and the
// ability still resolves (CR 608.2), so the card is usually in a
// graveyard by the time this runs. CatalogKey is face-stable across
// that move for every single-faced card, and a card that changed face
// on the way out has already been reset by MoveCard (CR 712.8a).
//
// Caller must hold g.mu in write mode — this is an effect-side helper
// and the resolution path already holds it.
func (g *Game) CreateEmblemForEffect(owner uuid.UUID, sourceCardID uuid.UUID) error {
	return g.createEmblemLocked(owner, sourceCardID, 0)
}

// CreateEmblemVariantForEffect is CreateEmblemForEffect for the n-th
// emblem the source card declares (EmblemVariantKey): Kaya, Ghost Haunter's
// −2 makes its second.
//
// Caller must hold g.mu in write mode.
func (g *Game) CreateEmblemVariantForEffect(owner uuid.UUID, sourceCardID uuid.UUID, n int) error {
	return g.createEmblemVariantLocked(owner, sourceCardID, 0, n)
}

// CreateEmblemWithNumberForEffect is CreateEmblemForEffect for an emblem
// or boon whose text reads a number the creating effect noted (S7-04,
// #6479: Mephit's Enthusiasm's "where X is the noted number"). The number
// rides the emblem object's ChosenNumber, which the snapshot carries, so
// its ability reads it off its source (Card.ChosenNumber) when it
// triggers.
//
// Caller must hold g.mu in write mode.
func (g *Game) CreateEmblemWithNumberForEffect(owner uuid.UUID, sourceCardID uuid.UUID, n int) error {
	return g.createEmblemLocked(owner, sourceCardID, n)
}

func (g *Game) createEmblemLocked(owner uuid.UUID, sourceCardID uuid.UUID, number int) error {
	return g.createEmblemVariantLocked(owner, sourceCardID, number, 1)
}

func (g *Game) createEmblemVariantLocked(owner uuid.UUID, sourceCardID uuid.UUID, number, variant int) error {
	p := g.playerByIDLocked(owner)
	if p == nil {
		return ErrPlayerNotFound
	}
	src := g.findCardByIDLocked(sourceCardID)
	if src == nil {
		return ErrCardNotFound
	}
	// BaseCatalogKey: the emblem is filed under the CARD's key, so a
	// source carrying CR 707.9a granted abilities must not derive a
	// key nothing registered (copy_grants.go).
	key := EmblemVariantKey(BaseCatalogKey(catalogKeyOf(src)), variant)
	def := catalogDef(key)
	if def == nil || def.Emblem == nil {
		return ErrNoEmblemRegistered
	}
	if p.Emblems == nil {
		p.Emblems = newZone(ZoneCommand, p.ID)
	}
	// CR 114.1: every characteristic stays at its zero value — no
	// types, no mana cost, no colours, no P/T. `Name` is the board
	// label rather than a characteristic, and the empty TypeLine is
	// also what keeps the emblem clear of IsToken(), which is a
	// TypeLine test, and of the CR 704.5d sweep that runs it over the
	// command zone.
	p.Emblems.PushTop(Card{
		InstanceID: uuid.New(),
		Name:       def.Emblem.Label,
		OracleID:   key,
		Owner:      p.ID,
		Controller: p.ID,
		// CR 613.7c: a continuous effect from a static ability of an
		// emblem takes its timestamp when the emblem is created. This
		// is the object's CR 613.7 timestamp slot, under a
		// battlefield-flavoured name.
		EnteredBattlefieldAt: timeNowUnixNano(),
		ChosenNumber:         number,
	})
	// Nothing emitted an event for the creation (ADR 0064 Decision 5),
	// so the invalidation is by hand — same shape as CR 800.4a's
	// removal in leave_game.go. An emblem with only triggers costs one
	// wasted recompute here and nothing after.
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return nil
}

// EmblemsForPlayer is the read side: every emblem a player has, with
// the label and text the catalog gives it. Returns nil for a player
// with none, which is nearly all of them.
//
// Caller must hold g.mu (read or write).
func (g *Game) EmblemsForPlayer(playerID uuid.UUID) []EmblemView {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Emblems == nil || len(p.Emblems.Cards) == 0 {
		return nil
	}
	var out []EmblemView
	for _, c := range p.Emblems.Cards {
		// ADR 0227: a conspiracy shares the container and is not an
		// emblem; ConspiraciesOf reads it.
		// ADR 0231 / 0232: nor is a scheme (SchemesOf) or a vanguard
		// (VanguardOf).
		// S7-21: nor is a rank (RankOf).
		if IsConspiracy(c) || IsScheme(c) || IsVanguard(c) || IsRank(c) {
			continue
		}
		v := EmblemView{InstanceID: c.InstanceID, Label: c.Name, Level: c.RingTemptations}
		if def := catalogDef(CatalogKey(c)); def != nil && def.Emblem != nil {
			v.Label = def.Emblem.Label
			v.Text = def.Emblem.Text
			if len(def.Emblem.Lines) > 0 {
				v.Lines = append([]EmblemLine(nil), def.Emblem.Lines...)
				v.Text = emblemTextAt(def.Emblem.Lines, c.RingTemptations)
			}
		}
		out = append(out, v)
	}
	return out
}

// emblemLabelLocked is the board label of the emblem with instance ID
// `id`, if `id` names an emblem: the catalog's label, falling back to
// the object's name. Used where a rule read off an emblem has to be
// named to a player (ADR 0114 §5).
//
// Caller must hold g.mu (read or write).
func (g *Game) emblemLabelLocked(id uuid.UUID) (string, bool) {
	if id == uuid.Nil {
		return "", false
	}
	label, found := "", false
	g.forEachEmblemLocked(func(src *Card) bool {
		if src.InstanceID != id {
			return true
		}
		found, label = true, src.Name
		if def := catalogDef(CatalogKey(*src)); def != nil && def.Emblem != nil && def.Emblem.Label != "" {
			label = def.Emblem.Label
		}
		return false
	})
	return label, found
}

// emblemTextAt is the text of the lines an emblem has at `level`: every
// line gained at that count or lower, in order, one per line.
func emblemTextAt(lines []EmblemLine, level int) string {
	var parts []string
	for _, l := range lines {
		if l.At <= level {
			parts = append(parts, l.Text)
		}
	}
	return strings.Join(parts, "\n")
}

// emblemContinuousEffectsLocked is the emblem half of the layer pass's
// source gather (CR 114.3 — an emblem's abilities function in the
// command zone). It builds the same staticContinuousEffect adapter the
// battlefield and the turn-scoped registry use, so an emblem's static
// sorts into the same CR 613.7 timestamp order as everything else and
// needs no second application pass.
//
// `live` stays false, for the reason a turn-scoped static's does: only
// a permanent on the battlefield can be silenced by a CR 613.1f
// ability-removing effect, and nothing in the game can name an emblem
// to remove its abilities.
//
// The returned source pointers reference into p.Emblems.Cards with the
// same lifetime contract as the battlefield pointers: valid for one
// recompute pass, never retained across a mutation.
//
// Caller must hold g.mu in write mode (the recompute pass does).
func (g *Game) emblemContinuousEffectsLocked() []ContinuousEffect {
	if CatalogStaticAbilities == nil {
		return nil
	}
	var out []ContinuousEffect
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for i := range p.Emblems.Cards {
			src := &p.Emblems.Cards[i]
			abilities := staticAbilitiesOf(src)
			for _, ab := range abilities {
				out = append(out, staticContinuousEffect{
					ability:   ab,
					source:    src,
					timestamp: src.EnteredBattlefieldAt,
				})
			}
		}
	}
	return out
}

// forEachEmblemLocked calls fn with every emblem of every seat, in seat
// order and creation order, until fn returns false. It is the emblem
// walk the rule gates share (ADR 0109 §5): the cast gate, the land-play
// gate, the game-end gates and the untap caps each read an emblem as a
// second source beside the battlefield, because CR 114.4 says an
// emblem's abilities function in the command zone. The emblem is the
// source, so "your opponents" is read off its controller, which is its
// owner and never changes (CR 114.2).
//
// A player who left the game has no emblems to walk: CR 800.4a took
// them with the player (leave_game.go sweeps p.Emblems).
//
// The pointer is into p.Emblems.Cards and is valid for one walk under
// the lock the caller holds.
//
// Caller must hold g.mu (read or write).
func (g *Game) forEachEmblemLocked(fn func(src *Card) bool) {
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for i := range p.Emblems.Cards {
			if !fn(&p.Emblems.Cards[i]) {
				return
			}
		}
	}
}

// emblemByIDLocked is the emblem with instance ID `id` and the zone it
// is in (the command zone, CR 114.2), or (nil, "") when no seat has
// one. It is how the activation verb finds an emblem whose ability is
// activated (#5868, CR 113.6): an emblem is not in the card index, so
// every other lookup still cannot name it.
//
// The pointer is into p.Emblems.Cards and is valid under the lock the
// caller holds. Caller must hold g.mu (read or write).
func (g *Game) emblemByIDLocked(id uuid.UUID) (*Card, ZoneKind) {
	var found *Card
	if id == uuid.Nil {
		return nil, ""
	}
	g.forEachEmblemLocked(func(src *Card) bool {
		if src.InstanceID == id {
			found = src
			return false
		}
		return true
	})
	if found == nil {
		return nil, ""
	}
	return found, ZoneCommand
}

// EmblemObjectLocked is a copy of the emblem object with instance ID
// `id`, for a projection that reads its activated abilities (#5868).
// False when no seat has that emblem.
//
// Caller must hold g.mu (read or write).
func (g *Game) EmblemObjectLocked(id uuid.UUID) (Card, bool) {
	c, _ := g.emblemByIDLocked(id)
	if c == nil {
		return Card{}, false
	}
	return *c, true
}

// harvestFromEmblemsLocked is the emblem half of the trigger
// harvester's walk. It is harvestFromZone over each seat's emblem
// zone, which is all an emblem's triggered ability needs: the harvest
// reads CatalogAbilityKey, runs AppliesTo against the source, and
// builds the item with the source's controller, so "whenever YOU draw
// a card" resolves ByYou against the emblem's owner with no special
// case anywhere.
//
// Caller must hold g.mu in write mode (the notify path does).
func (g *Game) harvestFromEmblemsLocked(pass *harvestPass) {
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil || len(p.Emblems.Cards) == 0 {
			continue
		}
		g.harvestFromZone(pass, p.Emblems)
		g.sweepSpentBoonsLocked(p)
	}
}

// sweepSpentBoonsLocked removes each of p's boons whose triggered
// ability has triggered (EmblemDef.Boon). It runs after the emblem walk,
// never inside it, so the walk's slice is not changed under it. The
// trigger already on the stack resolves without its source, as any
// ability does (CR 113.7a).
//
// Caller must hold g.mu in write mode.
func (g *Game) sweepSpentBoonsLocked(p *Player) {
	if p == nil || p.Emblems == nil {
		return
	}
	var spent []uuid.UUID
	for _, c := range p.Emblems.Cards {
		if g.boonSpentLocked(c) {
			spent = append(spent, c.InstanceID)
		}
	}
	if len(spent) == 0 {
		return
	}
	for _, id := range spent {
		_, _ = p.Emblems.Remove(id)
	}
	g.layerVersion.Add(1)
}

// boonSpentLocked reports whether c is a boon one of whose triggered
// abilities has triggered.
func (g *Game) boonSpentLocked(c Card) bool {
	def := catalogDef(c.OracleID)
	if def == nil || def.Emblem == nil || !def.Emblem.Boon {
		return false
	}
	for _, t := range def.Triggered {
		if t.Key != "" && g.OnlyOnceTriggered[ObjectTallyKey(c.InstanceID, c.ObjectEpoch, t.Key)] >= max(t.OnlyTimes, 1) {
			return true
		}
	}
	return false
}
