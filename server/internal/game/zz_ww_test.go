package game

import "testing"

func TestZZWeirdedAlonePaysTwo(t *testing.T) {
	g, p := neighbourTable(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testNeighbourWeirdedIsland)
	err := castAutoTapped(g, p, "{1}{G}")
	t.Logf("err=%v pool=%v", err, p.ManaPool)
}
