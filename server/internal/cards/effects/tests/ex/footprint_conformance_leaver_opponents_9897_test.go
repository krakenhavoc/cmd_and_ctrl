package testsex

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// footprint_conformance_leaver_opponents_9897_test.go — #9897: Bounty
// Board's "each of its controller's opponents draws a card and gains 2
// life", from an opponent's creature leaving.

func init() {
	const name = "EachOpponentOfTheLeaverDrawsAndGains"
	if _, taken := footprintConformanceCases[name]; taken {
		panic("two conformance cases named " + name)
	}
	footprintConformanceCases[name] = conformanceCase{step: effects.EachOpponentOfTheLeaverDrawsAndGains{N: 1, Life: 2}, left: true}
}
