package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_shield.go is Config.HasteMoveKeepsShield (#7283, #3615 data28): the
// move equip_haste.go prices (a haste Equipment onto a summoning-sick
// creature, Config.EquipHasteToFresh) is charged what the old host loses
// when the Equipment leaves it.
//
// equipHasteValue priced the move by the new host's attack alone. A
// 2/2 Zombie token's attack (+0.60) then took Lightning Greaves off
// Atraxa, Praetors' Voice, and her shroud with it (data28, wide 53102 B,
// turn 10). The same happened to Yuriko (53106 B), Kynaios and Tiro
// (53108 A), Dragonlord Ojutai (3-seat 56110 A) and Grumgully under
// Swiftfoot Boots (curated 52210 A): five of the eight games roll-up 33
// turned from today's bot to the pin.
//
// With the switch the old host is priced as the board prices it
// (Weights.CreatureValue) with and without the keywords the Equipment's
// static rows grant ("Equipped creature has hexproof and haste.",
// "Attached creature has haste and shroud."), and the difference comes
// off the attack. Ureni keeps its protection from white and black when
// Greaves goes to Teval (judged-c442010a-1551-s2), so that move, worth
// +2.52 against a loss of 1.10, is still made. The view does not say
// whether a keyword is the host's own or granted, so a host with its own
// copy of a granted keyword is charged for it too. Off, as the arena's
// `heuristic-hastemovebare`, the move keeps the attack's price alone.

// equipGrantedKeywords is the keywords src's static rows give the
// creature it is attached to, lowercased ("hexproof", "haste").
func equipGrantedKeywords(src *protocol.CardView) []string {
	var out []string
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		l := strings.ToLower(strings.TrimSpace(r.Label))
		var rest string
		for _, pre := range []string{"equipped creature has ", "attached creature has "} {
			if after, ok := strings.CutPrefix(l, pre); ok {
				rest = after
				break
			}
		}
		if rest == "" {
			continue
		}
		rest = strings.TrimSuffix(rest, ".")
		rest = strings.ReplaceAll(rest, ", and ", ", ")
		rest = strings.ReplaceAll(rest, " and ", ", ")
		for _, kw := range strings.Split(rest, ",") {
			if kw = strings.TrimSpace(kw); kw != "" {
				out = append(out, kw)
			}
		}
	}
	return out
}

// hostGrantLoss is what host's board value loses when src, attached to
// it, leaves: its value as it is less its value without src's granted
// keywords. Zero when src grants none of host's keywords.
func hostGrantLoss(w Weights, src, host *protocol.CardView) float64 {
	grants := equipGrantedKeywords(src)
	if len(grants) == 0 {
		return 0
	}
	bare := *host
	bare.Abilities = nil
	removed := false
	left := append([]string(nil), grants...)
	for _, a := range host.Abilities {
		k := strings.ToLower(strings.TrimSpace(a))
		hit := -1
		for i, g := range left {
			if g == k {
				hit = i
				break
			}
		}
		if hit >= 0 {
			left = append(left[:hit], left[hit+1:]...)
			removed = true
			continue
		}
		bare.Abilities = append(bare.Abilities, a)
	}
	if !removed {
		return 0
	}
	if d := w.CreatureValue(host) - w.CreatureValue(&bare); d > 0 {
		return d
	}
	return 0
}
