package game

import "github.com/google/uuid"

// land_drops.go — how many lands a player may play this turn, and
// how many they have played (#500).
//
// CR 305.2: "A player can normally play one land during each of
// their turns." Until #500 the engine counted land plays
// (Game.LandsPlayedThisTurn) but refused nothing: the legal-move
// enumerator in internal/legal was the only thing that consulted the
// tally, so a client that did not ask the enumerator — or a player
// hand-sending an action — could play the whole hand as lands.
//
// The owner's decision on #500 is to ENFORCE it: "We are looking to
// get away from the cockatrice style sandbox. That is only supposed
// to be as a fallback method when the engine is not working." The
// gate lives in CastSpell's land branch (mutations.go), which is the
// one place a land is PLAYED; effects that PUT a land onto the
// battlefield (CR 305.4) are not land plays and are untouched.
//
// "One" is not hardcoded. The effective allowance is a sum of three
// sources, each with a distinct job:
//
//   - Player.LandDropsPerTurn — the BASE, DefaultLandDropsPerTurn on
//     a freshly seated player. The sandbox / admin knob, and the
//     field a future set_land_drops action would write.
//   - CatalogAdditionalLandPlays — static abilities of permanents
//     the player controls. Exploration (+1) and Azusa, Lost but
//     Seeking (+2) are this shape, and the reason the hook is
//     DERIVED rather than written into the player: two Explorations
//     have to compose, and one of them leaving must not restore an
//     allowance the other is still granting. Same argument, verbatim,
//     as CatalogHandSize (#338, #2074) — see max_hand_size.go.
//   - Game.ExtraLandDropsThisTurn — one-shot grants that expire with
//     the turn ("you may play an additional land this turn"), written
//     by GrantAdditionalLandPlayForEffect and cleared in
//     onTurnBeganLocked with the other per-turn state.
//
// Catalog cards declare AdditionalLandPlays through the Spec field
// (The Gitrog Monster is one); Exploration and Azusa are one-line
// declarations. All of it is "may": a "can't play lands" effect beats
// every extra drop (CR 101.2) and is asked first, by LandPlayGateLocked
// (land_play_gate.go, ADR 0109 §4), at every place a land is played.

// DefaultLandDropsPerTurn is the land plays a player gets in a normal
// turn (CR 305.2). Raised per player by Player.LandDropsPerTurn, by a
// controlled permanent's AdditionalLandPlays, or for one turn by
// Game.ExtraLandDropsThisTurn.
const DefaultLandDropsPerTurn = 1

// UnlimitedLandPlays is "You may play any number of lands on each of
// your turns" (Fastbond, #6213; CR 305.2: "continuous effects may
// increase this number"), as an AdditionalLandPlays value. Any grant of
// it makes the allowance this number, which no turn can reach, and the
// allowance never sums past it.
const UnlimitedLandPlays = 1 << 20

// CatalogAdditionalLandPlays returns how many EXTRA lands per turn a
// battlefield permanent with the given catalog key lets its
// controller play — 1 for Exploration, 2 for Azusa, 0 (or a nil
// hook) for everything else. Populated at init time by the
// cards/effects package from `effects.Spec.AdditionalLandPlays`.
//
// Player-scoped continuous effect, so it is a derived hook rather
// than a CR 613 layer, for the reasons CatalogHandSize spells
// out: the layer engine models characteristics of objects and "you
// may play an additional land" is not one.
var CatalogAdditionalLandPlays func(oracleID string) int

