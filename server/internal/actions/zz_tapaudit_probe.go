package actions

// LOCAL AUDIT PROBE — not committed (tapaudit7).

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

var CastProbe func(g *game.Game, a Action)

func DispatchRaw(g *game.Game, a Action) error {
	draft := beginLoopStep(g, a)
	err := dispatch(g, a)
	g.SettleResolution()
	g.SettleBlockDeclaration()
	g.SettlePassTurn()
	if err == nil {
		commitLoopStep(g, draft, a)
	}
	g.TendLoopRecording()
	return err
}
