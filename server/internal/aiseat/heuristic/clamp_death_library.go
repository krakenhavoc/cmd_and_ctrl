package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// clamp_death_library.go is Config.ClampDeathReadsLibrary (#10232): the
// cards a clamped creature's death draws are counted against the bot's
// library, at the equip and at the attack.
//
// Seed 17710500 (data177), T18: dsc-death-toll on 43 life, the table's
// highest, with 3 cards in its library, equipped Skullclamp to Worldspine
// Wurm ("a host it does not kill", +0.90) and attacked with it alone. Six
// creatures blocked and it died: Skullclamp's two cards and Garruk's
// Uprising's three (one for each 5/5 Wurm token its dies trigger makes)
// drew five from a library of four, and the bot lost to the empty draw
// (CR 704.5b). The equip's price read no library, and the attack gate
// (attack_deck_out.go) read only the attacker's own attack trigger.
//
// A host's death draws are those of each clamp on it (and of the one
// being equipped), and, for each 4-power-or-more creature token its own
// declared dies trigger makes, the bot's own `creature_enters` draw
// engines that the token's power fires (Garruk's Uprising, Elemental
// Bond). Guardian Project fires only for a nontoken creature, which its
// row does not declare, so it is counted too: the count errs high. With
// the switch on:
//
//   - an equip onto a host whose death would then draw the bot out, or
//     dig its library under the clock's floor (library_clock.go), is
//     declined, below passing;
//   - an attacker whose death draws the bot out is not declared where the
//     defender's untapped creatures could kill it together.
//
// Off, the equip is priced and the attack declared as before.

// hostDeathDraws is how many cards the death of the bot's creature host
// draws the bot: the clamps on it, plus extra's (the clamp being equipped,
// or nil), plus the enter-draw engines its dies tokens fire.
func (p *Policy) hostDeathDraws(st *state, host, extra *protocol.CardView) int {
	if host == nil || st.view == nil {
		return 0
	}
	n := 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		e := &cards[i]
		if e.Controller != st.me || extra != nil && e.InstanceID == extra.InstanceID {
			continue
		}
		if on := st.attach.hostOf(e); on == nil || on.InstanceID != host.InstanceID {
			continue
		}
		if _, d, ok := clampRows(e); ok {
			n += d
		}
	}
	if extra != nil {
		if _, d, ok := clampRows(extra); ok {
			n += d
		}
	}
	tokens, power := 0, 0
	for _, r := range host.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_dies" && r.Purpose.CreatureTokens > 0 {
			tokens += r.Purpose.CreatureTokens
			power = max(power, r.Purpose.CreatureTokenPower)
		}
	}
	if tokens == 0 {
		return n
	}
	for i := range cards {
		if cards[i].Controller != st.me || cards[i].InstanceID == host.InstanceID {
			continue
		}
		for _, r := range cards[i].AbilityRows {
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "creature_enters" || pp.Draws <= 0 || pp.OncePerTurn {
				continue
			}
			if pp.DrawsAtPower > power {
				continue
			}
			n += tokens * pp.Draws
		}
	}
	return n
}

// deathDrawsDeck reports whether host's death, with extra equipped,
// draws the bot past its library, or leaves it no card for its next draw.
func (p *Policy) deathDrawsDeck(st *state, host, extra *protocol.CardView) (int, bool) {
	if !p.cfg.ClampDeathReadsLibrary || st.seat == nil || st.seat.Library.Kind != "library" {
		return 0, false
	}
	n := p.hostDeathDraws(st, host, extra)
	if n <= 0 {
		return 0, false
	}
	lib := st.seat.Library.Count
	return n, n >= lib
}

// equipDigsUnderFloor reports whether host's death, with extra equipped,
// draws the bot's library under the clock's floor (library_clock.go):
// cards that floor prices at nothing, from a library already emptying
// faster than the bot can afford. A death trigger the view doesn't declare
// (Moldgraf Monstrosity's two creatures back, which fire the same enter
// engines) is left out of the count, so the floor is the margin for it.
func (p *Policy) equipDigsUnderFloor(st *state, host, extra *protocol.CardView) (int, bool) {
	if !p.cfg.ClampDeathReadsLibrary || !p.cfg.PriceLibraryClock || st.seat == nil || st.seat.Library.Kind != "library" {
		return 0, false
	}
	n := p.hostDeathDraws(st, host, extra)
	return n, n > 0 && st.seat.Library.Count-n < p.libraryFloor(st)
}

// couldGangKill reports whether the untapped creatures of seat (and its
// team) that could block atk kill it together (gang.go's gangKills).
func couldGangKill(st *state, seat string, atk *protocol.CardView) bool {
	var bs []*protocol.CardView
	for _, b := range defenderBlockers(st, seat) {
		if couldBlock(st, seat, atk, b) {
			bs = append(bs, b)
		}
	}
	return len(bs) > 0 && gangKills(atk, bs)
}

// attackSeat is the seat an attack at target is aimed at: the player, or
// the controller of the planeswalker or battle.
func attackSeat(st *state, target string) string {
	if c := st.bf[target]; c != nil {
		if isType(c, "battle") && c.ProtectorPlayer != "" {
			return c.ProtectorPlayer
		}
		return c.Controller
	}
	return target
}
