package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// curse_player.go is Config.CursePicksLastingSeat (bot132): an Aura cast
// at a player (a Curse: Curse of Opulence, Curse of Verbosity) is worth
// what it does while that player lasts, not what burning them is.
//
// The Curse declares no purpose, so targetsValue priced its player pick
// as damage at that player: the finishing bonus (LethalBonus, 25) at a
// seat on FinishLife or less, and three times the base under DangerLife.
// A Curse finishes nobody, and it goes to the graveyard when its player
// leaves the game, so the price pointed it at the
// seat least likely to keep it. In bot132's seed 1320100 game 2 (mkc-blame-
// game, round 10) Curse of Opulence went on the 13-life table leader over
// a seat on 35, and that player was out the next round. And a Curse at
// the bot itself paid the attackers that hit it, at +0.30 over passing.
//
// With the switch on, an Aura's pick of an opponent is priced at
// DamageToPlayer with the leader premium, scaled by how much of a lasting
// life total the seat has: all of it from half a starting life
// (cursedLifeShare) up, in proportion below. An Aura at the bot itself is
// declined.

// cursedLifeShare is the share of a starting life from which a cursed
// seat counts as lasting.
const cursedLifeShare = 0.5

// cursesPlayer reports whether casting card at targets puts an Aura on a
// player.
func cursesPlayer(card *protocol.CardView, targets []targetRef) bool {
	if card == nil || !isType(card, "aura") {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" {
			return true
		}
	}
	return false
}

// cursedSeatValue is what an Aura on player seat is worth to the bot.
func (st *state) cursedSeatValue(cfg Config, seat string) float64 {
	if seat == st.me || st.curseOnTeam(cfg, seat) {
		return tapsNoneDeclined
	}
	return cfg.DamageToPlayer*st.leaderBoost(cfg, seat)*st.lastingShare(seat) + st.playerPickRank(cfg, seat)
}

// lastingShare is how much of a lasting life total seat has: 1 from
// cursedLifeShare of a starting life up, in proportion below.
func (st *state) lastingShare(seat string) float64 {
	e := st.evals[seat]
	if e == nil || e.CantLoseLife {
		return 1
	}
	bar := float64(st.lifeBar(int(cursedLifeShare * StartingLife)))
	if bar <= 0 {
		return 1
	}
	return min(1, max(0, float64(e.Life))/bar)
}

// curseTargetDelta is what the cast's player picks are worth as a Curse
// less what targetsValue gave them, for the caller to add.
func (p *Policy) curseTargetDelta(st *state, card *protocol.CardView, targets []targetRef) float64 {
	if !p.cfg.CursePicksLastingSeat || !cursesPlayer(card, targets) {
		return 0
	}
	var d float64
	for _, t := range targets {
		if t.Kind == "player" {
			d += st.cursedSeatValue(p.cfg, t.ID) - st.targetsValue(p.cfg, []targetRef{t})
		}
	}
	return d
}

// curseAtSelf reports whether the cast puts an Aura on the bot itself
// (or, with Config.CurseSparesTeammate, on its teammate).
func (p *Policy) curseAtSelf(st *state, card *protocol.CardView, targets []targetRef) bool {
	if !p.cfg.CursePicksLastingSeat || !cursesPlayer(card, targets) {
		return false
	}
	if p.cfg.GiftsPickWhoGains && helpsEnchantedPlayer(card, targets) {
		return false // #9157: no Curse (gift_to_player.go)
	}
	for _, t := range targets {
		if t.Kind == "player" && (t.ID == st.me || st.curseOnTeam(p.cfg, t.ID)) {
			return true
		}
	}
	return false
}
