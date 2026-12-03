package game

import (
	"sort"

	"github.com/google/uuid"
)

// max_hand_size.go — CR 402.2's maximum hand size as a timestamp-ordered
// fold (ADR 0113 §3, #2074).
//
// Until #2074 the engine knew one shape: "you have no maximum hand
// size" (Spec.NoMaxHandSize, #338), and a player-level grant written by
// Finale of Revelation that always won. Nothing set a number, nothing
// changed one, nothing reached another player, and nothing was ordered.
//
// CR 613.11 puts every effect that modifies a player's maximum hand
// size after all other continuous effects, "in timestamp order". So
// the answer is a fold from seven over every effect that applies to
// the player, oldest first:
//
//   - each battlefield permanent's printed statics (CardDef.HandSize),
//     read through CatalogAbilityKey (a permanent that has lost its
//     abilities gives nothing, CR 613.1f) and under each entry's
//     designation gate, at the permanent's own timestamp (CR 613.7a,
//     Card.layerTimestamp);
//   - a granted change with a duration (PlayerStatic.HandSize, #2108),
//     at the time it was made, while its duration lasts;
//   - the player's own grant (Player.MaxHandSize, written by a resolved
//     spell or the sandbox action) when it is not the default, at the
//     time it was written (CR 613.7b, Player.MaxHandSizeAt).
//
// Still DERIVED, never written (#338). A player-level static has no
// object characteristic and no CR 613 layer to sit in, so the cleanup
// step asks the battlefield at the moment it needs an answer. Deriving
// is what makes the leave case right for free: a "set on enter, restore
// on leave" design has to answer "restore to what?", and gets two
// Thought Vessels (the first to leave restores the cap while the second
// is still out) and an intervening change wrong. Nothing is stored, so
// undo and restore need nothing either.

// HandSizePlayers is who a maximum-hand-size static reaches, relative to
// the controller of the permanent that has it.
type HandSizePlayers int

const (
	// HandSizeYou — "your maximum hand size …", "you have no maximum
	// hand size". The zero value, so the #338 shorthand is the default.
	HandSizeYou HandSizePlayers = iota
	// HandSizeEachOpponent — "each opponent's maximum hand size …"
	// (Jin-Gitaxias, Core Augur). CR 102.3: in free-for-all Commander,
	// every other player.
	HandSizeEachOpponent
	// HandSizeEachPlayer — "players have no maximum hand size" (Price
	// of Knowledge).
	HandSizeEachPlayer
	// HandSizeChosenPlayer — "the chosen player's maximum hand size …"
	// (Cursed Rack): the player the permanent's Card.ChosenPlayer names.
	// A permanent with no chosen player reaches nobody.
	HandSizeChosenPlayer
	// HandSizeAttachedController — "enchanted creature has 'You have no
	// maximum hand size'" (Nerd Rage): the controller of the permanent
	// this one is attached to, which is "you" of the granted ability. An
	// unattached permanent reaches nobody. Additive; catalog data, never
	// serialised.
	HandSizeAttachedController
)

// HandSizeKind is what a maximum-hand-size static does to the value it
// is folded over.
type HandSizeKind int

const (
	// HandSizeNoMaximum — "… have no maximum hand size". Makes the
	// value unbounded until a later Set.
	HandSizeNoMaximum HandSizeKind = iota
	// HandSizeSet — "… maximum hand size is N" (N ≥ 0).
	HandSizeSet
	// HandSizeModify — "… is increased / reduced by N" (N ≠ 0). Adds N
	// to a number; leaves "no maximum" unbounded.
	HandSizeModify
)

// HandSizeStatic is ONE printed static that sets or changes a player's
// maximum hand size (ADR 0113 §3 decision 1). Catalog data, declared on
// effects.Spec.HandSize; never serialised.
type HandSizeStatic struct {
	Players HandSizePlayers
	Kind    HandSizeKind
	N       int
	// When is the designation gate (ADR 0071): a Room's door, a Class
	// level. The zero value is no gate.
	When Designation
	// Dynamic, when set, is read every time the maximum is asked for:
	// ok false means the entry does not apply right now (Winter,
	// Misanthropic Guide's delirium), and n replaces N (Midnight Oil's
	// "equal to the number of hour counters"). The entry keeps its
	// permanent's timestamp whenever it applies (CR 613.11). Called with
	// g.mu held, so it reads the board through the ForEffect accessors
	// only. Catalog data like the rest of the struct: nothing reachable
	// from Game holds it.
	Dynamic func(g *Game, source *Card) (n int, ok bool)
}

