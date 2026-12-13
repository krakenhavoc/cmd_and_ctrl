// Package pinned is the heuristic bot seat frozen at one develop
// commit (Commit): Layer A (pinned/rules) around Layer B
// (pinned/heuristic), assembled the way tiers.New assembles today's
// heuristic tier. It is the fixed opponent of `boteval strength`
// (#3615): today's heuristic is measured against it, seat for seat,
// so improvements from several branches add up in one number and a
// regression shows as a fall below it.
//
// Nothing under this directory is edited by hand except this file.
// scripts/pin-heuristic.sh regenerates the two subpackages from a
// commit; see docs/bot-testing.md, "Strength against the pinned
// baseline", for when to re-pin.
//
// Like every policy package under aiseat/, it never imports
// internal/game (ADR 0033 §3): the copies are of packages that never
// did.
package pinned

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned/rules"
)

// Name is the policy name a pinned seat reports, and the arena
// contestant that seats it.
const Name = "heuristic-pinned"

// Seat is one pinned seat: the policy, and its Layer A meter.
type Seat struct {
	Policy aiseat.Policy
	meter  *rules.Meter
}

// New builds a pinned heuristic seat at the frozen commit's default
// tuning.
func New() Seat {
	m := &rules.Meter{}
	f := rules.NewFilter(heuristic.New(), m)
	f.Tier = Name
	return Seat{Policy: f, meter: m}
}

// MeterJSON is the seat's Layer A tally, as the JSON of the frozen
// rules.MeterStats. The caller decodes it into today's type: the
// frozen package's type is a different Go type with (so far) the same
// fields, and JSON is the one bridge that survives a field being added
// on either side.
func (s Seat) MeterJSON() []byte {
	if s.meter == nil {
		return nil
	}
	b, err := json.Marshal(s.meter.Stats())
	if err != nil {
		return nil
	}
	return b
}
