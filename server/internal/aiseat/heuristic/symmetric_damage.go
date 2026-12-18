package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// symmetric_damage.go is Config.PriceSymmetricDamage (#6793): a
// permanent whose upkeep damage grows and hits every player alike is a
// race to the bottom, and the bot casts it only when it wins the race.
//
// Descent into Avernus puts two counters on itself in its controller's
// upkeep, then each player makes that many Treasures and takes that much
// damage. The heuristic saw an enchantment that makes Treasures, so the
// group-hug seat cast it at 27 life against 32, 30 and 38 (En-9043, seq
// 1053, judged wrong blind), at 14 heads-up against 27 (E 5012, seq
// 2151) and at 10 life, and died to it each time (#6713, #6793).
//
// The card now declares UpkeepDamageEachPlayerGrows (2). The damage at
// the bot's k-th upkeep after the cast is 2k, so after k upkeeps every
// player has taken k(k+1) and whoever has the least life dies first. The
// cast is refused when the bot dies at an upkeep no later than some live
// opponent does: that opponent outlasts it, and the bot, as its
// controller, can rarely take the engine off the table. The Treasures
// are symmetric too and are left at the price they had.

// symmetricDamageLoses reports whether casting `card` starts a symmetric
// upkeep damage engine that kills the bot no later than every live
// opponent.
func (p *Policy) symmetricDamageLoses(st *state, card *protocol.CardView) bool {
	if !p.cfg.PriceSymmetricDamage || card == nil || card.Purpose == nil {
		return false
	}
	n := card.Purpose.UpkeepDamageEachPlayerGrows
	if n <= 0 {
		return false
	}
	mine := upkeepsToDie(st.myLife(), n)
	for id, e := range st.evals {
		if id == st.me || e == nil || e.Eliminated {
			continue
		}
		if upkeepsToDie(e.Life, n) >= mine {
			return true
		}
	}
	return false
}

// upkeepsToDie is the controller's upkeep at which a player at `life`
// has taken at least that much from an engine adding `n` counters an
// upkeep and dealing its counters: n, 2n, 3n, …, summing to
// n·k(k+1)/2. A player at 0 or less dies at the first.
func upkeepsToDie(life, n int) int {
	k, taken := 0, 0
	for taken < life {
		k++
		taken += n * k
	}
	return max(k, 1)
}
