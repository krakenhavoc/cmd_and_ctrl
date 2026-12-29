package heuristic

// punisher_kill_hold.go is Config.ReleasePunisherKill (#10146): instant
// removal whose pick is an opposing attack-count punisher that kills the
// bot is not held for an opponent's turn.
//
// Held removal (hold_removal.go) waits for an opponent's turn, and holdUp
// (holdup.go) keeps its mana open at holdRemovalShare of the cast, since
// spending the mana loses only this round's chance to cast it. Neither
// holds when the pick's trigger kills the bot as an opponent's attackers
// are declared: removal then, in the declare attackers step, is too late
// (the trigger resolves anyway), and spending the mana loses the game. In
// judged139's seed 13910301
// (round 9) jund-landfall was on 6 life beside two Aurelia, the Law Above
// (boros-voltron's and a Sakashima's Student copy), each dealing 3 damage
// to each of its controller's opponents when any player attacks with five
// or more creatures. orzhov-aristocrats had four Spirits and Elenda. The
// bot held Beast Within at Aurelia (+6.90), then cast Tireless Provisioner
// (+3.27) with its last three mana. Half of 6.90 lost to 3.27 and the
// hold's margin. The Spirits and Elenda attacked, both Aurelias triggered
// as attackers were declared, and the bot was eliminated. With only the
// hold's mana kept (a first version of this fix), the bot held Beast
// Within through that seat's beginning of combat and cast it after the
// triggers.
//
// The rows are declared (Fires "player_attacks", AttackersAtLeast,
// DamageEachOpponent), and attack_punisher.go (#6922) reads them for the
// bot's own attacks. Here they are read for an opponent's next attack:
// each opponent that controls at least a row's threshold of creatures can
// set the row off, and the rows any one of them sets off together are the
// damage the bot takes before blocks. When that reaches the bot's life,
// and without the pick's rows it doesn't, the pick is what kills the bot,
// and removal at it is cast at the first chance, as a lethal token engine's
// (token_engine_lethal.go) and a seen drain's (seen_drain_lethal.go) is.

// punisherKillPick reports whether removing opposing permanent pick takes
// the bot out of reach of a lethal attack-count trigger: what one opponent's
// attack sets off reaches the bot's life, and without pick's rows it does
// not.
func (st *state) punisherKillPick(cfg Config, pick string) bool {
	if !cfg.ReleasePunisherKill || pick == "" || st.view == nil || st.seat == nil || st.seat.Life <= 0 ||
		st.myEval == nil || st.myEval.CantLoseLife || st.myEval.NoDamage {
		return false
	}
	c := st.bf[pick]
	if c == nil || c.Controller == st.me || st.sameTeam(c.Controller, st.me) {
		return false
	}
	life := st.seat.Life
	return st.punisherAttackDamage("") >= life && st.punisherAttackDamage(pick) < life
}

// punisherAttackDamage is the most damage the opposing attack-count
// punishers deal the bot when one of its opponents attacks with every
// creature it controls, leaving out the rows of permanent skip.
func (st *state) punisherAttackDamage(skip string) int {
	creatures := map[string]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if isType(c, "creature") {
			creatures[c.Controller]++
		}
	}
	most := 0
	for _, o := range st.opps {
		if o == nil || o.Eliminated || st.sameTeam(o.ID, st.me) {
			continue
		}
		n := creatures[o.ID]
		dmg := 0
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.InstanceID == skip || c.Controller == st.me || st.sameLife(st.me, c.Controller) {
				continue
			}
			for _, r := range c.AbilityRows {
				pp := r.Purpose
				if r.Kind != "triggered" || pp == nil || pp.Fires != "player_attacks" || pp.AttackersAtLeast <= 0 ||
					pp.AttackersAtLeast > n || pp.DamageEachOpponent <= 0 {
					continue
				}
				dmg += pp.DamageEachOpponent
			}
		}
		most = max(most, dmg)
	}
	return most
}
