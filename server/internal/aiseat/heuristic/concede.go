package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// concede.go implements aiseat.Conceder.
//
// This is the one heuristic in the package tuned by feeling rather
// than by arithmetic, and it is tuned CONSERVATIVE on purpose. The
// S31 issue says so outright ("default conservative so humans get the
// finish"), and it is the right call twice over: a bot that scoops
// the moment it falls behind robs a human of the win they were
// playing for, and in Commander a seat at 2 life with a board is
// routinely not dead. The cost of conceding a turn too late is that
// the table waits thirty seconds. The cost of conceding a turn too
// early is that somebody's game got taken away from them.
//
// So every one of these has to hold, on three consecutive turns (each
// turn judged at the bot's first decision in it, ConcedeReadsTurnStart):
//
//   - at or below ConcedeLife (3 by default)
//   - nothing in hand — no upswing left to draw into a hand full of
//     answers, because there is no hand
//   - no creatures on the battlefield
//   - at least one opponent with creatures, i.e. somebody who can
//     actually finish it
//
// A bot at 2 life holding a fog and a wrath does not concede. A bot
// at 2 life with a 5/5 does not concede. A bot at 2 life with nothing
// at all, three turns running, while an opponent has a board, has
// lost, and pretending otherwise wastes everybody's evening.
//
// And no teammate may still be in the game who would lose with it
// (Config.ConcedeSparesTeammate, #9441): a Two-Headed Giant team leaves
// together, so a bot with nothing left plays on for one that has a board.
//
// Life is not the only way to be one hit from losing. With
// Config.ConcedeOtherClocks (#9306) the first condition also holds, at
// any life total, for a bot whose next hit loses to poison or to
// commander damage. "Can finish it" is then about that kind of damage,
// one creature an opponent controls and one unblocked hit of it
// (finishesByPoison, finishesByCommander):
//
//   - poison: infect or toxic that takes the bot to the poison limit;
//   - commander damage: a commander that has already hit the bot, and
//     whose next hit takes its own total to the table's setting. Whose
//     commander it is doesn't matter, only who controls it now.
//
// It has to be able to attack the bot (canComeAt). A creature that is only
// tapped or summoning sick attacks next turn, so it counts; a defender,
// one that can't attack or won't untap, and one kept off the bot by a tax,
// a goad or a direction rule don't. Double strike is one hit here, and two
// creatures that need each other are not counted: both play on.
//
// A bot at 40 life is otherwise healthy, so these two ask for more than
// the life rule does (nothingLeftToPlay, and a turn of its own):
//
//   - nothing on its battlefield but lands and artifacts that only make
//     mana. A planeswalker, a Vehicle, a creature land or a Propaganda
//     may still hold off the one creature that matters;
//   - no commander it could cast with one more mana, and no spell or
//     ability on offer;
//   - one of its own turns since the threat came, past the draw. Three
//     turns are three players' turns, which at a table of four can all
//     be the opponents'.
//
// What the view does not say, this can't read: "players can't get
// counters" (Solemnity) from an opponent's side is not on the wire.

// ShouldConcede reports whether the position has been hopeless for
// long enough to scoop. It satisfies aiseat.Conceder; a runner that
// does not know about the interface simply never calls it, and the
// policy plays on.
func (p *Policy) ShouldConcede(in aiseat.Input) bool {
	if !p.cfg.Concede {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	// #9302: one judgement a turn, made at the bot's first decision
	// in it. The card it draws for the turn is a card in hand until it
	// is played, and judging every decision let that card reset the
	// count: heads-up, every other turn is the bot's own, so three
	// hopeless turns in a row never came. A turn that starts hopeless
	// counts, and a turn that starts with hope resets the count, as
	// before; what the bot draws into shows at the next turn's start.
	if p.cfg.ConcedeReadsTurnStart {
		if in.View.Turn.Seq == p.judgedTurn {
			return p.hopelessTurns >= p.cfg.ConcedeTurns
		}
		p.judgedTurn = in.View.Turn.Seq
	}
	st := p.newState(in)
	if !p.hopeless(st) {
		p.hopelessTurns, p.hopelessTurn, p.hopelessOwnTurn = 0, 0, false
		return false
	}
	if st.myTurn && pastDraw(st.step) {
		p.hopelessOwnTurn = true
	}
	// One turn counts once, however many decisions it contains.
	if st.turn != p.hopelessTurn {
		p.hopelessTurns++
		p.hopelessTurn = st.turn
	}
	// At a healthy life total the bot has first had a turn of its own.
	return p.hopelessTurns >= p.cfg.ConcedeTurns && (p.hopelessOwnTurn || p.lostOnLife(st))
}

// pastDraw reports whether step comes after the draw step.
func pastDraw(step string) bool {
	return step != "" && step != "untap" && step != "upkeep" && step != "draw"
}

// HopelessTurns is the number of consecutive turns the position has
// been judged lost. Exposed for tests and for the reasoning line a
// future "show bot reasoning" setting will surface.
func (p *Policy) HopelessTurns() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.hopelessTurns
}

