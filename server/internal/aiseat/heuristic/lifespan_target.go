package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lifespan_target.go is #9465's Config.TargetsPriceLifespan: an opposing
// permanent with vanishing or fading is worth, as a target, the turns it
// has left.
//
// Ugin, the Ineffable's -3 went at a Deep Forest Hermit with two time
// counters (+7.24) over an Exploration Broodship (+6.55) and an Ulvenwald
// Hydra (+5.21), which stay. The Hermit had one turn of its controller's
// left.
//
// The last counter means different things (the reminder text on Deep Forest
// Hermit and Blastoderm; effects/fading.go):
//
//   - vanishing: "remove a time counter from it. When the last is removed,
//     sacrifice it." With one counter it goes at its controller's next
//     upkeep, so n counters leave n-1 more turns.
//   - fading: "remove a fade counter from it. If you can't, sacrifice it."
//     With none it goes at the next upkeep, so n counters leave n more.
//
// The controller's turn under way counts too while its attack is to come.
// The price is scaled by those turns over lifespanTurns.
//
// The keyword is read off the permanent's own rows, which the server lists
// as they are now: a permanent that lost its abilities (CR 613.1f) has none
// and keeps its price, however many counters are on it. A vanishing
// permanent with no time counter never leaves, since its upkeep trigger asks
// for one.
//
// Three permanents keep their price whatever their counters say: one in
// combat with the bot, one whose controller's next attack kills the bot with
// it there, and an untapped creature that is all that stops the bot's attack
// this turn from killing its controller.
//
// Not read: a card that puts counters back on itself (Soultether Golem,
// Lavacore Elemental) or a proliferate may stay longer than its counters say.

// lifespanTurns is how many more of its controller's turns a permanent has
// to have for its price as a target to be a lasting permanent's.
const lifespanTurns = 4

// The catalog names of vanishing's and fading's rows, never renamed
// (effects.Cmdr2B17VanishingTriggers, effects.FadingUpkeep). fading's is
// fadingUpkeepLabel.
const (
	vanishingUpkeepLabel = "Vanishing — remove a time counter"
	vanishingLastLabel   = "Vanishing — sacrifice it (last time counter removed)"
)

// lifespanShare is the share of its price opposing permanent c keeps as a
// target, in [0, 1]; 1 for one that vanishing or fading does not take.
func (st *state) lifespanShare(cfg Config, c *protocol.CardView) float64 {
	if !cfg.TargetsPriceLifespan || c == nil {
		return 1
	}
	turns, ok := st.turnsLeft(c)
	if !ok || turns >= lifespanTurns || st.inCombatWithMe(c.InstanceID) ||
		(turns > 0 && st.nextAttackKillsWith(c)) || st.lastBlockerOfKill(c) {
		return 1
	}
	return float64(turns) / lifespanTurns
}

// turnsLeft is how many of its controller's attacks c is still there for,
// the turn under way included while its attack is to come. ok is false when
// neither keyword takes it away.
func (st *state) turnsLeft(c *protocol.CardView) (turns int, ok bool) {
	vanishing, fading := hasRowNamed(c, vanishingLastLabel), hasRowNamed(c, fadingUpkeepLabel)
	if !vanishing && !fading {
		return 0, false
	}
	// Upkeeps it survives, by whichever keyword takes it first.
	survives := -1
	if fading {
		survives = c.Counters["fade"]
		if st.ownTriggerWaits(c, fadingUpkeepLabel) {
			if survives == 0 {
				return 0, true
			}
			survives--
		}
	}
	if vanishing {
		n := c.Counters["time"]
		if n > 0 && st.ownTriggerWaits(c, vanishingUpkeepLabel) {
			n--
			if n == 0 {
				return 0, true
			}
		}
		switch {
		case n > 0 && (survives < 0 || n-1 < survives):
			survives = n - 1
		case n <= 0 && st.ownTriggerWaits(c, vanishingLastLabel):
			return 0, true
		}
	}
	if survives < 0 {
		return 0, false
	}
	if st.sideAttackToCome(c) {
		survives++
	}
	return survives, true
}

// hasRowNamed reports whether c has the triggered row named label now.
func hasRowNamed(c *protocol.CardView, label string) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Label == label {
			return true
		}
	}
	return false
}

// ownTriggerWaits reports whether c's own trigger named label is on the
// stack.
func (st *state) ownTriggerWaits(c *protocol.CardView, label string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind == "triggered" && it.SourceCardID == c.InstanceID && it.Label == label {
			return true
		}
	}
	return false
}

// sideAttackToCome reports whether it is c's side's turn with its attackers not
// yet declared, and c, if a creature, able to be one.
func (st *state) sideAttackToCome(c *protocol.CardView) bool {
	i := st.view.Turn.ActiveSeat
	if i < 0 || i >= len(st.view.Seats) {
		return false
	}
	if active := st.view.Seats[i].ID; active != c.Controller && !st.shareTeam(active, c.Controller) {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return !isCreature(c) || (!c.Tapped && !c.SummoningSick)
	}
	return false
}

// nextAttackKillsWith reports whether an attack by every creature of c's
// side reaches the bot's life through its untapped creatures, c giving it
// power of its own or an anthem's.
func (st *state) nextAttackKillsWith(c *protocol.CardView) bool {
	if !isCreature(c) || (combatPower(c) <= 0 && len(c.Anthems) == 0) || st.myLife() <= 0 {
		return false
	}
	var swing []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if o := &st.view.Battlefield.Cards[i]; isCreature(o) && (o.Controller == c.Controller || st.shareTeam(o.Controller, c.Controller)) {
			swing = append(swing, o)
		}
	}
	return crackBackPower(st, swing, defenderBlockers(st, st.me)) >= st.myLife()
}

// lastBlockerOfKill reports whether the bot's attack this turn kills c's
// controller without c to block, and not with it.
func (st *state) lastBlockerOfKill(c *protocol.CardView) bool {
	def := st.evals[c.Controller]
	if !st.myTurn || def == nil || def.Life <= 0 || !isCreature(c) || c.Tapped {
		return false
	}
	joining := st.step == "upkeep" || st.step == "draw" || st.step == "precombat_main" || st.step == "begin_combat"
	if !joining && st.step != "declare_attackers" {
		return false
	}
	var swing []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		o := &st.view.Battlefield.Cards[i]
		if !isCreature(o) || (o.Controller != st.me && !st.shareTeam(o.Controller, st.me)) {
			continue
		}
		if o.AttackingTarget == def.ID || (joining && o.AttackingTarget == "" && !o.Tapped && !o.SummoningSick &&
			!hasKeyword(o, "defender") && !hasRestriction(o, "cant_attack")) {
			swing = append(swing, o)
		}
	}
	blockers := defenderBlockers(st, def.ID)
	var without []*protocol.CardView
	for _, b := range blockers {
		if b.InstanceID != c.InstanceID {
			without = append(without, b)
		}
	}
	return unblockedPower(st, def.ID, swing, without) >= def.Life && unblockedPower(st, def.ID, swing, blockers) < def.Life
}
