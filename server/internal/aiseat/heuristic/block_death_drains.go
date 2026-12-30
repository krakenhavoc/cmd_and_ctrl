package heuristic

// block_death_drains.go is Config.BlockReadsDeathDrains (#7639): a block
// at low life counts the opponents' death drains already on the
// battlefield.
//
// decideBlock calls a combat desperate when it leaves BlockChumpLife or
// less, and reads only the combat. At 13 facing 3 it saw 10 left, and put
// its Thopter in front of Solemn Simulacrum to keep a planeswalker on 2
// loyalty, and Myr Retriever beside it for the kill. The next seat had Bastion of Remembrance and Zulaport Cutthroat
// doubled by Teysa Karlov, 4 life for each creature of its own that died,
// and drained the 10 in one turn (judged-15d9f600-1225-s3). No block stops
// such a drain, so the life it is about to take is not there to spend.
//
// With the switch on, a combat that leaves more than BlockChumpLife, but
// no more once one creature of the opponent with the biggest drain has
// died, is desperate: the drain comes off the bot's life before the
// blocks are priced. One death is the cautious count, about what a turn
// cycle brings without an outlet. Above that line nothing changes.
//
// The walker's block still comes first in that window: keeping Tezzeret is
// priced above any one chump. What changes is the next block. Myr Retriever
// used to join Thopter to kill Solemn and now chumps Satoru Umezawa, so the
// 10 drained leave the bot alive with its planeswalker.

// standingDeathDrain is the life the bot loses when one creature of an
// opponent dies, for the opponent whose declared death drains take the
// most: each-opponent loss and damage, and a target drain when the bot is
// that seat's opponent closest to dead, times one plus its
// death_extra_triggers.
func (st *state) standingDeathDrain() int {
	creatures, extra, per := map[string]int{}, map[string]int{}, map[string]int{}
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			extra[c.Controller] += deathExtraTriggers(c)
			if isCreature(c) {
				creatures[c.Controller]++
			}
		}
	}
	times := st.eachLossOn(st.me, true) // #9573
	for _, c := range st.bfCards() {
		// A drain needs a creature to die: an "another creature" row does
		// not see its own source's death.
		others := creatures[c.Controller]
		if st.sameLife(c.Controller, st.me) || others == 0 {
			continue
		}
		if isCreature(c) {
			others--
		}
		for _, r := range deathDrainRows(c) {
			if r.othersOnly && others == 0 {
				continue
			}
			per[c.Controller] += r.each * times
			if r.target > 0 && st.closestToDeadFor(c.Controller, st.me) {
				per[c.Controller] += r.target
			}
		}
	}
	most := 0
	for seat, n := range per {
		most = max(most, n*(1+extra[seat]))
	}
	return most
}

// drainedToChump is the standing death drain when it is what takes the
// life this combat leaves, life less through, to BlockChumpLife or below;
// zero otherwise.
func (p *Policy) drainedToChump(st *state, life, through int) int {
	bar := st.lifeBar(p.cfg.BlockChumpLife)
	if !p.cfg.BlockReadsDeathDrains || through <= 0 || life-through <= bar || (st.myEval != nil && st.myEval.CantLoseLife) {
		return 0
	}
	if d := st.standingDeathDrain(); life-through-d <= bar {
		return d
	}
	return 0
}
