package botarena

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// pressure.go is Config.Pressure (#8030): a per-seat record of the harm
// the table aims at each seat, and of how each seat ranks in the
// heuristic's two threat reads, turn by turn. It measures; it changes no
// decision. The harm comes off the game's event log once the game is
// over, and the threat reads off the first decision view of each turn,
// scored with today's default weights whichever policy sits where.
//
// The question it answers is whether the three heuristic seats at a
// four-seat table converge on one seat out of proportion to its lead:
// the per-turn rows join "who led" to "who got hit" (pressure_report.go
// sums them).

// PressureTurn is one turn of a game, seen from the whole table.
type PressureTurn struct {
	// Seq is the turn's sequence number (EventTurnBegan's Amount,
	// TurnView.Seq); Round is the table-facing round.
	Seq    int `json:"seq"`
	Round  int `json:"round"`
	Active int `json:"active"`
	// Life is each position's life as the turn's first decision saw it.
	Life []int `json:"life"`
	// TableScore is TableThreat's Score for each position (0 for a seat
	// out of the game), Threat is Weights.Threat, and ThreatLife is the
	// part of Threat that is the life-lost premium (ThreatLifeRev times
	// the life missing).
	TableScore []float64 `json:"table_score"`
	Threat     []float64 `json:"threat"`
	ThreatLife []float64 `json:"threat_life"`
	// TableLeader is the position TableThreat ranks first over the whole
	// table; -1 before any view of the turn was seen.
	TableLeader int `json:"table_leader"`
	// ThreatLeader[p] is the opponent position p's heuristic would call
	// the leader (top of Weights.Threat, p and at a Two-Headed Giant table
	// p's teammate excluded): the seat leaderBoost scales payoffs at and
	// the attack focus starts from.
	ThreatLeader []int `json:"threat_leader"`
	// Attacks[a][d] counts the attackers position a declared at position
	// d this turn (a planeswalker or battle counts for its controller);
	// Damage[s][d] the life position d lost to damage from position s's
	// sources, LifeLoss[s][d] the life it lost to s's sources other than by
	// damage (a drain: the engine's damage path emits no life change);
	// Removed[s][d] d's permanents an effect s controlled destroyed,
	// exiled, bounced or made it sacrifice; Targeted[s][d] the times s's
	// spells and abilities targeted d or a permanent d controlled.
	// RemovedTargeted[s][d] is the part of Removed[s][d] whose permanent
	// a spell or ability of s's had targeted earlier that turn: removal
	// aimed at it, not a sweeper or an edict (#8523).
	Attacks         [][]int `json:"attacks"`
	Damage          [][]int `json:"damage"`
	LifeLoss        [][]int `json:"life_loss"`
	Removed         [][]int `json:"removed"`
	RemovedTargeted [][]int `json:"removed_targeted"`
	Targeted        [][]int `json:"targeted"`
	// Creatures is the creatures each position controlled as the turn's
	// first decision saw them, tapped or not (#10048): the board the
	// round's attackers chose between. Records written before it was
	// added have none.
	Creatures []int `json:"creatures,omitempty"`
}

// PressureReport is one game's Config.Pressure record.
type PressureReport struct {
	Turns []PressureTurn `json:"turns"`
	// Unattributed counts harm events whose source or victim seat could
	// not be named (a token gone before the game ended, a rule), by kind.
	Unattributed int            `json:"unattributed,omitempty"`
	Unnamed      map[string]int `json:"unnamed,omitempty"`
	// AttackReasons counts the attackers declared at each position by the
	// head of the deciding policy's reason (attackReason), and AttackTags
	// by the reason's tags: "focus" (the attack focus's bonus), "threat"
	// (ThreatWeightedAttacks' scale), "runaway leader". A policy that
	// gives no reason (random) counts under "none".
	AttackReasons map[string][]int `json:"attack_reasons,omitempty"`
	AttackTags    map[string][]int `json:"attack_tags,omitempty"`
}

// attackReason is the head of an attack decision's reason: the words
// before its first parenthesised tag, with the heuristic's "attack: "
// prefix and any number cut off it.
func attackReason(r string) string {
	if r == "" {
		return "none"
	}
	r = strings.TrimPrefix(r, "attack: ")
	if i := strings.Index(r, " ("); i >= 0 {
		r = r[:i]
	}
	if i := strings.IndexAny(r, "0123456789"); i >= 0 {
		r = r[:i]
	}
	r = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(r), ",:;-—"))
	if r == "" {
		return "other"
	}
	return r
}

