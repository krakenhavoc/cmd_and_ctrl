package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// affiliations.go — player affiliations (S82 seam S8-13, #6479): a
// Ravnican guild, and the Tarkir clans, Strixhaven colleges and Super Hero
// or Super Villain roles a face-up plane gives each player, plus the two
// monarchy rules Fioran Reformist's democracy prints.
//
// None of these is a counter, a permanent or a designation the
// Comprehensive Rules define; each is a fact about a player that a card
// names and later cards read, as coolness (coolness.go) is.
//
//   - A GUILD is a pair of colours ("WU" is the Azorius Senate). A player
//     is in at most one: joining another leaves the first ("If you leave
//     another guild this way", The Roaming Guild Pack). It lasts the game.
//   - A PLANE AFFILIATION is a kind ("clan", "college", "super") and a
//     value ("Abzan", "Lorehold", "Super Hero") a plane gave the player
//     "for as long as this plane is face up" / "as long as you are on
//     this plane" (Goldengrave, Strixhaven Rivalry, Showdown of the
//     Supers). It names the plane OBJECT (instance and epoch, CR 400.7)
//     and is read as held only while that object is still face up in the
//     planar command zone (CR 901.11), so planeswalking away ends it with
//     no sweep and a plane met again is a new object that gave nobody
//     anything yet. A player holds one of each kind; a newer one replaces
//     it.
//
// The secret choices the planes print ("each player secretly chooses")
// are the secret choice round's (secret_choice_round.go); only the
// revealed answers are stored here, so nothing on Player is hidden.
//
// THE MONARCHY. "Get rid of the monarchy" is ClearMonarchForEffect: the
// game continues with no monarch (CR 725.4's state, reached by an
// effect). "Players can't become the monarch" while a permanent is on the
// battlefield is a printed static (CardDef.PlayersCantBecomeMonarch), read
// live by the one gate every "becomes the monarch" passes
// (playerCantBecomeMonarchLocked).

// Affiliation kinds a plane gives. On-disk values: never renamed.
const (
	// AffiliationClan is a Tarkir clan (Goldengrave).
	AffiliationClan = "clan"
	// AffiliationCollege is a Strixhaven college (Strixhaven Rivalry).
	AffiliationCollege = "college"
	// AffiliationSuper is "a Super Hero or a Super Villain" (Showdown of
	// the Supers).
	AffiliationSuper = "super"
)

// Affiliations is a player's guild and plane affiliations.
type Affiliations struct {
	// Guild is the player's guild as its two colour letters in WUBRG
	// order ("WU"), empty for none.
	Guild string `json:"guild,omitempty"`
	// OnPlane are the affiliations a plane gave, newest last, at most one
	// per kind.
	OnPlane []PlaneAffiliation `json:"onPlane,omitempty"`
}

// PlaneAffiliation is one affiliation a plane gave a player.
type PlaneAffiliation struct {
	Kind  string            `json:"kind"`
	Value string            `json:"value"`
	Plane PermissionCardRef `json:"plane"`
}

// Clone returns a deep copy; nil stays nil.
func (a *Affiliations) Clone() *Affiliations {
	if a == nil {
		return nil
	}
	out := *a
	out.OnPlane = slices.Clone(a.OnPlane)
	return &out
}

// GuildColors normalises colour letters to a guild: the distinct WUBRG
// letters of `colors` in WUBRG order, or "" unless there are exactly two.
func GuildColors(colors string) string {
	var out strings.Builder
	for _, l := range "WUBRG" {
		if strings.ContainsRune(strings.ToUpper(colors), l) {
			out.WriteRune(l)
		}
	}
	if out.Len() != 2 {
		return ""
	}
	return out.String()
}

// GuildForEffect is `player`'s guild ("WU"), "" for none or a player not in
// the game.
//
// Caller must hold g.mu (read or write).
func (g *Game) GuildForEffect(player uuid.UUID) string {
	p := g.playerByIDLocked(player)
	if p == nil || p.Affiliations == nil {
		return ""
	}
	return p.Affiliations.Guild
}

// InGuildOfColorForEffect is "if you're in a <color> guild": the player's
// guild includes the colour letter.
//
// Caller must hold g.mu (read or write).
func (g *Game) InGuildOfColorForEffect(player uuid.UUID, color string) bool {
	guild := g.GuildForEffect(player)
	return guild != "" && strings.Contains(guild, strings.ToUpper(color))
}

