package game

import (
	"errors"

	"github.com/google/uuid"
)

// emperor.go is the Emperor variant (CR 809, ADR 0250), built on the team
// seam of ADR 0248. The rules, from the pinned text (CR 2026-09-25):
//
//	809.1   two or more teams of three players each.
//	809.2   each team sits together; its emperor sits in the middle and
//	        the other two are generals.
//	809.3a  the range of influence is limited to 2 for emperors and 1
//	        for generals (rule 801).
//	809.3b  Emperor games use the deploy creatures option (rule 804).
//	809.3c  a player can attack only an opponent seated immediately next
//	        to them, a planeswalker that player controls, or a battle
//	        that player protects.
//	809.4   randomly determine which emperor goes first; turn order goes
//	        to the players' left.
//	809.5a  a team wins the game if its emperor wins.
//	809.5b  a team loses the game if its emperor loses.
//	809.7   a team's resources are not shared; teammates may review each
//	        other's hands.
//	801.2   range of influence covers spells, abilities, effects, damage
//	        dealing, attacking, making choices and winning the game.
//	801.2b  a player is always within their own range of influence.
//	801.2c  the players within each range are determined as each turn
//	        begins.
//	801.2d  an object is within range if its controller is; a battle also
//	        if its protector is.
//	801.4   objects and players outside a player's range can't be the
//	        targets of spells or abilities that player controls.
//	804.2   each creature has "{T}: Target teammate gains control of this
//	        creature. Activate only as a sorcery."
//
// ADR 0250 §3 pins which parts of CR 801 are enforced: attacking (801.3
// through 809.3c) and targeting (801.4), then (#8605) activating (801.6,
// MayActivateForEffect), Auras and Equipment (801.8–801.9,
// attachmentWithinInfluenceLocked), "each opponent" (801.10,
// effects.Context.Opponents) and "you win" (801.14, rangedWinLocked), then
// (em3, emperor_reach.go) damage and other effects (801.2, 801.10),
// triggers (801.7) and choices of a player or permanent (801.5a). The
// rest of 801 (keyed effects, card choices, information, draws) is its
// §11 list of later slices.
//
// # Seats
//
// Seats 0–2 are team 1 and seats 3–5 team 2; the middle seat of each, 1
// and 4, is its emperor. Around the table that reads general, EMPEROR,
// general, general, EMPEROR, general, so the two generals of different
// teams sit next to each other on both sides, and each emperor's range of
// 2 reaches the two opposing generals but never the other emperor (CR
// 809.6a's seating). The lobby moves a player between roles by moving
// their seat (SwapSeats), as Two-Headed Giant does.
//
// CR 809.6's larger teams (ADR 0250 §12) keep the same shape: seats go
// to teams in runs of TableSettings.EffectiveEmperorTeamSize, the
// emperor in the middle of each run, and every range is 809.6a's
// minimum number for the seating the game began with (emperorRangeAt).

// EmperorSeats is CR 809.1's default table: two teams of three.
const EmperorSeats = 6

// EmperorTeamSize is the players on one Emperor team by default (CR
// 809.1). CR 809.6 allows larger teams: TableSettings.EmperorTeamSize.
const EmperorTeamSize = 3

// EmperorTeamCount is the default number of Emperor teams (CR 809.1:
// "two or more teams").
const EmperorTeamCount = 2

// The layouts CR 809.6 allows that this server builds (ADR 0250 §12):
// teams of three to five, two or three teams, at most EmperorMaxSeats
// seats in all. A team needs a middle seat and a general on each side
// (CR 809.2), so three is the smallest.
const (
	EmperorMinTeamSize = 3
	EmperorMaxTeamSize = 5
	EmperorMaxTeams    = 3
	EmperorMaxSeats    = 10
)

// EmperorRangeOfInfluence and GeneralRangeOfInfluence are CR 809.3a's,
// for teams of three. Larger teams use CR 809.6a's minimum numbers
// (emperorRangeAt).
const (
	EmperorRangeOfInfluence = 2
	GeneralRangeOfInfluence = 1
)

// SettingEmperorTeamSize and SettingEmperorTeams are the settings keys
// for TableSettings.EmperorTeamSize and EmperorTeams.
const (
	SettingEmperorTeamSize = "emperor_team_size"
	SettingEmperorTeams    = "emperor_teams"
)

// SettingEmperor is the settings key for TableSettings.Emperor.
const SettingEmperor = "emperor"