var attackTags = []struct{ key, in string }{
	{"focus", "(focus)"}, {"threat", "(threat ×"}, {"runaway leader", "(runaway leader)"},
	// #7943: Config.SpreadAttacks' discount at a seat hit hard this round.
	{"spread", "(hit this round ×"},
}

// pressureWatch samples the threat reads on the first decision of each
// turn. One per game, shared by every seat's observer slot.
type pressureWatch struct {
	mu    sync.Mutex
	pos   map[string]int
	n     int
	w     heuristic.Weights
	turns map[int]*PressureTurn
	// reasons and tags are PressureReport.AttackReasons / AttackTags.
	reasons, tags map[string][]int
}

func newPressureWatch(seats []uuid.UUID) *pressureWatch {
	pw := &pressureWatch{
		pos: map[string]int{}, n: len(seats), w: heuristic.DefaultWeights(), turns: map[int]*PressureTurn{},
		reasons: map[string][]int{}, tags: map[string][]int{},
	}
	for i, id := range seats {
		pw.pos[id.String()] = i
	}
	return pw
}

func (pw *pressureWatch) turn(seq int) *PressureTurn {
	t := pw.turns[seq]
	if t == nil {
		t = &PressureTurn{
			Seq: seq, Active: -1, TableLeader: -1,
			Life: make([]int, pw.n), TableScore: make([]float64, pw.n),
			Threat: make([]float64, pw.n), ThreatLife: make([]float64, pw.n),
			ThreatLeader: make([]int, pw.n),
			Attacks:      square(pw.n), Damage: square(pw.n), LifeLoss: square(pw.n),
			Removed: square(pw.n), RemovedTargeted: square(pw.n), Targeted: square(pw.n),
		}
		for i := range t.ThreatLeader {
			t.ThreatLeader[i] = -1
		}
		pw.turns[seq] = t
	}
	return t
}

func square(n int) [][]int {
	out := make([][]int, n)
	for i := range out {
		out[i] = make([]int, n)
	}
	return out
}

// Observe implements aiseat.DecisionObserver.
func (pw *pressureWatch) Observe(ev aiseat.DecisionEvent) {
	v := &ev.Input.View
	pw.mu.Lock()
	defer pw.mu.Unlock()
	if m, ok := dispatchedMove(ev); ok && m.Kind == legal.KindAttack {
		pw.noteAttack(m, ev.Reason)
	}
	t := pw.turn(v.Turn.Seq)
	if t.TableLeader >= 0 {
		return
	}
	t.Round = v.Turn.Number
	t.Active = v.Turn.ActiveSeat
	t.Creatures = make([]int, pw.n)
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if p, ok := pw.pos[c.Controller]; ok && strings.Contains(c.TypeLine, "Creature") {
			t.Creatures[p]++
		}
	}
	evals := pw.w.Evaluate(*v)
	table := pw.w.Table.AssessTable(v, evals, "")
	best := -1.0
	team := make([]int, pw.n)
	for i := range v.Seats {
		s := &v.Seats[i]
		p, ok := pw.pos[s.ID]
		if !ok {
			continue
		}
		team[p] = s.Team
		t.Life[p] = s.Life
		e := evals[s.ID]
		if s.Eliminated || e == nil || e.Eliminated {
			t.Threat[p] = -1
			continue
		}
		t.Threat[p] = pw.w.Threat(e)
		t.ThreatLife[p] = pw.w.ThreatLifeRev * float64(max(heuristic.StartingLife-e.Life, 0))
		if st := table.Of(s.ID); st != nil {
			t.TableScore[p] = st.Score
			if t.TableLeader < 0 || st.Score > best {
				t.TableLeader, best = p, st.Score
			}
		}
	}
	if t.TableLeader < 0 {
		t.TableLeader = 0
	}
	for me := 0; me < pw.n; me++ {
		lead := -1
		for o := 0; o < pw.n; o++ {
			if o == me || t.Threat[o] < 0 {
				continue
			}
			// A teammate is no opponent (CR 102.3, ADR 0248 §6), and
			// rankOpponents leaves it out (#8598).
			if team[me] != 0 && team[o] == team[me] {
				continue
			}
			// rankOpponents: highest Threat, the lower seat on a tie.
			if lead < 0 || t.Threat[o] > t.Threat[lead] {
				lead = o
			}
		}
		t.ThreatLeader[me] = lead
	}
}