// Reaches reports whether this static, on a permanent controlled by
// `controller` whose chosen player is `chosen`, applies to player `p`.
func (s HandSizeStatic) Reaches(controller, chosen, p uuid.UUID) bool {
	switch s.Players {
	case HandSizeYou:
		return p == controller
	case HandSizeEachOpponent:
		return p != controller
	case HandSizeEachPlayer:
		return true
	case HandSizeChosenPlayer:
		return chosen != uuid.Nil && p == chosen
	}
	return false
}

// HandSizeGrant is a HandSizeStatic as a PlayerStatic stores it (ADR
// 0113's amendment of 2026-10-08, #2108): what a resolved spell did to
// a player's maximum hand size, with the CR 613.7b timestamp of when it
// did it. Plain data, so the snapshot carries it. The duration is the
// PlayerStatic's own. Active is the presence bit: Kind's zero value is
// HandSizeNoMaximum, so the zero grant would otherwise be a real one.
type HandSizeGrant struct {
	Active bool         `json:"active"`
	Kind   HandSizeKind `json:"kind"`
	N      int          `json:"n"`
	// At is the CR 613.7b timestamp, from the clock Player.MaxHandSizeAt
	// and Card.EnteredBattlefieldAt use.
	At int64 `json:"at"`
}

// GrantHandSizeForEffect is "<player>'s maximum hand size is reduced by
// N" / "is N" / "<player> has no maximum hand size" for a duration (CR
// 611.2): Inspired Idea (rest of the game), Enter the Infinite (until
// your next turn). Unlike SetMaxHandSizeForEffect's single grant, any
// number of these live at once, each with its own timestamp and
// duration, so a second Inspired Idea reduces by three again. Caller
// must hold g.mu (write). A Modify by 0 or a Set below 0 is refused,
// the same two declarations Register refuses on a Spec. The zero
// Duration is "until end of turn", the narrowest answer, so a caller
// that forgets gets a short grant and not a permanent one. Build the
// duration with the constructors in duration.go (IndefiniteDuration for
// "for the rest of the game").
func (g *Game) GrantHandSizeForEffect(player uuid.UUID, kind HandSizeKind, n int, label string, source uuid.UUID, d Duration) error {
	if (kind == HandSizeSet && n < 0) || (kind == HandSizeModify && n == 0) {
		return ErrInvalidParam
	}
	p := g.playerByIDLocked(player)
	if p == nil {
		return ErrPlayerNotFound
	}
	p.Statics = append(p.Statics, PlayerStatic{
		HandSize: HandSizeGrant{Active: true, Kind: kind, N: n, At: timeNowUnixNano()},
		Source:   source,
		Label:    label,
		Duration: d,
	})
	return nil
}

// CatalogHandSize returns the maximum-hand-size statics a catalog
// entry declares. A separate slot so game-package tests can stub it
// without importing the effects package; nil hook ⇒ no catalog wired ⇒
// only the player's own grant counts.
var CatalogHandSize func(oracleID string) []HandSizeStatic

// handSizeEntry is one effect in the CR 613.11 fold.
type handSizeEntry struct {
	at int64
	s  HandSizeStatic
}

