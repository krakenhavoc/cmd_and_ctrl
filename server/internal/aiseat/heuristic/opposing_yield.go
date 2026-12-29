package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// opposing_yield.go is Config.PriceOpposingYield (#6719): an opposing
// engine is priced, as a removal target, with what it will yield its
// controller.
//
// engineYieldValue (engine_yield.go, #6595) prices what a firing row
// (ADR 0241's `fires`) yields over the next engineTurns turns, but only
// when the bot casts its own engine. An opponent's engine as a removal
// target was priced as its body: Smothering Tithe and Rhystic Study as
// any utility permanent, Sheoldred, the Apocalypse as a 4/5. round 11's
// data20 found the same gap from the other side: Cankerbloom's "destroy
// target enchantment" at an opponent's drain engine scored +0.05 in
// about 15 windows, under Proliferate and passing.
//
// With the switch on, cardTargetValue adds, for each triggered row of an
// opposing permanent that declares how often it fires, what one firing
// does (firingValue, in landfall.go's units) times the firings expected
// over the same window, counted from the controller's side and without
// reading anyone's hand:
//
//   - your_upkeep: once a turn;
//   - opponent_draw: once a turn for each live opponent of its
//     controller;
//   - creature_enters: engineCreatureCastsPerTurn a turn;
//   - combat_damage_to_player and you_attack: on engineCombatShare of
//     the turns, when its controller has a creature to attack with.
//
// Config.OpposingEntryCounters (#6699) counts beside them the +1/+1
// counters a permanent gives each creature its controller casts
// (creature_entry_counters), one creature a turn. Without it Grumgully,
// the Generous was a 3/3 and a free Incinerate went at a 2/1
// (judged-a227a22f-655-s1).
//
// The rows that fire in combat on a creature's own attack (self_attacks,
// creature_attacks, player_attacks, saddled_attacks, your_combat) are
// read into the attack the bot expects (crack_back.go, attack_pings.go,
// attack_punisher.go), a death trigger (self_dies) is what killing the
// source gives its controller, and a life_gain row needs the controller's
// life gain counted; none is added here. The sum is weighed by
// opposingYieldShare: removal now denies the yield only until the bot
// could have answered the engine some other way, and the controller
// spends some of it on cards the bot sees anyway.

// opposingYieldShare is the share of an opposing engine's expected
// yield that removing it is worth.
const opposingYieldShare = 0.5

// opposingYield is what removing opposing permanent c denies through
// its declared firing rows. Zero for the bot's own permanents, with the
// switch off, and for a permanent that declares none.
func (st *state) opposingYield(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceOpposingYield || c == nil || c.Controller == st.me {
		return 0
	}
	return st.yieldFor(cfg, c, c.Controller)
}

// yieldFor is what permanent c's declared firing rows will yield seat,
// its controller, over engineTurns turns, times opposingYieldShare. The
// firings are counted from seat's side, so it prices an opponent's engine
// and the bot's own (counterThreatOf, #7204) alike.
func (st *state) yieldFor(cfg Config, c *protocol.CardView, seat string) float64 {
	if c == nil || c.Unimplemented || st.view == nil {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil {
			continue
		}
		if pp.Fires == "" {
			// #7211 (opposing_payoffs.go): Purphoros's and Guttersnipe's
			// payoffs, which say what they pay but not how often.
			v += st.opposingPayoffYield(cfg, pp)
			continue
		}
		if pp.Fires == "you_cast" {
			// #10033 (opposing_cast_engines.go): Third Path Iconoclast.
			v += st.opposingCastYield(cfg, pp, seat)
			continue
		}
		once := st.firingValue(cfg, pp)
		if pp.PerOpponent {
			once *= float64(st.liveOpponentsOf(seat))
		}
		if pp.Fires == "creature_enters" && pp.DrawsAtPower > 0 {
			// #6719 (draw_engines.go): Elemental Bond's big-creature draw.
			once += st.opposingDrawsAtPower(cfg, pp)
		}
		// #7725 (block_halvers.go): a hit that halves a life total.
		halving := st.halvingFiring(cfg, pp, seat)
		if once+halving <= 0 || pp.DrawerAnyPlayer { // #6610: its controller pays too
			continue
		}
		switch pp.Fires {
		case "your_upkeep":
			v += once * engineTurns
		case "your_first_main":
			// #7654 (first_main_rows.go).
			v += st.firstMainYield(cfg, pp, once, seat)
		case "opponent_draw":
			v += once * float64(st.liveOpponentsOf(seat)*engineTurns)
		case "creature_enters":
			v += once * float64(engineCreatureCastsPerTurn*engineTurns)
		case "opponent_cast":
			// #6719 (draw_engines.go): Rhystic Study.
			v += st.opponentCastYield(cfg, once, st.liveOpponentsOf(seat))
		case "combat_damage_to_player", "you_attack", "you_attack_player":
			if conditionalAttackRow(pp) && !st.conditionalRowReady(cfg, pp, seat, c) {
				continue
			}
			once += halving
			if once > 0 && (isCreature(c) || st.seatControlsCreature(seat)) {
				v += once * engineTurns * engineCombatShare
			}
		}
	}
	if cfg.OpposingEntryCounters && c.Purpose != nil && c.Purpose.CreatureEntryCounters > 0 {
		// #6699: Grumgully's counter on each creature its controller casts,
		// as the bot's own is priced (engineYieldValue).
		v += float64(c.Purpose.CreatureEntryCounters*engineCreatureCastsPerTurn*engineTurns) * (st.w.Power + st.w.Toughness)
	}
	// #10033 (opposing_cast_engines.go): Veyran's extra firings.
	v += st.doublerYield(cfg, c, seat)
	return v * opposingYieldShare
}

// liveOpponentsOf counts the seats still in the game other than seat.
func (st *state) liveOpponentsOf(seat string) int {
	n := 0
	for id, e := range st.evals {
		if id != seat && !st.sameTeam(id, seat) && e != nil && !e.Eliminated {
			n++
		}
	}
	return n
}

// seatControlsCreature reports whether seat controls a creature.
func (st *state) seatControlsCreature(seat string) bool {
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == seat && isCreature(c) {
			return true
		}
	}
	return false
}