// ConditionalLandPlays is a permanent's extra land plays that count only
// while its controller controls a second permanent of a creature type:
// Thranduil's Company's "as long as you control another Elf, you may play
// an additional land on each of your turns" is {Plays: 1, Another: "Elf"}.
// Plain data, so the card definition stays snapshot-safe.
type ConditionalLandPlays struct {
	// Plays is how many extra lands per turn; zero means none.
	Plays int
	// Another is the creature type of the OTHER permanent that is needed.
	Another string
	// EachPlayer makes Plays count for EVERY player, not only the
	// permanent's controller, and unconditionally: Rites of Flourishing's
	// "each player may play an additional land on each of their turns".
	// Another is empty with it.
	EachPlayer bool
	// AtCharge, when positive, makes Plays count only while the
	// permanent has that many charge counters (a station card's
	// "3+ | You may play an additional land on each of your turns",
	// CR 721.2a). Another is empty with it.
	AtCharge int
	// AtLevel, when positive, makes Plays count only while the permanent
	// is a Class of at least that level (CR 716.2a): Druid Class's
	// "{2}{G}: Level 2 — You may play an additional land on each of your
	// turns". Another is empty with it.
	AtLevel int
	// PlanarChoice, when set, makes Plays count for each player whose
	// last choice recorded on this face-up planar card is this word
	// (Card.PlanarChoices): Two Streams Facility's "each player who last
	// chose green anchor may play an additional land during each of their
	// turns" (S82 #5473). Read from the face-up planar cards only.
	// Another is empty with it.
	PlanarChoice string
}

// CatalogConditionalLandPlays returns a battlefield permanent's
// ConditionalLandPlays, the zero value for everything else. Populated at
// init time by the cards/effects package from
// `effects.Spec.AdditionalLandPlaysNeedsAnother`, and read beside
// CatalogAdditionalLandPlays by EffectiveLandDropsLocked.
var CatalogConditionalLandPlays func(oracleID string) ConditionalLandPlays

// EffectiveLandDropsLocked returns how many lands p may play in
// total this turn: their base allowance, plus every controlled
// permanent's static grant, plus any one-turn grant. Never negative —
// a nonsense base of -3 reads as zero rather than as a credit against
// the statics.
//
// Caller must hold g.mu (read or write).
func (g *Game) EffectiveLandDropsLocked(p *Player) int {
	if p == nil {
		return 0
	}
	n := p.LandDropsPerTurn
	if CatalogAdditionalLandPlays != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != p.ID {
				// "Each player may play an additional land" counts
				// for every player at the table, not only the
				// permanent's controller.
				if CatalogConditionalLandPlays != nil {
					if key := catalogAbilityKeyOf(c); key != "" {
						if cp := CatalogConditionalLandPlays(key); cp.EachPlayer {
							n += cp.Plays
						}
					}
				}
				continue
			}
			// CatalogAbilityKey, not CatalogKey: "you may play an
			// additional land on each of your turns" is a static
			// ability, and an Exploration that has lost its abilities
			// grants nothing. The empty key — not an empty oracle ID
			// — is the skip, so a TOKEN with a catalog key of its own
			// is walked like any other permanent (ADR 0083 decision 3).
			key := catalogAbilityKeyOf(c)
			if key == "" {
				continue
			}
			n += CatalogAdditionalLandPlays(key)
			if CatalogConditionalLandPlays != nil {
				if cp := CatalogConditionalLandPlays(key); cp.EachPlayer {
					n += cp.Plays
				} else if cp.Plays > 0 && cp.AtCharge > 0 {
					if c.Counters[CounterCharge] >= cp.AtCharge {
						n += cp.Plays
					}
				} else if cp.Plays > 0 && cp.AtLevel > 0 {
					if ClassLevelOf(*c) >= cp.AtLevel {
						n += cp.Plays
					}
				} else if cp.Plays > 0 && g.controlsAnotherSubtypeLocked(p.ID, c.InstanceID, cp.Another) {
					n += cp.Plays
				}
			}
		}
		// A vanguard's (or a conspiracy's) "you may play an additional
		// land on each of your turns" works from the command zone (CR 902.7).
		for _, c := range g.commandZoneRuleSourcesLocked() {
			if c.Controller != p.ID {
				continue
			}
			if key := catalogAbilityKeyOf(c); key != "" {
				n += CatalogAdditionalLandPlays(key)
			}
		}
	}
	n += g.planarChoiceLandPlaysLocked(p.ID)
	// CR 314.4: a face-up scheme's "you may play an additional land on
	// each of your turns" (archenemy_sources_f216.go).
	n += g.schemeLandPlaysLocked(p)
	n += g.ExtraLandDropsThisTurn[p.ID]
	if n < 0 {
		return 0
	}
	// #6213: "any number of lands" is a ceiling, not a count to add to.
	if n > UnlimitedLandPlays {
		return UnlimitedLandPlays
	}
	return n
}

