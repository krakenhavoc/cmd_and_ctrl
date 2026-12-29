package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_chump_waits.go is the other direction of chumpsBeforeUntap (#10052,
// under Config.BlockChumpBeforeUntap): a chump this combat doesn't need,
// whose blocker the seats before the bot untaps would need it to stop.
//
// A combat that leaves the bot at BlockChumpLife or less is desperate, and a
// desperate chump is priced on the life curve, so the bot spent its only
// creature on whatever came first. In bot316's audit board the bot is on 6
// with a 1/1 Spirit, seat 1 attacks it with a 3/3, and seat 2, which takes
// its turn before the bot untaps, has an untapped 9/9. The Spirit chumped
// the 3/3 (+6.09), and the 9/9 then killed the bot. Taking the 3 leaves 3,
// and the Spirit chumps the 9/9.
//
// With the switch on, a chump waits when the bot survives this combat
// without it, the blocker dies and the attacker doesn't, the bot survives
// the whole swing of every seat before its untap with the blocker home, and
// some seat's swing kills it once the blocker is spent; and the bot's
// expected life after those swings, each at its crackFocusChance as
// chumpsBeforeUntap weighs them, is higher with the blocker home. A seat's
// swing is every creature it controls that can attack, past the bot's
// untapped creatures, each stopping only what it can block (unblockedPower,
// as evasiveSwingKills reads it): a ground Spirit kept home stops no flier.
// A commander is not held back.
//
// judged-2b0cd995-1635-s1 still blocks Teysa Karlov with the earthbent
// Smoldering Marsh at 10: Havoc Eater, a 12/12 flier, kills the bot
// before it untaps whether the Marsh is home or not. judged-20f775c0-864-s1,
// a frozen view without Bloodletter's doubling, still chumps Bartolomé del
// Presidio at 8: 1 expected kept home, 2 chumping.

// chumpWaitsForSwing reports whether the creatures in adding are kept home
// for a swing before the bot untaps rather than chump atk now.
func (p *Policy) chumpWaitsForSwing(st *state, atk *protocol.CardView, gang, adding []*protocol.CardView, life, through, saved int) bool {
	if !p.cfg.BlockChumpBeforeUntap || st.view == nil || len(st.opps) < 2 || saved <= 0 {
		return false
	}
	if life-through <= 0 || gangKills(atk, gang) {
		return false
	}
	lost := st.losses(atk, gang)
	for _, c := range adding {
		if c.IsCommander || !containsCard(lost, c) {
			return false
		}
	}
	seats := st.seatsBeforeUntap()
	homeLeft, nowLeft := life-through, life-(through-saved)
	lowHome, lowNow := st.lowestAt(homeLeft), st.lowestAt(nowLeft)
	waits := false
	homeExp, nowExp := float64(homeLeft), float64(nowLeft)
	for _, o := range seats {
		hs, ns := st.swingPast(o.ID, nil), st.swingPast(o.ID, adding)
		if homeLeft-hs <= 0 {
			return false // dead to it with the blocker home as well
		}
		if nowLeft-ns <= 0 {
			waits = true
		}
		homeExp -= st.crackFocusChance(o, lowHome) * float64(hs)
		nowExp -= st.crackFocusChance(o, lowNow) * float64(ns)
	}
	return waits && homeExp > nowExp
}

// swingPast is what seat's creatures that can attack deal the bot past its
// untapped creatures, less those in gone, each blocking only what it can.
func (st *state) swingPast(seat string, gone []*protocol.CardView) int {
	var swing, blockers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c) || containsCard(gone, c):
		case c.Controller == st.me:
			if !c.Tapped {
				blockers = append(blockers, c)
			}
		case c.Controller == seat && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack"):
			swing = append(swing, c)
		}
	}
	return unblockedPower(st, st.me, swing, blockers)
}
