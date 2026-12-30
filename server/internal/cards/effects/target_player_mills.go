package effects

// target_player_mills.go — "target player mills N cards" as an
// ability's whole body (Codex Shredder, Embalmer's Tools). Append-only.

// TargetPlayerMills is the Effect for "Target player mills N cards":
// the first still-legal player target mills, and a target that left
// the game in response leaves nothing to do (CR 608.2b). It is a Do of
// TargetPlayerMillsStep, so a triggered row built on it declares
// game.FootprintTargetPlayerMills (#8726).
func TargetPlayerMills(n int) Effect {
	return Do(TargetPlayerMillsStep{N: n})
}