// controlsAnotherSubtypeLocked reports whether player controls a battlefield
// permanent other than `except` that has `subtype` right now (effective
// subtypes, so a changeling is every creature type): the "another Elf" of
// a conditional static.
//
// Caller must hold g.mu.
func (g *Game) controlsAnotherSubtypeLocked(player, except uuid.UUID, subtype string) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == player && c.InstanceID != except && hasSubtype(c, subtype) {
			return true
		}
	}
	return false
}

// LandDropsRemainingLocked returns how many more lands playerID may
// play this turn — the effective allowance minus what they have
// already played, floored at zero. Zero for a player who is not
// seated.
//
// Caller must hold g.mu (read or write).
func (g *Game) LandDropsRemainingLocked(playerID uuid.UUID) int {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return 0
	}
	n := g.EffectiveLandDropsLocked(p) - g.LandsPlayedThisTurnFor(playerID)
	if n < 0 {
		return 0
	}
	return n
}

// LandPlayOpenForEffect reports whether playerID may play a land right
// now: CR 305.1's window (their main phase, the stack empty) and a
// land drop left (CR 305.2) — the two checks CastSpell's land branch
// refuses with. The view reads it for a land a "you may play" grant
// left in exile (#1389). No timing statement reaches it: playing a
// land is a special action, not a cast.
//
// Caller must hold g.mu (read or write).
func (g *Game) LandPlayOpenForEffect(playerID uuid.UUID) bool {
	return g.SorcerySpeedOpenLocked(playerID) && g.LandDropsRemainingLocked(playerID) > 0
}

// LandDropsRemainingFor is LandDropsRemainingLocked for callers
// outside a locked frame — the legal-move enumerator and the
// snapshot view builder both ask it whether to offer a land play.
func (g *Game) LandDropsRemainingFor(playerID uuid.UUID) int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.LandDropsRemainingLocked(playerID)
}

// GrantAdditionalLandPlayForEffect gives playerID n more land plays
// for the REST OF THIS TURN — "you may play an additional land this
// turn" (Explore, Azusa's one-shot cousins, Ancient Greenwarden's
// neighbours). The grant expires at the next turn boundary with the
// rest of the per-turn state; a permanent's standing "on each of your
// turns" grant belongs in the catalog's AdditionalLandPlays instead,
// which is re-derived every turn and needs no expiry.
//
// n <= 0 is a no-op rather than a way to take land plays away: no
// card in the catalog removes one, and a negative grant that outlived
// the effect that made it would be invisible and unexplainable at the
// table.
//
// Caller must hold g.mu (write).
func (g *Game) GrantAdditionalLandPlayForEffect(playerID uuid.UUID, n int) {
	if playerID == uuid.Nil || n <= 0 {
		return
	}
	if g.ExtraLandDropsThisTurn == nil {
		g.ExtraLandDropsThisTurn = make(map[uuid.UUID]int)
	}
	g.ExtraLandDropsThisTurn[playerID] += n
}

// planarChoiceLandPlaysLocked is the extra land plays face-up planar cards
// give `player` for the choice they last made (ConditionalLandPlays'
// PlanarChoice, CR 901.7: a face-up plane's static functions from the
// command zone and affects every player, CR 901.13).
//
// Caller must hold g.mu.
func (g *Game) planarChoiceLandPlaysLocked(player uuid.UUID) int {
	if g.PlanarFaceUp == nil {
		return 0
	}
	n := 0
	for i := range g.PlanarFaceUp.Cards {
		c := &g.PlanarFaceUp.Cards[i]
		key := catalogKeyOf(c)
		if key == "" {
			continue
		}
		// "You may play any number of lands on each of your turns" on a plane
		// (Naya): its controller is the planar controller (CR 901.6).
		if CatalogAdditionalLandPlays != nil && c.Controller == player {
			n += CatalogAdditionalLandPlays(key)
		}
		if CatalogConditionalLandPlays == nil {
			continue
		}
		if cp := CatalogConditionalLandPlays(key); cp.PlanarChoice != "" && PlanarChoiceOf(c, player) == cp.PlanarChoice {
			n += cp.Plays
		}
	}
	return n
}