// DeployCreaturesGrantKey is the bundle every creature has at an Emperor
// table (CR 804.2): "{T}: Target teammate gains control of this creature.
// Activate only as a sorcery." The effects package files it. It is an
// on-disk identity (a stack item names it): never rename it.
const DeployCreaturesGrantKey = "rules/deploy-creatures"

var (
	// ErrEmperorLocked refuses an Emperor change after Start.
	ErrEmperorLocked = errors.New("game: emperor can't change once the game has started")
	// ErrEmperorSeats refuses Start unless every seat of the layout is
	// filled: six for two teams of three (CR 809.1), or the table's
	// larger layout (CR 809.6).
	ErrEmperorSeats = errors.New("game: emperor needs every seat filled: two teams of three, or the table's larger teams")
	// ErrEmperorLayout refuses a team size or team count outside what
	// ADR 0250 §12 builds, or a layout whose seating CR 809.6a refuses.
	ErrEmperorLayout = errors.New("game: emperor teams are three to five players, two or three teams, at most ten seats")
	// ErrEmperorLayoutNotOffered is the lobby's refusal of a layout other
	// than two teams of three (ADR 0250 §12): the board draws at most
	// five opponents, and a table of more than six seats has no ADR 0148
	// weighing yet.
	// ErrEmperorLayoutCasual refuses a layout other than two teams of
	// three at a table that isn't Casual, and turning Casual off under one
	// (the owner's decision of 2026-12-27 on #8523, ADR 0250 §12): the
	// larger tables are offered on Casual tables only.
	ErrEmperorLayoutCasual     = errors.New("game: emperor teams larger than three, or more than two teams, need a Casual table")
	ErrEmperorLayoutNotOffered = errors.New("game: emperor teams larger than three, or more than two teams, are not offered on this server yet")
	// ErrEmperorVariant refuses Emperor with Archenemy or Two-Headed
	// Giant: each seats the table its own way.
	ErrEmperorVariant = errors.New("game: emperor can't be played with archenemy or two-headed giant")
	// ErrEmperorFormat refuses Emperor in a format that seats two.
	ErrEmperorFormat = errors.New("game: emperor needs a multiplayer format")
	// ErrEmperorNotOffered is the lobby's refusal while the option is
	// built in the engine but the board can't yet draw six seats (ADR
	// 0250 §7).
	ErrEmperorNotOffered = errors.New("game: emperor is not offered on this server yet")
)

// EmperorOffered is whether this server lets a table turn the Emperor
// option on (#8523, ADR 0250 §7). It was false until the board could
// draw six seats; #8605 gave the board five opponents' slots and turned
// it on. While false, the lobby's settings route and the in-game
// set_table_settings action refuse the option with ErrEmperorNotOffered,
// and GET /config tells the client not to draw it.
const EmperorOffered = true

// EmperorLayoutOffered is whether this server lets a table pick an
// Emperor layout other than two teams of three (CR 809.6, ADR 0250 §12).
// The engine, the bot and the arena play every layout; while this is
// false the lobby and set_table_settings refuse the others with
// ErrEmperorLayoutNotOffered. #9491 turned it on once the board drew
// seven to nine opponents and ADR 0148 weighed a ten-seat table. The
// owner's decision of 2026-12-27 still holds a larger layout to a Casual
// table (ErrEmperorLayoutCasual), and GET /config reports this switch as
// features.emperor_layout.
const EmperorLayoutOffered = true

// AsksForEmperorLayout reports whether the patch asks for an Emperor
// layout other than the default two teams of three.
func (p SettingsPatch) AsksForEmperorLayout() bool {
	return (p.EmperorTeamSize != nil && *p.EmperorTeamSize != EmperorTeamSize) ||
		(p.EmperorTeams != nil && *p.EmperorTeams != EmperorTeamCount)
}

// TurnsOnEmperor reports whether the patch asks for the option on.
func (p SettingsPatch) TurnsOnEmperor() bool {
	return p.Emperor != nil && *p.Emperor
}

// EffectiveEmperorTeamSize is the players on each Emperor team: the
// stored size, or CR 809.1's three when none is stored.
func (s TableSettings) EffectiveEmperorTeamSize() int {
	if s.EmperorTeamSize <= 0 {
		return EmperorTeamSize
	}
	return s.EmperorTeamSize
}

