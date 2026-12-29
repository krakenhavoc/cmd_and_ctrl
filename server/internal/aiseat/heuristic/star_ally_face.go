package heuristic

// star_ally_face.go — #9869 (judged125, Config.StarSparesAllyFace).
//
// At a Star table (ADR 0252 §6, star.go) an ally of convenience, an
// ally whose own enemies are both still in, counts StarAllyWeight in
// ScoreEval: its departure wins the bot nothing, and it puts one of the
// bot's enemies a departure closer to winning (the ally's enemies are
// one of the bot's enemies and the bot's other ally). The face-damage
// pricers still paid the full finishing premiums at such a seat:
// LethalBonus for a hit that reaches its life and DamageToPlayer × 3
// for one at DangerLife or less. Seed 12500100 turn 8: Lightning Strike
// went at the face of an ally on 6 (+2.51) over enemies on 22 and 18;
// a turn later Walking Ballista's ping kill took that ally out.
//
// starSparesFace reports whether those premiums are off at seat id, and
// pingFinish skips the seat. A racing ally (StarRacingAllyWeight) can
// end the bot's game and keeps them; so does every seat at any other
// table, where StarWeight is zero.

// starSparesFace reports whether seat id is a Star ally of convenience
// whose face the bot does not try to finish.
func (st *state) starSparesFace(cfg Config, id string) bool {
	return cfg.StarAware && cfg.StarSparesAllyFace && starAllyOfConvenience(st.evals[id])
}