// JoinGuildForEffect makes `player` join the guild of `colors` (two
// colours). It answers the guild they left to join it ("" when they were
// in none) and whether they joined: joining the guild they are already in
// changes nothing, and a colour set that is not a pair, or a player not in
// the game, joins nothing.
//
// Caller must hold g.mu (write).
func (g *Game) JoinGuildForEffect(player uuid.UUID, colors string) (left string, joined bool) {
	guild := GuildColors(colors)
	p := g.playerByIDLocked(player)
	if guild == "" || p == nil || p.Eliminated {
		return "", false
	}
	if p.Affiliations == nil {
		p.Affiliations = &Affiliations{}
	}
	if p.Affiliations.Guild == guild {
		return "", false
	}
	left = p.Affiliations.Guild
	p.Affiliations.Guild = guild
	return left, true
}

// planeFaceUpLocked reports whether `ref` is still the face-up planar
// card it names.
func (g *Game) planeFaceUpLocked(ref PermissionCardRef) bool {
	if g.PlanarFaceUp == nil || ref.ID == uuid.Nil {
		return false
	}
	c := findZoneCard(g.PlanarFaceUp, ref.ID)
	return c != nil && c.ObjectEpoch == ref.Epoch
}

// JoinOnPlaneForEffect gives `player` the affiliation kind/value for as
// long as the face-up planar card `plane` stays face up, replacing any
// affiliation of that kind they held. Reports whether it was given: a
// plane that is not face up gives nothing (CR 611.2b), nor does a player
// not in the game.
//
// Caller must hold g.mu (write).
func (g *Game) JoinOnPlaneForEffect(player uuid.UUID, kind, value string, plane uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || kind == "" || value == "" || g.PlanarFaceUp == nil {
		return false
	}
	c := findZoneCard(g.PlanarFaceUp, plane)
	if c == nil {
		return false
	}
	if p.Affiliations == nil {
		p.Affiliations = &Affiliations{}
	}
	kept := p.Affiliations.OnPlane[:0:0]
	for _, a := range p.Affiliations.OnPlane {
		// An affiliation of the same kind is replaced; one whose plane has
		// gone is dropped, since nothing can read it again.
		if a.Kind != kind && g.planeFaceUpLocked(a.Plane) {
			kept = append(kept, a)
		}
	}
	p.Affiliations.OnPlane = append(kept, PlaneAffiliation{
		Kind:  kind,
		Value: value,
		Plane: PermissionCardRef{ID: c.InstanceID, Epoch: c.ObjectEpoch},
	})
	return true
}

// PlaneAffiliationForEffect is `player`'s affiliation of `kind` that a
// still face-up plane gave them, "" when they hold none.
//
// Caller must hold g.mu (read or write).
func (g *Game) PlaneAffiliationForEffect(player uuid.UUID, kind string) string {
	p := g.playerByIDLocked(player)
	if p == nil || p.Affiliations == nil {
		return ""
	}
	for _, a := range p.Affiliations.OnPlane {
		if a.Kind == kind && g.planeFaceUpLocked(a.Plane) {
			return a.Value
		}
	}
	return ""
}

// LivePlaneAffiliationsForEffect is `player`'s plane affiliations that are
// still held, in the order given: the view's reading.
//
// Caller must hold g.mu (read or write).
func (g *Game) LivePlaneAffiliationsForEffect(player uuid.UUID) []PlaneAffiliation {
	p := g.playerByIDLocked(player)
	if p == nil || p.Affiliations == nil {
		return nil
	}
	var out []PlaneAffiliation
	for _, a := range p.Affiliations.OnPlane {
		if g.planeFaceUpLocked(a.Plane) {
			out = append(out, a)
		}
	}
	return out
}

// ClearMonarchForEffect is "get rid of the monarchy": nobody is the
// monarch, and the game goes on without one until a player becomes it
// again. Announced as EventMonarchChanged with no new monarch. Reports
// whether there was a monarch to get rid of.
//
// Caller must hold g.mu (write).
func (g *Game) ClearMonarchForEffect() bool {
	if g.Monarch == uuid.Nil {
		return false
	}
	g.writeMonarchLocked(uuid.Nil)
	return true
}

// CatalogPlayersCantBecomeMonarch reports whether a permanent with the
// given catalog key prints "Players can't become the monarch". carddef.go
// sets it from CardDef.PlayersCantBecomeMonarch; a game-package test may
// stub it.
var CatalogPlayersCantBecomeMonarch func(key string) bool

// battlefieldBarsMonarchLocked reports whether a permanent on the
// battlefield prints "Players can't become the monarch".
//
// Caller must hold g.mu (read or write).
func (g *Game) battlefieldBarsMonarchLocked() bool {
	if CatalogPlayersCantBecomeMonarch == nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		if key := catalogAbilityKeyOf(&g.Battlefield.Cards[i]); key != "" && CatalogPlayersCantBecomeMonarch(key) {
			return true
		}
	}
	return false
}