// hopeless is the single-turn judgement. Caller holds p.mu.
func (p *Policy) hopeless(st *state) bool {
	me := st.myEval
	if me == nil || me.Eliminated {
		return false
	}
	if len(st.opps) == 0 {
		// Last seat standing is not a position to concede from.
		return false
	}
	if me.Hand > 0 || me.CreatureCount > 0 {
		return false
	}
	// emperor.go (#8523): at an Emperor table an emperor never scoops
	// while its team is still in (CR 809.5b would take its teammates out
	// with it), and only an opponent seated next to the bot can attack
	// it (CR 809.3c).
	if p.cfg.EmperorAware && emperorTable(st.view) && emperorConcedeTakesTeam(st.view, st.me) {
		return false
	}
	if p.cfg.ConcedeSparesTeammate && concedeTakesTeammate(st.view, st.me) {
		return false
	}
	return p.lostOnLife(st) || p.lostOnOtherClock(st)
}

// concedeTakesTeammate reports whether a teammate still in the game would
// lose with the bot if it conceded: at a Two-Headed Giant table a team
// leaves together (CR 810.8b), whatever the teammate still has. An Emperor
// table's rule is emperorConcedeTakesTeam.
func concedeTakesTeammate(v *protocol.GameView, me string) bool {
	mi := seatIndex(v, me)
	if mi < 0 || v.Seats[mi].Team == 0 || emperorTable(v) {
		return false
	}
	for i := range v.Seats {
		if s := &v.Seats[i]; i != mi && s.Team == v.Seats[mi].Team && !s.Eliminated {
			return true
		}
	}
	return false
}

// lostOnLife is the life half of hopeless: a life total at the floor and
// an opponent with creatures to finish it.
func (p *Policy) lostOnLife(st *state) bool {
	me := st.myEval
	// ADR 0057 Decision 6: hopeless is judged on life, and a seat
	// behind a "can't lose the game" gate can't be finished on life.
	// Conceding is the one loss its gate can't stop, so a bot at −10
	// behind a Platinum Angel must never be the one to take it.
	if me.Life > p.cfg.ConcedeLife || me.CantLoseLife {
		return false
	}
	emperor := p.cfg.EmperorAware && emperorTable(st.view)
	// Somebody has to be able to finish it.
	for _, o := range st.opps {
		if o.CreatureCount > 0 && (!emperor || seatedNextTo(st.view, st.me, o.ID)) {
			return true
		}
	}
	return false
}

// lostOnOtherClock is hopeless by poison or by commander damage
// (Config.ConcedeOtherClocks): one creature's next hit loses the game, and
// the bot has nothing left that could change it.
func (p *Policy) lostOnOtherClock(st *state) bool {
	if !p.cfg.ConcedeOtherClocks || st.seat == nil {
		return false
	}
	// The concession would be the whole team's, or its emperor's.
	if emperorConcedeTakesTeam(st.view, st.me) || concedeTakesTeammate(st.view, st.me) {
		return false
	}
	return st.oneHitFromLosing() && st.nothingLeftToPlay()
}

// oneHitFromLosing reports whether some creature loses the bot the game by
// poison or commander damage with one unblocked hit, and can attack it.
func (st *state) oneHitFromLosing() bool {
	if st.combatDamagePrevented() {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if (st.finishesByPoison(c) || st.finishesByCommander(c)) && st.canComeAt(c) {
			return true
		}
	}
	return false
}

