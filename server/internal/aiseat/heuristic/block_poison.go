package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_poison.go is Config.BlockToxicPoison and Config.BlockSpareKill
// (#7142, blocks2): two risks a block did not price.
//
// Poison. decideBlock priced what a block stops in life only. Toxic N
// gives a player dealt combat damage N poison counters on top of the
// damage (CR 702.164c), and infect's damage to a player is poison
// counters instead of life (CR 702.90b); ten counters lose the game
// (CR 704.5c). BlockSetSurvives already counts both when the bot would
// die this combat, but short of that the counters were free. At 4
// poison, with Atraxa proliferating at the table, the bot let Bloodroot
// Apothecary (3/3, toxic 2) through rather than trade Ramirez DePietro
// for it (blocks1 t17w09, seed 142701, round 6, seat 1). With the switch
// on, the poison a block stops is priced on the poison track
// from the counters the bot has plus those the other attackers give it,
// as the larger of the price a poison payment has (Weights.PoisonCostValue)
// and the same share of the bot's life, and an infect attacker's damage
// saves no life.
//
// The same counters end a "comfortable total" for a one-for-one
// (BlockCardTradeCost, block_trade.go): the bot is not comfortable when
// the poison it has plus what the attackers give it as the blocks stand
// leaves less of the ten-counter track than BlockCardTradeLife is of a
// 40-life game (at 20, five counters or more).
//
// Spare damage. A gang that already kills its attacker was worth
// nothing more, so a kill with one point to spare stayed there even
// when the attacker's controller had mana open and cards in hand: one
// pump, or one instant-speed draw for Psychosis Crawler, saves it
// (blocks1 t15w04, seed 142510, round 11, seat 1: two Elephants on a
// 5/5 Crawler with four blue mana open, the Elemental left home). With
// the switch on, a blocker that turns such a kill into one that
// survives spareKillMargin more toughness is worth the trick-risk share
// (Config.BlockTrickShare) of the kill, less whatever the attacker's
// damage now takes from the gang that it did not before.

// spareKillMargin is the toughness an attacker would have to gain for a
// gang kill to count as safe: one pump, or two draws for a creature
// sized by its controller's hand.
const spareKillMargin = 2

// poisonThrough is the poison counters atk gives the bot through
// blockers: toxic on any combat damage to the player, and infect's
// damage itself. Zero with the switch off.
func (p *Policy) poisonThrough(atk *protocol.CardView, blockers []*protocol.CardView) int {
	if !p.cfg.BlockToxicPoison {
		return 0
	}
	d := p.blockConnects(atk, blockers)
	if d <= 0 {
		return 0
	}
	n := toxic(atk)
	if p.cfg.BlockDoubleStrike && hasKeyword(atk, "double strike") && (len(blockers) == 0 || hasKeyword(atk, "trample")) {
		// Each hit that reaches the player is its own toxic trigger.
		n *= 2
	}
	if hasKeyword(atk, "infect") {
		n += d
	}
	return n
}

// lifeThrough is the life atk takes from the bot through blockers: what
// connects, or nothing for an infect attacker when the switch is on.
func (p *Policy) lifeThrough(atk *protocol.CardView, blockers []*protocol.CardView) int {
	if p.cfg.BlockToxicPoison && hasKeyword(atk, "infect") {
		return 0
	}
	return p.blockConnects(atk, blockers)
}

// blockPoisonSaved prices the poison counters a block that turns atk's
// blockers from have into gang keeps off the bot, on the poison track
// from the bot's counters plus what every other attacker gives it.
func (p *Policy) blockPoisonSaved(st *state, incoming map[string]*protocol.CardView, atk *protocol.CardView, have, gang []*protocol.CardView) float64 {
	if !p.cfg.BlockToxicPoison || st.seat == nil || !st.atUs(atk.AttackingTarget) {
		return 0
	}
	saved := p.poisonThrough(atk, have) - p.poisonThrough(atk, gang)
	if saved <= 0 {
		return 0
	}
	base := st.seat.Poison
	for id, c := range incoming {
		if id != atk.InstanceID {
			base += p.poisonThrough(c, blockersOn(st, id))
		}
	}
	base += p.poisonThrough(atk, gang)
	if base >= st.poisonLimit() {
		// Dead to poison whatever this block does.
		return 0
	}
	v := st.w.poisonCostTo(base, saved, st.poisonLimit())
	// The counters are the same share of the way to losing as that
	// share of the bot's life: at 30 life and 4 poison, two counters are
	// a third of what is left, ten life. The poison payment price is
	// calibrated on a twenty-life game, where a counter is two life.
	if life := st.seat.Life; life > 0 {
		room := st.poisonLimit() - base
		eq := (life*saved + room - 1) / room
		v = max(v, st.w.LifeCostValue(life, min(eq, life)))
	}
	return v
}

// fragileKill reports whether blockers kill atk with less than
// spareKillMargin toughness to spare.
func fragileKill(atk *protocol.CardView, blockers []*protocol.CardView) bool {
	if !gangKills(atk, blockers) {
		return false
	}
	grown := *atk
	grown.Toughness += spareKillMargin
	return !gangKills(&grown, blockers)
}

// spareKillValue is what a blocker that makes a fragile gang kill safe
// is worth: the trick-risk share of the kill, when atk's controller has
// mana open and a card in hand.
func (p *Policy) spareKillValue(st *state, atk *protocol.CardView, have, gang []*protocol.CardView) float64 {
	if !p.cfg.BlockSpareKill || len(have) == 0 || !fragileKill(atk, have) || fragileKill(atk, gang) || !gangKills(atk, gang) {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		if o.ID == atk.Controller {
			hand = o.Hand
		}
	}
	if hand == 0 || st.openManaOf(atk.Controller) == 0 {
		return 0
	}
	// block_spare_kill_commander.go: not by spending my commander.
	if p.spareKillTakesCommander(st, atk, have, gang) {
		return 0
	}
	return p.cfg.BlockTrickShare * p.tradeKillValue(st, atk)
}

// poisonUncomfortable reports whether the bot's poison counters, with
// those the attackers at it give as the blocks stand, leave no more of
// the poison track than BlockCardTradeLife is of the starting life.
func (p *Policy) poisonUncomfortable(st *state) bool {
	if !p.cfg.BlockToxicPoison || st.seat == nil {
		return false
	}
	n := st.seat.Poison
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.atUs(c.AttackingTarget) {
			n += p.poisonThrough(c, blockersOn(st, c.InstanceID))
		}
	}
	if n == 0 {
		return false
	}
	return StartingLife*max(poisonLethal-n, 0) <= p.cfg.BlockCardTradeLife*poisonLethal
}
