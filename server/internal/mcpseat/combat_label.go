package mcpseat

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_label.go — #7599: the server's label of a block names the
// attacker and the blocker by name alone. With two Hullbreaker Horrors
// attacking and one blocked, two different moves read the same.

// combatLabel is an attack's or a block's label, saying who already blocks
// the attacker, and the notes that go with it: which permanent is meant,
// when another attacker (or another thing to attack) has the same name.
// Any other move's label comes back unchanged. The label is the bots' too,
// so this is done here and not in the enumerator.
func combatLabel(v *protocol.GameView, m legal.Move) (label string, notes []string) {
	label = m.Label
	switch m.Type {
	case legal.TypeDeclareAttacker:
		var p attackMoveParams
		if json.Unmarshal(m.Params, &p) != nil {
			return label, nil
		}
		if c := onBattlefield(v, p.Target); c != nil && sharesName(v, c, func(*protocol.CardView) bool { return true }) {
			notes = append(notes, "defender ["+p.Target+"]")
		}
	case legal.TypeDeclareBlocker, legal.TypeDeclareBlockers:
		for _, id := range blockedBy(m) {
			c := onBattlefield(v, id)
			if c == nil {
				continue
			}
			name := boardtext.CardName(c)
			if by := blockersOf(v, id); by != "" {
				if rest, ok := strings.CutPrefix(label, "Block "+name+" with "); ok {
					label = "Block " + name + " (already blocked by " + by + ") with " + rest
				} else {
					notes = append(notes, name+" is already blocked by "+by)
				}
			}
			if sharesName(v, c, func(o *protocol.CardView) bool { return o.AttackingTarget != "" }) {
				notes = append(notes, "attacker ["+id+"]")
			}
		}
	}
	return label, notes
}

// blockedBy is the attackers a block move blocks, each once.
func blockedBy(m legal.Move) []string {
	type pair struct {
		Attacker string `json:"attacker"`
	}
	var p struct {
		pair
		Blocks []pair `json:"blocks"`
	}
	if json.Unmarshal(m.Params, &p) != nil {
		return nil
	}
	var out []string
	for _, b := range append([]pair{p.pair}, p.Blocks...) {
		if b.Attacker != "" && !slices.Contains(out, b.Attacker) {
			out = append(out, b.Attacker)
		}
	}
	return out
}

// blockersOf names the creatures blocking an attacker, "Pest x2, Bear", or
// "" for none.
func blockersOf(v *protocol.GameView, attacker string) string {
	var names []string
	count := map[string]int{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.BlockingTarget != attacker && !slices.Contains(c.BlockingTargets, attacker) {
			continue
		}
		name := boardtext.CardName(c)
		if count[name]++; count[name] == 1 {
			names = append(names, name)
		}
	}
	for i, name := range names {
		if n := count[name]; n > 1 {
			names[i] = fmt.Sprintf("%s x%d", name, n)
		}
	}
	return strings.Join(names, ", ")
}

func onBattlefield(v *protocol.GameView, id string) *protocol.CardView {
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.InstanceID == id {
			return c
		}
	}
	return nil
}

// sharesName reports whether another permanent that among keeps goes by
// c's name.
func sharesName(v *protocol.GameView, c *protocol.CardView, among func(*protocol.CardView) bool) bool {
	for i := range v.Battlefield.Cards {
		o := &v.Battlefield.Cards[i]
		if o.InstanceID != c.InstanceID && among(o) && boardtext.CardName(o) == boardtext.CardName(c) {
			return true
		}
	}
	return false
}
