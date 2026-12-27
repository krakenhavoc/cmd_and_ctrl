package lobby

import (
	"fmt"
	"strings"
)

// freeBotName is the name a new bot takes at a table where players are
// already seated: want, unless somebody there has it. The lobby numbers
// its bots by how many it has added, which repeats a number once one has
// been removed, and two seats called "Bot 3" cannot be told apart in the
// log, on the board or in the result (#8857).
//
// A taken "Bot N" becomes the lowest free "Bot N"; any other taken name
// gets a number after it. Names compare without case, as people read them.
func freeBotName(players []SeatInfo, want string) string {
	taken := func(name string) bool {
		for _, p := range players {
			if strings.EqualFold(strings.TrimSpace(p.Name), name) {
				return true
			}
		}
		return false
	}
	if !taken(want) {
		return want
	}
	base, first := want, 2
	if isNumberedBot(want) {
		base, first = "Bot", 1
	}
	for n := first; ; n++ {
		suffix := fmt.Sprintf(" %d", n)
		name := trimToLimit(base, 40-len(suffix)) + suffix
		if !taken(name) {
			return name
		}
	}
}

// isNumberedBot reports whether name is one the lobby made up: "Bot"
// and a number.
func isNumberedBot(name string) bool {
	num, ok := strings.CutPrefix(name, "Bot ")
	return ok && num != "" && strings.Trim(num, "0123456789") == ""
}
