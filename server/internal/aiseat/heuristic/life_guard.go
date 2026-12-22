package heuristic

// life_guard.go — #6770: a counterspell guards the bot's life against
// one creature spell (Config.CounterGuardsLife).
//
// kill_guard.go holds a counterspell while the bot's own kill is set up.
// This is the other side: the bot is at so little life that the next
// creature an opponent casts kills it through that opponent's own
// creature-enter payoffs (Impact Tremors, Purphoros, God of the Forge:
// "whenever another creature you control enters, this deals N damage to
// each opponent"). In judged-6bb72890-1725-s0 the bot was at 1 life
// against Impact Tremors and Purphoros, with Arcane Denial in hand and
// three lands untapped, and it equipped Sword of the Squeak for {2}
// (the Sword gave +0/+0 there), so Denial could not be cast. The judge
// passed with the mana up.
//
// The ordinary hold prices a counter at holdCounterShare of
// CounterValue, at the chance an opponent casts a spell worth countering
// (one minus holdCounterMiss for each opponent with cards), and any
// activation outbids it. With the switch on, while some opponent with a
// card in hand has creature-enter payoffs (enterDamage over the
// permanents that opponent controls) that deal at least the bot's life,
// each counterspell is held at KillGuardValue, at one minus killGuardMiss
// for each such opponent. The damage is per opponent, not shared: one
// creature entering under that opponent deals it to the bot whatever the
// others do, so the guard holds at a table of four as well as in a duel.
//
// A creature put onto the battlefield without being cast (a token, a
// reanimation) gets past any counterspell, so this does not say the bot
// is safe, only that the counter is the one card that stops the likeliest
// way it dies. A bot that can't lose life (CantLoseLife) is not guarded.

// lifeGuard is a counterspell's hold value and chance while an
// opponent's next creature kills the bot through its enter payoffs, and
// false when none does.
func (p *Policy) lifeGuard(st *state) (float64, float64, bool) {
	if !p.cfg.CounterGuardsLife || p.cfg.KillGuardValue <= 0 || st.myEval == nil ||
		st.myEval.CantLoseLife || st.myEval.Life <= 0 || st.view == nil {
		return 0, 0, false
	}
	miss := 1.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.Hand <= 0 {
			continue
		}
		if st.enterDamageOf(o.ID) >= st.myEval.Life {
			miss *= killGuardMiss
		}
	}
	if miss >= 1 {
		return 0, 0, false
	}
	return p.cfg.KillGuardValue, 1 - miss, true
}

// enterDamageOf is the damage one creature entering under seat's control
// deals each of its opponents through the declared creature-enter
// payoffs of the permanents seat controls.
func (st *state) enterDamageOf(seat string) int {
	n := 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		if cards[i].Controller == seat {
			n += enterDamage(&cards[i])
		}
	}
	return n
}