// EffectiveEmperorTeams is the number of Emperor teams: the stored
// count, or CR 809.1's two when none is stored.
func (s TableSettings) EffectiveEmperorTeams() int {
	if s.EmperorTeams <= 0 {
		return EmperorTeamCount
	}
	return s.EmperorTeams
}

// EmperorSeatCount is how many seats an Emperor table has: its team size
// times its team count (CR 809.1, 809.6).
func (s TableSettings) EmperorSeatCount() int {
	return s.EffectiveEmperorTeamSize() * s.EffectiveEmperorTeams()
}

// validEmperorLayout reports whether a team size and count is one ADR
// 0250 §12 builds.
func validEmperorLayout(size, teams int) bool {
	return size >= EmperorMinTeamSize && size <= EmperorMaxTeamSize &&
		teams >= 2 && teams <= EmperorMaxTeams && size*teams <= EmperorMaxSeats
}

// emperorTeamOfSeat is the team a seat is on at an Emperor table: seats
// are dealt to teams in runs of the team size (CR 809.2: each team sits
// together).
func (s TableSettings) emperorTeamOfSeat(seat int) int {
	return seat/s.EffectiveEmperorTeamSize() + 1
}

// emperorSeat reports whether a seat is its team's emperor's: the middle
// seat of its run (CR 809.2), or for an even team the one just left of
// the middle. For teams of three that is the second seat, as before.
func (s TableSettings) emperorSeat(seat int) bool {
	k := s.EffectiveEmperorTeamSize()
	return seat%k == (k-1)/2
}

// emperorRangeAt is CR 809.6a's range of influence for `seat` at a table
// of these settings, counted over the whole table as it begins the game:
// for a general, the least number of seats that reaches one general of
// another team; for an emperor, the least that reaches two. For teams of
// three this is CR 809.3a's 1 and 2.
func (s TableSettings) emperorRangeAt(seat int) int {
	n := s.EmperorSeatCount()
	if seat < 0 || seat >= n {
		return 0
	}
	need := 1
	if s.emperorSeat(seat) {
		need = 2
	}
	me := s.emperorTeamOfSeat(seat)
	for r := 1; r <= n/2; r++ {
		found := 0
		for o := 0; o < n; o++ {
			if s.emperorTeamOfSeat(o) == me || s.emperorSeat(o) {
				continue
			}
			if ringDistance(seat, o, n) <= r {
				found++
			}
		}
		if found >= need {
			return r
		}
	}
	return n / 2
}

// emperorSeatingOK is CR 809.6a's last sentence: no emperor begins the
// game within the range of influence of another emperor.
func (s TableSettings) emperorSeatingOK() bool {
	n := s.EmperorSeatCount()
	for a := 0; a < n; a++ {
		if !s.emperorSeat(a) {
			continue
		}
		r := s.emperorRangeAt(a)
		for b := 0; b < n; b++ {
			if b != a && s.emperorSeat(b) && ringDistance(a, b, n) <= r {
				return false
			}
		}
	}
	return true
}

// ringDistance is how many seats apart a and b sit around a table of n,
// the shorter way round.
func ringDistance(a, b, n int) int {
	d := a - b
	if d < 0 {
		d = -d
	}
	return min(d, n-d)
}

// emperorInPlayLocked reports whether this is an Emperor game under way:
// the option is on and Start has seated the teams.
//
// Caller must hold g.mu.
func (g *Game) emperorInPlayLocked() bool {
	return g.Settings.Emperor && g.State != StateLobby
}

// EmperorInPlay reports whether this is an Emperor game under way. Caller
// must hold g.mu (read or write).
func (g *Game) EmperorInPlay() bool { return g.emperorInPlayLocked() }

// IsEmperorLocked reports whether p is an emperor (CR 809.2).
//
// Caller must hold g.mu.
func (g *Game) IsEmperorLocked(p *Player) bool {
	return p != nil && p.Team != 0 && g.emperorInPlayLocked() && g.Settings.emperorSeat(p.Seat)
}

// RangeOfInfluenceLocked is p's range of influence in seats (CR 809.3a,
// and for larger teams 809.6a), or 0 for no limit (every table but
// Emperor). It is fixed by the seating the game began with: a player
// leaving shortens distances (CR 801.2c), never the range itself.
//
// Caller must hold g.mu.
func (g *Game) RangeOfInfluenceLocked(p *Player) int {
	if p == nil || !g.emperorInPlayLocked() {
		return 0
	}
	if r := g.Settings.emperorRangeAt(p.Seat); r > 0 {
		return r
	}
	if g.IsEmperorLocked(p) {
		return EmperorRangeOfInfluence
	}
	return GeneralRangeOfInfluence
}

