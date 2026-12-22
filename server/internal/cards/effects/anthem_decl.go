package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// AnthemOf is game.StaticAbility.Anthem for a layer-7c "+power/+toughness"
// static (#7214, ADR 0242): the declaration the view reads to list the
// creatures the static reaches. Nil for one that takes power or
// toughness away, or gives nothing: removing its source is no loss to
// the creatures it reaches.
func AnthemOf(power, toughness int) *game.AnthemPump {
	if power < 0 || toughness < 0 || power+toughness == 0 {
		return nil
	}
	return &game.AnthemPump{Power: power, Toughness: toughness}
}
