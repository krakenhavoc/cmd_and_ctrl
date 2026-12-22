package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// PlainBulletPurposeForTest exposes plainBulletPurpose (#7306).
func PlainBulletPurposeForTest(label string) (*protocol.PurposeView, bool) {
	pv, _, _, ok := plainBulletPurpose(label)
	return pv, ok
}