// checkEmperorStartLocked is the Start check: every seat of the layout
// filled (CR 809.1, 809.6), a seating CR 809.6a allows, and not with
// another variant that seats the table.
//
// Caller must hold g.mu.
func (g *Game) checkEmperorStartLocked() error {
	if !g.Settings.Emperor {
		return nil
	}
	if g.Settings.Archenemy != 0 || g.Settings.TwoHeadedGiant {
		return ErrEmperorVariant
	}
	n := 0
	for _, p := range g.Seats {
		if p != nil {
			n++
		}
	}
	if !validEmperorLayout(g.Settings.EffectiveEmperorTeamSize(), g.Settings.EffectiveEmperorTeams()) || !g.Settings.emperorSeatingOK() {
		return ErrEmperorLayout
	}
	if want := g.Settings.EmperorSeatCount(); n != want || len(g.Seats) != want {
		return ErrEmperorSeats
	}
	return nil
}

// emperorStartingSeatLocked is the seat that takes the first turn when
// the opening roll picks `seat` at an Emperor table: that seat's team's
// emperor (CR 809.4). -1 at any other table.
//
// Caller must hold g.mu.
func (g *Game) emperorStartingSeatLocked(seat int) int {
	n := g.Settings.EmperorSeatCount()
	if !g.Settings.Emperor || seat < 0 || seat >= len(g.Seats) || len(g.Seats) != n {
		return -1
	}
	k := g.Settings.EffectiveEmperorTeamSize()
	return (seat/k)*k + (k-1)/2
}

// noteInfluenceSeatsLocked records who is in the game as a turn begins
// (CR 801.2c): distances are counted around these seats until the next
// turn begins, so a general who leaves mid-turn still stands between
// their emperor and the next player until then. A no-op at any table but
// Emperor.
//
// Caller must hold g.mu.
func (g *Game) noteInfluenceSeatsLocked() {
	if !g.emperorInPlayLocked() {
		g.InfluenceSeats = 0
		return
	}
	var s SeatSet
	for i, p := range g.Seats {
		if p != nil && !p.Eliminated {
			s = s.With(i)
		}
	}
	if s != g.InfluenceSeats {
		// A static ability's reach reads the ring (CR 801.10, #9146),
		// so a cached layer pass is stale once it changes.
		g.layerVersion.Add(1)
	}
	g.InfluenceSeats = s
}

// influenceRingLocked is the seats distances are counted around: those in
// the game as this turn began (CR 801.2c), or, before any turn has
// recorded them, those in the game now.
//
// Caller must hold g.mu.
func (g *Game) influenceRingLocked() []int {
	var ring []int
	for i, p := range g.Seats {
		if p == nil {
			continue
		}
		if g.InfluenceSeats != 0 {
			if g.InfluenceSeats.Has(i) {
				ring = append(ring, i)
			}
		} else if !p.Eliminated {
			ring = append(ring, i)
		}
	}
	return ring
}

// seatDistanceLocked is how many seats apart a and b sit around the ring
// (CR 801.2: "measured in player seats"), the shorter way round. A seat
// not on the ring is out of everyone's reach (-1).
//
// Caller must hold g.mu.
func (g *Game) seatDistanceLocked(a, b int) int {
	if a == b {
		return 0
	}
	ring := g.influenceRingLocked()
	ia, ib := -1, -1
	for k, s := range ring {
		if s == a {
			ia = k
		}
		if s == b {
			ib = k
		}
	}
	if ia < 0 || ib < 0 {
		return -1
	}
	d := ia - ib
	if d < 0 {
		d = -d
	}
	return min(d, len(ring)-d)
}

// WithinInfluenceLocked reports whether player `who` is within the range
// of influence of player `of` (CR 801.2, 801.2b). Always true at a table
// without limited ranges, and for an unknown player: the gate only ever
// refuses what the rules refuse.
//
// Caller must hold g.mu.
func (g *Game) WithinInfluenceLocked(of, who uuid.UUID) bool {
	if of == who || !g.emperorInPlayLocked() {
		return true
	}
	po, pw := g.playerByIDLocked(of), g.playerByIDLocked(who)
	if po == nil || pw == nil {
		return true
	}
	d := g.seatDistanceLocked(po.Seat, pw.Seat)
	return d >= 0 && d <= g.RangeOfInfluenceLocked(po)
}

