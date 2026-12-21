package heuristic

// block_drains.go is Config.BlockLifeGainDrains (#6791): before a block
// calls a combat survivable, it counts the life the attacking seats'
// lifelink drains take from the bot.
//
// In #6791's window Dn-9027 (seq 2040, turn 13) the bot, at 53 life with
// 24 Warrior tokens, stopped chumping against ten attackers: 44 power
// unblocked left it on 9, so no block was "desperate". The attackers had
// lifelink and their seat had Marauding Blight-Priest ("Whenever you
// gain life, each opponent loses 1 life"): each lifelinked creature's
// damage is its own life-gain event, and each one cost the bot a point
// more, whatever it blocked. It died from 53.
//
// With the switch on, each opposing triggered row that declares
// Purpose.Fires "life_gain" and LoseLifeEachOpponent N takes N from the
// bot per life-gain event its controller's attackers make this combat:
// one per attacking lifelink creature with power, two with double
// strike, at any defender and blocked or not, because a blocked
// lifelinker still gains its controller the damage it deals to its
// blockers. That life comes off the bot's life before the block decides
// whether the combat leaves it at BlockChumpLife or within the next
// attack.
//
// Not counted: "target opponent loses that much" rows (Vito, Sanguine
// Bond), which may pick another opponent; a lifelinker that dies to a
// first striker before it deals damage; and life gained other ways.

// combatLifeGainDrains is the life the bot loses this combat to the
// opposing "each opponent loses N" life-gain rows its attackers' lifelink
// fires.
func (p *Policy) combatLifeGainDrains(st *state) int {
	if !p.cfg.BlockLifeGainDrains || st.view == nil || (st.myEval != nil && st.myEval.CantLoseLife) {
		return 0
	}
	perEvent := map[string]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "life_gain" && r.Purpose.LoseLifeEachOpponent > 0 {
				perEvent[c.Controller] += r.Purpose.LoseLifeEachOpponent
			}
		}
	}
	if len(perEvent) == 0 {
		return 0
	}
	lost := 0
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		n := perEvent[a.Controller]
		if n == 0 || a.AttackingTarget == "" || !isCreature(a) || !hasKeyword(a, "lifelink") || combatPower(a) <= 0 {
			continue
		}
		events := 1
		if hasKeyword(a, "double_strike") || hasKeyword(a, "double strike") {
			events = 2
		}
		lost += n * events
	}
	return lost
}
