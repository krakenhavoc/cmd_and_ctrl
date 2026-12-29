package testsex

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// footprint_conformance_timothar_10126_test.go — #10126, #10131: Timothar,
// Baron of Bats' "you may pay {1} and exile it. If you do, create a 1/1
// black Bat", paid with a Plains, on a death.

func init() {
	const name = "TimotharPayToExileForABat"
	if _, taken := footprintConformanceCases[name]; taken {
		panic("two conformance cases named " + name)
	}
	footprintConformanceCases[name] = conformanceCase{step: effects.TimotharPayToExileForABat{}, exilesDead: true, board: conformancePlains}
}