// noteAttack tallies one declared attacker by its reason and victim.
func (pw *pressureWatch) noteAttack(m legal.Move, reason string) {
	var ap struct {
		Target string `json:"target"`
	}
	if json.Unmarshal(m.Params, &ap) != nil {
		return
	}
	d, ok := pw.pos[ap.Target]
	if !ok {
		return
	}
	bump := func(into map[string][]int, k string) {
		if into[k] == nil {
			into[k] = make([]int, pw.n)
		}
		into[k][d]++
	}
	bump(pw.reasons, attackReason(reason))
	for _, tg := range attackTags {
		if strings.Contains(reason, tg.in) {
			bump(pw.tags, tg.key)
		}
	}
}

// report reads the harm off g's event log and joins it to the samples.
// Call it with the game finished.
func (pw *pressureWatch) report(g *game.Game) *PressureReport {
	pw.mu.Lock()
	defer pw.mu.Unlock()
	rep := &PressureReport{AttackReasons: pw.reasons, AttackTags: pw.tags}
	g.ReadSnapshot(func() {
		owner := map[uuid.UUID]int{}
		seatOf := func(id uuid.UUID) (int, bool) {
			if p, ok := pw.pos[id.String()]; ok {
				return p, true
			}
			p, ok := owner[id]
			return p, ok
		}
		// Who each card belongs to: every card still in a zone, and
		// every card an event names with its actor as it entered, was
		// created or attacked (a token gone by the end was named then).
		// protector[battle] is a battle's protector at the end, the
		// player an attack at it is aimed at (CR 310.8, 506.3). The
		// log names no protector, so a battle gone by then has none.
		protector := map[uuid.UUID]int{}
		for _, z := range []*game.Zone{g.Battlefield, g.Exile} {
			if z == nil {
				continue
			}
			for j := range z.Cards {
				c := &z.Cards[j]
				id := c.Controller
				if id == uuid.Nil {
					id = c.Owner
				}
				if p, ok := pw.pos[id.String()]; ok {
					owner[c.InstanceID] = p
				}
				if p, ok := pw.pos[c.ProtectorPlayerID.String()]; ok && z == g.Battlefield {
					protector[c.InstanceID] = p
				}
			}
		}
		for i, p := range g.Seats {
			for _, z := range []*game.Zone{p.Library, p.Hand, p.Graveyard, p.Command} {
				if z == nil {
					continue
				}
				for j := range z.Cards {
					owner[z.Cards[j].InstanceID] = i
				}
			}
		}
		for _, ev := range g.Events {
			if ev.CardID == uuid.Nil {
				continue
			}
			if _, ok := owner[ev.CardID]; ok {
				continue
			}
			enters := ev.Kind == game.EventZoneMove && ev.NewZone == game.ZoneBattlefield
			if enters || ev.Kind == game.EventTokenCreated || ev.Kind == game.EventAttack {
				if p, ok := pw.pos[ev.Actor.String()]; ok {
					owner[ev.CardID] = p
				}
			}
		}
		seq := 0
		// aimed[card] is the positions whose spells or abilities targeted
		// that permanent this turn.
		aimed := map[uuid.UUID]map[int]bool{}
		// held[card] is the position that controls a permanent whose
		// control changed (a deploy at an Emperor table, CR 804.2; a
		// Mind Control), from the change until it leaves the
		// battlefield: its removal hit that position, not its owner.
		// #9048: so is a permanent's controller from its entry, which
		// the entering zone move names as its actor: Rise of the Dark
		// Realms puts other players' creatures onto the battlefield
		// under its caster's control.
		held := map[uuid.UUID]int{}
		// controllerOf is the position a permanent's harm lands on: its
		// controller while held says so, else its seat or owner.
		controllerOf := func(id uuid.UUID) (int, bool) {
			if p, ok := held[id]; ok {
				return p, true
			}
			return seatOf(id)
		}
		for _, ev := range g.Events {
			if ev.Kind == game.EventTurnBegan {
				seq = ev.Amount
				clear(aimed)
				continue
			}
			var src, dst int
			var ok1, ok2 bool
			switch ev.Kind {
			case game.EventAttack:
				// The attacker's controller declared it (ev.Actor). A
				// planeswalker or battle attacked counts for the player
				// who controlled it then, not its owner (#9913: a Nissa
				// Gonti's player cast from its owner's library was
				// read as the owner's own team attacking it).
				src, ok1 = seatOf(ev.Actor)
				dst, ok2 = controllerOf(ev.Target)
				if p, ok := protector[ev.Target]; ok {
					dst, ok2 = p, true
				}
				// Only a battle the attacker controls is attacked at
				// its controller, and its protector is someone else:
				// one gone by the end is not named.
				if ok2 && dst == src {
					ok2 = false
				}
				if ok1 && ok2 {
					pw.turn(seq).Attacks[src][dst]++
				}
			case game.EventDealDamage:
				dst, ok2 = pw.pos[ev.Target.String()]
				if !ok2 || ev.DamageLifeLoss() == 0 {
					continue
				}
				// #10113: a source whose control changed (Alexios, Deimos
				// of Kosmos changing hands each upkeep; an Emperor
				// deploy) deals its damage for the player controlling
				// it then, not for its owner.
				src, ok1 = controllerOf(ev.Source)
				if !ok1 {
					src, ok1 = seatOf(ev.EffectController)
				}
				if ok1 && src != dst {
					pw.turn(seq).Damage[src][dst] += ev.DamageLifeLoss()
				}
			case game.EventChangeLife:
				dst, ok2 = pw.pos[ev.Target.String()]
				if !ok2 || ev.Amount >= 0 || ev.LifePayment {
					continue
				}
				src, ok1 = controllerOf(ev.Source)
				if !ok1 {
					src, ok1 = seatOf(ev.Actor)
				}
				if ok1 && src != dst {
					pw.turn(seq).LifeLoss[src][dst] -= ev.Amount
				}
			case game.EventControlChanged:
				if p, ok := pw.pos[ev.Actor.String()]; ok && ev.CardID != uuid.Nil {
					held[ev.CardID] = p
				}
				continue
			case game.EventZoneMove:
				dHeld, isHeld := held[ev.CardID]
				if ev.OldZone == game.ZoneBattlefield {
					delete(held, ev.CardID)
				}
				if ev.NewZone == game.ZoneBattlefield && ev.OldZone != game.ZoneBattlefield {
					if p, ok := pw.pos[ev.Actor.String()]; ok && ev.CardID != uuid.Nil {
						held[ev.CardID] = p
					}
				}
				if ev.OldZone != game.ZoneBattlefield || ev.LeaveController == uuid.Nil {
					continue
				}
				switch ev.LeaveCause {
				case game.LeaveCauseDestroy, game.LeaveCauseExile, game.LeaveCauseBounce, game.LeaveCauseSacrifice:
				default:
					continue
				}
				src, ok1 = seatOf(ev.LeaveController)
				dst, ok2 = seatOf(ev.CardID)
				if isHeld {
					dst, ok2 = dHeld, true
				}
				if ok1 && ok2 && src != dst {
					pw.turn(seq).Removed[src][dst]++
					if aimed[ev.CardID][src] {
						pw.turn(seq).RemovedTargeted[src][dst]++
					}
				}
			case game.EventBecomesTarget:
				// #10113: a change of targets another player chose
				// (Deflecting Swat turning an opponent's Terminate on
				// the caster's teammate) is the chooser's aim, not the
				// controller's: TeamFire counts only the bot's own
				// choices.
				src, ok1 = seatOf(ev.Actor)
				if ev.TargetChooser != uuid.Nil {
					src, ok1 = seatOf(ev.TargetChooser)
				}
				dst, ok2 = controllerOf(ev.Target)
				if ok1 && ok2 && src != dst {
					pw.turn(seq).Targeted[src][dst]++
				}
				if ok1 {
					if aimed[ev.Target] == nil {
						aimed[ev.Target] = map[int]bool{}
					}
					aimed[ev.Target][src] = true
				}
			default:
				continue
			}
			if !ok1 || !ok2 {
				rep.Unattributed++
				if rep.Unnamed == nil {
					rep.Unnamed = map[string]int{}
				}
				rep.Unnamed[string(ev.Kind)]++
			}
		}
	})
	seqs := make([]int, 0, len(pw.turns))
	for s := range pw.turns {
		seqs = append(seqs, s)
	}
	slices.Sort(seqs)
	for _, s := range seqs {
		rep.Turns = append(rep.Turns, *pw.turns[s])
	}
	return rep
}
