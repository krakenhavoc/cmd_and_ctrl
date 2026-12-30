package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tutor_wipe_kill.go is Config.TutorSeesWipeKills (#6610): a wipe named
// out of a library look or search is credited with the seats its deaths
// kill through the bot's own death drains.
//
// judged-ea817602-1673-s2: with Syr Konrad, the Grim out and eight other
// creatures on the battlefield, Demonic Tutor took Wurmcoil Engine over
// Damnation, whose eight deaths deal 8 to each opponent and kill the seat
// at 7. The wipe was priced as four mana of sorcery.
//
// With the switch on, a wipe the bot can pay for is worth
// TutorLethalShare of LethalBonus for each live opponent whose life the
// bot's drains reach, as a tutored X drain is (tutor_board.go). The
// deaths and the drains are the ones a cast wipe is charged for when the
// drains are the opponents' (sweep_drains.go), read the other way round.
// Where the count is in doubt it credits nothing:
//
//   - the bot must be able to pay the card's printed cost with the mana it
//     has open now, in its own main phase, or with its sources next turn
//     (nextTurnMana), at X = 0;
//   - a creature an opponent can save for free is not counted
//     (sweep_saves.go);
//   - an opponent whose own drains gain it life on a death is not counted;
//   - a wipe whose deaths would kill the bot first earns nothing
//     (sweepDrainCost refuses that cast).

// tutoredWipeKills is how many live opponents the bot's death drains kill
// when it casts wipe c.
func (st *state) tutoredWipeKills(cfg Config, c *protocol.CardView) int {
	if !cfg.TutorSeesWipeKills || c.Unimplemented || isLand(c) || isPermanentSpell(c) || st.view == nil {
		return 0
	}
	sweeps := cardPurpose(c).sweeps
	if len(sweeps) == 0 || !st.canPayTutored(cfg, c) {
		return 0
	}
	if cfg.PriceSweepDrains && st.myLife()-st.sweepDrainLoss(sweeps, 0, nil, cfg.DrainOthersOnly) < cfg.LifeFloor {
		return 0
	}
	dead := st.sweepDeaths(sweeps, 0, st.freelySaved(cfg, sweeps))
	kills := 0
	for _, o := range st.oneLifeEach(st.opps) {
		if o.Eliminated || o.CantLoseLife || o.NoDamage || o.Life <= 0 || st.anyOnLife(o.ID, st.gainsOnDeaths) {
			continue
		}
		if st.deathDrainsOn(o.ID, st.me, dead, cfg.DrainOthersOnly) >= o.Life {
			kills++
		}
	}
	return kills
}

// canPayTutored reports whether the bot can pay c's printed cost with the
// mana open now, when it could cast a sorcery, or with next turn's.
func (st *state) canPayTutored(cfg Config, c *protocol.CardView) bool {
	mm := manaModel{filterLands: cfg.PlanFilterLands, triggerMana: cfg.PlanTriggerMana}
	cost := parseManaCost(c.ManaCost, 0)
	inMain := st.step == "precombat_main" || st.step == "postcombat_main"
	return st.myTurn && inMain && canPay(st.manaAvailable(mm), cost) || canPay(st.nextTurnMana(mm, nil), cost)
}

// freelySaved is the opposing creatures a free save may keep from one of
// sweeps (freeSaveShare).
func (st *state) freelySaved(cfg Config, sweeps []protocol.SweepView) map[string]bool {
	out := map[string]bool{}
	for _, c := range st.bfCards() {
		id := c.InstanceID
		for i := range sweeps {
			if isCreature(c) && st.freeSaveShare(cfg, c, &sweeps[i]) < 1 {
				out[id] = true
			}
		}
	}
	return out
}

// gainsOnDeaths reports whether seat id controls a death drain that gains
// it life (Blood Artist).
func (st *state) gainsOnDeaths(id string) bool {
	for _, c := range st.bfCards() {
		if c.Controller != id {
			continue
		}
		for _, r := range deathDrainRows(c) {
			if r.gain > 0 {
				return true
			}
		}
	}
	return false
}