// InRangeIDsLocked lists, in seat order, the other players within p's
// range of influence (CR 801.2), for the view (#8605). Nil at a table
// without limited ranges.
//
// Caller must hold g.mu.
func (g *Game) InRangeIDsLocked(p *Player) []string {
	if p == nil || g.RangeOfInfluenceLocked(p) == 0 {
		return nil
	}
	var out []string
	for _, o := range g.Seats {
		if o != nil && o.ID != p.ID && g.WithinInfluenceLocked(p.ID, o.ID) {
			out = append(out, o.ID.String())
		}
	}
	return out
}

// AttackNeighbourIDsLocked lists, in seat order, the opponents p may
// attack at an Emperor table (CR 809.3c), for the view (#8605). Nil at
// any other table, where every opponent may be attacked.
//
// Caller must hold g.mu.
func (g *Game) AttackNeighbourIDsLocked(p *Player) []string {
	if p == nil || !g.emperorInPlayLocked() || p.Team == 0 {
		return nil
	}
	var out []string
	for _, o := range g.Seats {
		if o != nil && o.ID != p.ID && !o.Eliminated && g.mayAttackPlayerLocked(p.ID, o.ID) {
			out = append(out, o.ID.String())
		}
	}
	return out
}

// objectWithinInfluenceLocked reports whether object c in `zone` is
// within the range of influence of player `of` (CR 801.2d): its
// controller is, or, for a battle, its protector is. A card in no
// player's control (a hand, a graveyard, exile) is placed with its owner.
//
// Caller must hold g.mu.
func (g *Game) objectWithinInfluenceLocked(of uuid.UUID, c *Card, zone ZoneKind) bool {
	if c == nil || !g.emperorInPlayLocked() {
		return true
	}
	holder := c.Owner
	if (zone == ZoneBattlefield || zone == ZoneStack) && c.Controller != uuid.Nil {
		holder = c.Controller
	}
	if g.WithinInfluenceLocked(of, holder) {
		return true
	}
	return zone == ZoneBattlefield && c.ProtectorPlayerID != uuid.Nil && g.WithinInfluenceLocked(of, c.ProtectorPlayerID)
}

// mayAttackPlayerLocked is the variant half of whether attacker's
// controller may attack player `defender`: never a teammate (CR 102.3,
// 805.10a), and at an Emperor table only an opponent seated immediately
// next to them (CR 809.3c, which is narrower than 801.3's range).
//
// Caller must hold g.mu.
func (g *Game) mayAttackPlayerLocked(attackerController, defender uuid.UUID) bool {
	if defender == attackerController || g.AreTeammates(attackerController, defender) {
		return false
	}
	if !g.emperorInPlayLocked() {
		return true
	}
	pa, pd := g.playerByIDLocked(attackerController), g.playerByIDLocked(defender)
	if pa == nil || pd == nil {
		return true
	}
	return g.seatDistanceLocked(pa.Seat, pd.Seat) == 1
}

// deployGrantEffect is CR 804.2 as a layer-6 continuous effect: every
// creature on the battlefield has the deploy ability while an Emperor
// game is under way. The rules give it, so it has no source object; its
// timestamp is the game's first (it has applied since the game began).
type deployGrantEffect struct{}

func (deployGrantEffect) Layer() (Layer, SubLayer) { return Layer6Ability, 0 }
func (deployGrantEffect) Timestamp() int64         { return 0 }
func (deployGrantEffect) AppliesTo(target *Card, g *Game) bool {
	return target != nil && g.emperorInPlayLocked() && target.IsCreature()
}
func (deployGrantEffect) Apply(c *Characteristic, _ *Card, _ *Game) {
	c.GrantAbility(DeployCreaturesGrantKey, uuid.Nil, uuid.Nil)
}
func (deployGrantEffect) RemovesAbilities() bool      { return false }
func (deployGrantEffect) ContinuesAfterRemoval() bool { return false }

// deployContinuousEffectsLocked is the layer pass's source list for CR
// 804.2: one effect at an Emperor game, none anywhere else.
//
// Caller must hold g.mu.
func (g *Game) deployContinuousEffectsLocked() []ContinuousEffect {
	if !g.emperorInPlayLocked() {
		return nil
	}
	return []ContinuousEffect{deployGrantEffect{}}
}