// EffectiveMaxHandSizeLocked returns the maximum hand size that applies
// to `p` right now (CR 402.2): NoMaxHandSize (-1), or a number from 0
// up. The cleanup discard (CR 514.1, the active player against their
// own maximum) and the player view both read it.
//
// The fold is ADR 0113 §3 decision 2: every effect that applies to `p`,
// sorted by timestamp (stable, so equal timestamps keep gather order:
// the player's grant first, then battlefield order — the layer
// engine's tie-break), folded from seven. Intermediate values are not
// clamped (CR 107.1b: a calculation uses a negative value if it needs
// to), so two Jin-Gitaxias make -7; the result is clamped to zero, so
// the -1 sentinel can never come out of the arithmetic.
//
// Caller must hold g.mu (read or write).
func (g *Game) EffectiveMaxHandSizeLocked(p *Player) int {
	if p == nil {
		return DefaultMaxHandSize
	}
	var entries []handSizeEntry
	if p.MaxHandSize != DefaultMaxHandSize {
		grant := HandSizeStatic{Kind: HandSizeSet, N: p.MaxHandSize}
		if p.MaxHandSize == NoMaxHandSize {
			grant = HandSizeStatic{Kind: HandSizeNoMaximum}
		}
		entries = append(entries, handSizeEntry{at: p.MaxHandSizeAt, s: grant})
	}
	// Granted entries: a resolved spell's change, live for its Duration.
	// The duration is tested here, not left to the sweep, so the answer
	// is right between the moments the sweep runs (castBanForbidsLocked
	// argues the same).
	for _, s := range p.Statics {
		if !s.HandSize.Active || g.durationExpiredLocked(s.Duration, false) {
			continue
		}
		entries = append(entries, handSizeEntry{at: s.HandSize.At, s: HandSizeStatic{Kind: s.HandSize.Kind, N: s.HandSize.N}})
	}
	if CatalogHandSize != nil && g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			// CatalogAbilityKey: a maximum-hand-size clause is a static
			// ability, and a permanent that has lost its abilities
			// gives nothing (CR 613.1f). The empty key is the skip, so
			// a token is walked too (ADR 0083 decision 3).
			key := catalogAbilityKeyOf(c)
			if key == "" {
				continue
			}
			for _, s := range CatalogHandSize(key) {
				reach := c.Controller
				if s.Players == HandSizeAttachedController {
					host := findBattlefieldCard(g, c.AttachedTo.ID)
					if host == nil {
						continue
					}
					reach = host.Controller
					s.Players = HandSizeYou
				}
				if !s.Reaches(reach, c.ChosenPlayer, p.ID) || !s.When.Active(*c) {
					continue
				}
				if s.Dynamic != nil {
					n, ok := s.Dynamic(g, c)
					if !ok {
						continue
					}
					s.N = n
				}
				entries = append(entries, handSizeEntry{at: c.layerTimestamp(), s: s})
			}
		}
	}
	// An emblem's maximum-hand-size statics (Wrenn and Seven's "You have
	// no maximum hand size"), after the battlefield: they function in the
	// command zone (CR 114.3) and the emblem's owner is "you" (CR 114.2).
	// A face-up plane's do too (CR 901.7; The Lux Foundation Library), "you"
	// being the planar controller (CR 901.6).
	if CatalogHandSize != nil {
		g.forEachCommandSourceLocked(func(src *Card) bool {
			key := CatalogKey(*src)
			if key == "" {
				return true
			}
			for _, s := range CatalogHandSize(key) {
				if s.Reaches(src.Controller, src.ChosenPlayer, p.ID) {
					entries = append(entries, handSizeEntry{at: src.layerTimestamp(), s: s})
				}
			}
			return true
		})
	}
	// CR 902.5b (ADR 0232): seven as modified by the hand modifier of
	// p's vanguard, at the vanguard's timestamp (it is put into the
	// command zone before the game begins, so before every other effect).
	if v := vanguardOf(p); v != nil && v.HandModifier != 0 {
		entries = append(entries, handSizeEntry{at: v.layerTimestamp(), s: HandSizeStatic{Kind: HandSizeModify, N: v.HandModifier}})
	}
	if len(entries) == 0 {
		return DefaultMaxHandSize
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].at < entries[j].at })
	return foldHandSize(entries)
}

// foldHandSize is CR 613.11's timestamp-order application, from seven.
func foldHandSize(entries []handSizeEntry) int {
	value, unbounded := DefaultMaxHandSize, false
	for _, e := range entries {
		switch e.s.Kind {
		case HandSizeNoMaximum:
			unbounded = true
		case HandSizeSet:
			value, unbounded = e.s.N, false
		case HandSizeModify:
			if !unbounded {
				value += e.s.N
			}
		}
	}
	if unbounded {
		return NoMaxHandSize
	}
	return max(0, value)
}
