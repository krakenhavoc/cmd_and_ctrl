package heuristic

// block_player_shield.go is #7728's Config.BlockReadsPlayerShields.
//
// The view carried a shield only as the banner's label
// (`damage_shields: ["Selfless Squire"]`), with no protected player or
// scope, so decideBlock counted every point pointed at the bot. At 9
// life facing 20 it chumped Titania with Selfless Squire, whose own
// enters trigger already prevented all damage to the bot this turn and
// would have grown the Squire by what it prevented
// (judged-e1855174-1447-s3). block_fog.go reads a Fog still in hand;
// this reads a shield already up.
//
// GameView.PlayerShields names each whole shield's protected player (""
// for every player) and whether only combat damage is prevented. Every
// entry covers combat damage, so with the switch on, one on the bot or
// on every player means no attacker connects: decideBlock counts no
// life, poison, commander damage or crown kept by a block, and a block
// is worth only what it kills and costs. A shield on another player, one
// against one source, or a charged one is not in the list. While any
// "damage can't be prevented" effect is live the shield is not read.

// combatShielded reports whether a live shield prevents all combat
// damage that would be dealt to the bot this turn.
func (p *Policy) combatShielded(st *state) bool {
	if !p.cfg.BlockReadsPlayerShields || len(st.view.DamageCantBePrevented) > 0 {
		return false
	}
	for _, s := range st.view.PlayerShields {
		if s.Player == "" || s.Player == st.me {
			return true
		}
	}
	return false
}