// finishesByPoison reports whether an unblocked hit of c takes the bot to
// the poison that loses.
func (st *state) finishesByPoison(c *protocol.CardView) bool {
	return !cantLoseTo(st.seat, "poison") && combatPower(c) > 0 && poisonOf(c) > 0 &&
		st.seat.Poison+poisonOf(c) >= st.poisonLimit()
}

// finishesByCommander reports whether c is a commander whose next hit takes
// its total on the bot to the table's limit. It must have hit the bot
// before: a format without commander damage (Oathbreaker) keeps no
// totals. A view without the table's settings names no limit.
func (st *state) finishesByCommander(c *protocol.CardView) bool {
	return st.view.Settings != nil && !cantLoseTo(st.seat, "commander_damage") &&
		st.seat.CommanderDamage[c.InstanceID] > 0 && st.cmdrKills(c)
}

// canComeAt reports whether c is an opponent's creature that can attack the
// bot on its controller's next turn. Anything that might stop it does.
func (st *state) canComeAt(c *protocol.CardView) bool {
	if !isCreature(c) || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") || st.goadedAway(c) {
		return false
	}
	if c.Tapped && (c.NoUntap != nil || c.Counters["stun"] > 0) {
		return false
	}
	if len(c.AttackCost) > 0 {
		return false
	}
	for _, r := range c.AttackTargetRestrictions {
		if r.Player == st.me {
			return false
		}
	}
	opponent := false
	for _, o := range st.opps {
		opponent = opponent || o.ID == c.Controller
	}
	if !opponent || (emperorTable(st.view) && !seatedNextTo(st.view, st.me, c.Controller)) {
		return false
	}
	for _, d := range st.view.AttackDirections {
		if d.Nearest[c.Controller] != st.me {
			return false
		}
	}
	for _, t := range st.view.Turn.AttackTargets {
		if t.ID == st.me && t.TaxLife > 0 {
			return false
		}
	}
	tax, known := st.seatAttackTax(st.me)
	return known && tax == 0
}

// combatDamagePrevented reports whether something in force may keep combat
// damage off the bot: protection the bot has, or a shield or a redirection
// at the table.
func (st *state) combatDamagePrevented() bool {
	if st.myEval.NoDamage || len(st.view.DamageShields) > 0 || len(st.view.DamageRedirections) > 0 {
		return true
	}
	for _, s := range st.view.PlayerShields {
		if s.Player == "" || s.Player == st.me {
			return true
		}
	}
	for _, k := range st.seat.Keywords {
		if strings.HasPrefix(strings.ToLower(k), "protection from") {
			return true
		}
	}
	return false
}

// nothingLeftToPlay reports whether a bot with no hand and no creatures has
// nothing else either: only lands and mana artifacts on the battlefield, no
// commander within one mana of a cast, nothing on the way back, and no
// spell or ability on offer.
func (st *state) nothingLeftToPlay() bool {
	if len(st.seat.Emblems) > 0 || st.seat.Vanguard != nil {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && !onlyMakesMana(c) {
			return false
		}
	}
	for i := range st.view.PhasedOut.Cards {
		if st.view.PhasedOut.Cards[i].Controller == st.me {
			return false
		}
	}
	for i := range st.view.DelayedTriggers {
		if st.view.DelayedTriggers[i].Controller == st.me {
			return false
		}
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if c.IsCommander && manaValue(c.ManaCost, 0)+2*st.seat.CommanderCasts[c.InstanceID] <= st.manaSourcesTotal()+1 {
			return false
		}
	}
	for _, m := range st.landChoices {
		if m.Kind == legal.KindCast || m.Kind == legal.KindActivate || m.Kind == legal.KindSpecialAction {
			return false
		}
	}
	return true
}

// onlyMakesMana reports whether c is a land or an artifact with no ability
// left but its mana: no planeswalker, Vehicle, creature land, tax or
// trigger. A land's "enters tapped" is spent, and is no row of its own.
func onlyMakesMana(c *protocol.CardView) bool {
	if len(c.ActivatedAbilities) > 0 {
		return false
	}
	for i := range c.AbilityRows {
		if !c.AbilityRows[i].Spent {
			return false
		}
	}
	return isLand(c) || (isType(c, "artifact") && len(c.ManaAbilities) > 0)
}
