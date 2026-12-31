package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_self_loss.go is #10396, under Config.AttackRowConditions: no
// attacker whose own attack trigger takes the bot to 0 life.
//
// The bot's attack triggers that cost it life resolve after attackers are
// declared and before any combat damage, so an attack that sets off more
// of them than the bot has life loses it the game there (CR 704.5a),
// however lethal the swing would have been. In judged162's seed 16240000
// (round 11, seq 1910) dsc-miracle-worker on 1 life went "all-in for the
// kill" with all ten creatures, five of them Demons, and Demonic
// Covenant's "whenever one or more Demons you control attack a player, you
// draw a card and lose 1 life" took it to 0. The other five were 25 power
// into 19 life with nothing to block them.
//
// Each you_attack_player row with ControllerLosesLife (the one attack
// frequency the catalog lets declare it) is counted over the attackers
// already declared and the one being asked about: once for each player
// its attackers, of its FiresSubtype and power, attack. An
// attack move that raises that loss to the bot's life or more is left out
// of the attack search, which then declares what is left: the kill without
// the Demons, here.

// selfLossSafeMoves is moves without the attacks whose own triggers kill
// the bot, and back maps each kept index to its index in moves (nil when
// nothing is left out).
func (p *Policy) selfLossSafeMoves(st *state, moves []legal.Move) (kept []legal.Move, back []int) {
	if !p.cfg.AttackRowConditions || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return moves, nil
	}
	rows := st.selfLossAttackRows()
	if len(rows) == 0 {
		return moves, nil
	}
	var declared []attackMember
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget != "" {
			declared = append(declared, attackMember{c, c.AttackingTarget})
		}
	}
	before := st.attackSelfLoss(rows, declared)
	for i := range moves {
		if moves[i].Kind == legal.KindAttack {
			ap := decode[attackParams](moves[i].Params)
			if atk := st.bf[ap.Attacker]; atk != nil {
				after := st.attackSelfLoss(rows, append(declared[:len(declared):len(declared)], attackMember{atk, ap.Target}))
				if after > before && after >= st.myEval.Life {
					continue
				}
			}
		}
		kept = append(kept, moves[i])
		back = append(back, i)
	}
	if len(kept) == len(moves) {
		return moves, nil
	}
	return kept, back
}

// attackMember is an attacker and what it attacks.
type attackMember struct {
	c      *protocol.CardView
	target string
}

// selfLossRow is a row of the bot's that costs it life as it attacks.
type selfLossRow struct {
	pp *protocol.PurposeView
}

// selfLossAttackRows lists the bot's attack-trigger rows that declare the
// life they cost it.
func (st *state) selfLossAttackRows() []selfLossRow {
	var out []selfLossRow
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.ControllerLosesLife <= 0 {
				continue
			}
			if r.Purpose.Fires == "you_attack_player" {
				out = append(out, selfLossRow{pp: r.Purpose})
			}
		}
	}
	return out
}

// attackSelfLoss is the life rows cost the bot when attackers attack.
func (st *state) attackSelfLoss(rows []selfLossRow, attackers []attackMember) int {
	total := 0
	for _, r := range rows {
		players := map[string]bool{}
		for _, a := range attackers {
			if attackerFiresRow(r.pp, a.c) && st.evals[a.target] != nil {
				players[a.target] = true
			}
		}
		total += len(players) * r.pp.ControllerLosesLife
	}
	return total
}
