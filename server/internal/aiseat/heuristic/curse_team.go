package heuristic

// curse_team.go is data158's Config.CurseSparesTeammate (#10040): a
// Curse at the bot's teammate is declined, as one at the bot itself is
// (curse_player.go).
//
// cursedSeatValue declined only `seat == st.me`, so the teammate was
// priced as an opponent, by its leader premium and its lasting share of a
// life total. At Two-Headed Giant that share is the bot's own. In seed
// 15820805, turn 7, Curse of Opulence went on the teammate (+3.00) over
// either opponent (+2.88). On the teammate only the other team's attacks
// trigger it, and each attacking opponent makes a Gold too. A teammate is
// the bot's side of the table at Two-Headed Giant (CR 810) and at Emperor
// (CR 809). With no teams on the wire st.mates is empty, so a free-for-all
// table is unchanged. An Aura that helps the player it enchants is not a
// Curse (#9157, helpsEnchantedPlayer) and keeps its own price.

// curseOnTeam reports whether seat is the bot's teammate, for a Curse.
func (st *state) curseOnTeam(cfg Config, seat string) bool {
	return cfg.CurseSparesTeammate && st.mate(seat)
}
