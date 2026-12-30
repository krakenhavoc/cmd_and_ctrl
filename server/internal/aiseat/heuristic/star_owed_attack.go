package heuristic

// star_owed_attack.go — #10294 (judged154).
//
// ADR 0252 §6 and #10183 (star_ally_chip.go): at a Star table the bot
// declares no attack at an ally of convenience (both of its own enemies
// still in), because that damage wins the bot nothing and weakens a
// player whose enemies include one of the bot's. The rule drops the
// voluntary attacks, but an attack a requirement owes (goad, "attacks
// each combat if able") has no pass, and owedAttack priced every seat
// the requirement allows by the ordinary attack price. An ally whose
// creatures are tapped looks like the seat the attacker "does most
// against", so a goaded creature went at an ally while an enemy was a
// legal seat too. In 5 Star games (seeds 15411000–004) 11 of the 13
// attacks at an ally of convenience were owed ones.
//
// owedSparesStarAllies is the same set starChipSpared drops voluntary
// attacks at (the aggression rotation's pick stays open). owedAttack
// first looks at the other seats, and goes at a spared ally only when
// the requirement leaves no other seat.

// owedSparesStarAllies reports the allies of convenience an owed attack
// avoids. Nil off a Star table or when there are none.
func (p *Policy) owedSparesStarAllies(st *state) map[string]bool {
	return p.starChipSpared(st)
}
