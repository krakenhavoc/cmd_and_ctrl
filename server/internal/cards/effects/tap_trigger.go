package effects

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tap_trigger.go sets TargetPurpose.Taps (#7627) on the triggered rows
// whose label says that all they do to their one target is tap it:
// "Gustcloak Cavalier — you may tap target creature", "Merrow Reejerey —
// tap or untap target permanent". Over a hundred rows say it that way, so
// the registry reads it once here instead of every card declaring it. A
// label that goes on ("tap and stun target creature", "…, it deals damage")
// says nothing here, and a row that declares its targets is left alone.
//
// TestTapTriggersDeclareTheirTaps (internal/cards/coverage) holds the
// result to the printed card both ways. A card whose label is worded
// otherwise wraps its row in TapsItsTargets or TapsOrUntapsItsTargets.

// tapLabelEffect is what a row label's effect does to its target, empty
// when it isn't only a tap.
func tapLabelEffect(label string) game.TapEffect {
	_, text, ok := strings.Cut(label, "— ")
	if !ok {
		return ""
	}
	// A closing note names the trigger's word: "(heroic)", "(landfall)".
	if i := strings.LastIndex(text, " ("); i > 0 && strings.HasSuffix(text, ")") {
		text = text[:i]
	}
	// What leads up to the tap is a condition or an ability word
	// ("kicked, tap up to two target creatures", "Valiant: tap target
	// creature an opponent controls"), or something done to nobody's
	// target.
	text = strings.ToLower(strings.TrimSpace(text))
	at := strings.LastIndex(text, "tap ")
	if i := strings.LastIndex(text, "tap or untap "); i >= 0 {
		at = i
	}
	if at < 0 {
		return ""
	}
	lead := strings.TrimSuffix(text[:at], "you may ")
	if lead != "" && !strings.HasSuffix(lead, ": ") && !strings.HasSuffix(lead, ", ") {
		return ""
	}
	text = strings.TrimPrefix(text[at:], "tap ")
	effect := game.TapEffectTap
	if rest, untaps := strings.CutPrefix(text, "or untap "); untaps {
		text, effect = rest, game.TapEffectTapOrUntap
	}
	for _, n := range []string{"up to one ", "up to two ", "up to three ", "two "} {
		text = strings.TrimPrefix(text, n)
	}
	text = strings.TrimPrefix(text, "other ")
	if !strings.HasPrefix(text, "target ") || strings.ContainsAny(text, ",;:—.()") || strings.Contains(text, " and ") {
		return ""
	}
	return effect
}

// classifyTapTriggers declares the tap on each such row of a definition.
func classifyTapTriggers(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		t := &d.Triggered[i]
		if t.Modes != nil || len(t.Purpose.Targets.List()) > 0 || (t.Targets == nil && t.TargetsFrom == nil) {
			continue
		}
		if e := tapLabelEffect(t.Key); e != "" {
			t.Purpose.Targets = game.ForTargets(game.TargetPurpose{Taps: e})
		}
	}
}
