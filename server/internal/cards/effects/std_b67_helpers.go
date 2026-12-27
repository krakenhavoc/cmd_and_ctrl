package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// std_b67_helpers.go — shared by the Lorwyn Eclipsed batches 67–70 (#4458).

// withAnswers is p with the answers an ability gives declared beside its
// target entries: ForTargets(...) on its own carries only the targets.
func WithAnswers(p game.Purpose, a game.Answers) game.Purpose {
	p.Answers = a
	return p
}

// WithNeedsLandTypes is p for a spell that does nothing unless its
// controller controls a land with one of these land types (#7442).
func WithNeedsLandTypes(p game.Purpose, types string) game.Purpose {
	p.NeedsLandTypes = types
	return p
}

// modeTargetPlayerDraws is the "Target player draws a card." bullet: the
// mode occurrence's target player draws one card, nothing if the target is
// no longer legal (Sublime Epiphany, Sygg's Command).
func ModeTargetPlayerDraws(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	return DrawCards{Player: t.ID, N: 1}.Apply(ctx)
}

// WithEmptyWithoutTargets is p declaring EmptyWhen "without_targets"
// (#8414, #8689): a spell whose every target clause can pick none, and
// whose whole effect is on what they pick, does nothing cast with no
// target, so the bot prices that cast below passing.
func WithEmptyWithoutTargets(p game.Purpose) game.Purpose {
	p.EmptyWhen = game.EmptyWithoutTargets
	return p
}
