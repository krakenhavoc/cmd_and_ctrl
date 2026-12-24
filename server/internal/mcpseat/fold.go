package mcpseat

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fold.go — #4737: one card's moves that differ only in which of several
// identical permanents they name are listed once.
//
// Once the binary fetches a cut card in full, a removal spell over a board
// of 296 Treasures is 296 moves, which the board itself prints as one
// entry, "Treasure x296". Listing each would put one window past any
// context budget and tell the agent nothing it can use: the board gives it
// no way to tell those Treasures apart. So the list folds them by the same
// label the board groups permanents under (boardtext.GroupLabel), plus
// everything else the view says of each (sameKey), and the line says how
// many more there are and which numbers they have. Each is still a numbered
// move of the window that act takes, and legal_moves(match: …), which never
// folds, lists them one by one.
//
// #7581: an attack's creature is the move's source, so each one's rows sit
// under a header of its own and the fold above never joins them. foldCreatures
// does: the attack and block rows of creatures nothing in the view tells
// apart share the first one's row.

// uuidPattern finds the instance ids in a move's params and line.
var uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// folder computes fold keys against one view.
type folder struct {
	v  *protocol.GameView
	me string
	nw nameWrapper
	// same maps a battlefield permanent's id to the token every permanent
	// interchangeable with it shares. A face-down permanent has none: two
	// of them look alike, but they are not alike, and the seat may know
	// which is which.
	same map[string]string
	// creatures memoises creatureToken, and links what linksTo says.
	creatures map[string]string
	links     map[string][]string
}

func newFolder(v *protocol.GameView, me string, nw nameWrapper) *folder {
	f := &folder{v: v, me: me, nw: nw, same: map[string]string{}, creatures: map[string]string{}}
	classes := map[string]string{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.InstanceID == "" || (c.FaceDown && !c.FaceVisible) {
			continue
		}
		k := f.sameKey(c)
		if classes[k] == "" {
			classes[k] = "\x01" + strconv.Itoa(len(classes)) + "\x01"
		}
		f.same[c.InstanceID] = classes[k]
	}
	return f
}

// sameKey is equal for two permanents the seat has no way to tell apart.
// The board's label alone is not enough: it leaves out a goad, a
// regeneration shield, an aura on it, and who blocks it (#7599). So the
// whole view of the card and what else in the view points at it count too.
// Its id, its art and where it lies on the table do not, nor which cards
// its abilities could pick: a "sacrifice another creature" leaves out its
// own permanent, so those lists always differ.
func (f *folder) sameKey(c *protocol.CardView) string {
	cp := *c
	cp.ScryfallID, cp.PrintingOverride, cp.BattleX, cp.BattleY = "", nil, nil, nil
	cp.ActivatedAbilities, cp.ManaAbilities = nil, nil
	abilities := asSelf([]any{c.ActivatedAbilities, c.ManaAbilities}, c.InstanceID)
	parts := []string{
		boardtext.GroupLabel(f.v, c, boardOptions(compactZoneCards)),
		asSelf(cp, c.InstanceID),
		uuidPattern.ReplaceAllString(strings.ReplaceAll(abilities, `"self"`, `""`), ""),
	}
	return strings.Join(append(parts, f.linksTo(c.InstanceID)...), "\x00")
}

// key is what a move has in common with every move it folds with: its
// type, kind, player, label, params and line, with each permanent it names
// replaced by that permanent's token. named is false for a move that names
// no foldable permanent, which never folds.
func (f *folder) key(m legal.Move) (key string, named bool) {
	src := m.Source.String()
	swap := func(s string) string {
		return uuidPattern.ReplaceAllStringFunc(s, func(id string) string {
			if tok, ok := f.same[id]; ok && id != src {
				named = true
				return tok
			}
			return id
		})
	}
	params := swap(string(m.Params))
	line := swap(moveLine(0, m, f.v, f.me, f.nw))
	return m.Type + "\x00" + string(m.Kind) + "\x00" + m.Player.String() + "\x00" + m.Label + "\x00" + params + "\x00" + line, named
}

// fold splits a card's moves (idx, indices into moves) into the ones the
// list prints and, for each printed one, the moves folded under it.
func (f *folder) fold(moves []legal.Move, idx []int) (shown []int, under map[int][]int) {
	under = map[int][]int{}
	first := map[string]int{}
	for _, i := range idx {
		k, named := f.key(moves[i])
		if named {
			if r, ok := first[k]; ok {
				under[r] = append(under[r], i)
				continue
			}
			first[k] = i
		}
		shown = append(shown, i)
	}
	return shown, under
}

// foldCreatures takes the rows fold left of each card (lines and under, one
// entry per card) and joins the attack and single-block rows of
// interchangeable creatures: it drops each later creature's row from lines
// and returns, for each row kept, the moves joined to it.
//
// A row that already stands for several targets (two identical
// planeswalkers, or two identical attackers to block) stays with its
// creature. Sending two creatures at one target or one at each is a real
// choice there, and the creature's own row is what says whose numbers are
// whose.
func (f *folder) foldCreatures(w *window, lines [][]int, under []map[int][]int) map[int][]int {
	joined := map[int][]int{}
	first := map[string]int{}
	for g := range lines {
		kept := make([]int, 0, len(lines[g]))
		for _, i := range lines[g] {
			m := w.moves[i]
			if (m.Type == legal.TypeDeclareAttacker || m.Type == legal.TypeDeclareBlocker) && len(under[g][i]) == 0 {
				if tok := f.creatureToken(w, m.Source.String()); tok != "" {
					k := tok + "\x00" + asSelf(m, m.Source.String())
					if r, ok := first[k]; ok {
						joined[r] = append(joined[r], i)
						continue
					}
					first[k] = i
				}
			}
			kept = append(kept, i)
		}
		lines[g] = kept
	}
	return joined
}

// creatureToken is what a creature has in common with every creature whose
// moves it can share a row with, or "" for one that never does. Beside
// being the same permanent to the seat (sameKey), each has the same moves
// in this window, so the same defenders.
func (f *folder) creatureToken(w *window, id string) string {
	if tok, ok := f.creatures[id]; ok {
		return tok
	}
	tok := ""
	if c, _ := findCard(f.v, id); c != nil && f.same[id] != "" && !c.FaceDown && len(cutsBySource(w.cuts)[id]) == 0 {
		parts := []string{f.same[id]}
		for _, m := range w.moves {
			if m.Source.String() == id {
				parts = append(parts, asSelf(m, id))
			}
		}
		tok = strings.Join(parts, "\x00")
	}
	f.creatures[id] = tok
	return tok
}

// asSelf is x as JSON with the id written as "self", so two permanents'
// views and moves compare equal when they differ in nothing else.
func asSelf(x any, id string) string {
	b, err := json.Marshal(x)
	if err != nil {
		return id // equal to nothing else
	}
	return strings.ReplaceAll(string(b), id, "self")
}

// linksTo is everything else in the view that points at a permanent: what
// is attached to it, paired with it, exiled with it or crewed by it, and
// each stack item and waiting trigger that names it. The card's own view
// says none of it.
func (f *folder) linksTo(id string) []string {
	if f.links == nil {
		f.links = map[string][]string{}
		link := func(to, what, by string) {
			if to != "" && to != by {
				f.links[to] = append(f.links[to], what+" "+by)
			}
		}
		eachCard(f.v, func(c *protocol.CardView, _ string) bool {
			if c.AttachedTo != nil {
				link(c.AttachedTo.ID, "attached", c.InstanceID)
			}
			link(c.ExiledWith, "exiled with", c.InstanceID)
			link(c.PairedWith, "paired", c.InstanceID)
			link(c.AttackingTarget, "attacked", c.InstanceID)
			link(c.BlockingTarget, "blocked", c.InstanceID)
			for _, to := range c.BlockingTargets {
				link(to, "blocked", c.InstanceID)
			}
			for _, to := range c.CrewedBy {
				link(to, "crews", c.InstanceID)
			}
			for _, to := range c.SaddledBy {
				link(to, "saddles", c.InstanceID)
			}
			return true
		})
		for _, items := range [][]protocol.StackItemView{f.v.StackItems, f.v.PendingTriggers} {
			for _, it := range items {
				link(it.SourceCardID, "source of", it.ID)
				for _, t := range it.Targets {
					link(t.ID, "target of", it.ID)
				}
				for to, n := range it.Distribution {
					link(to, "gets "+strconv.Itoa(n)+" of", it.ID)
				}
			}
		}
		for _, d := range f.v.DelayedTriggers {
			link(d.Source, "source of", d.ID)
			for _, to := range d.Cards {
				link(to, "named by", d.ID)
			}
		}
		for _, l := range f.links {
			sort.Strings(l)
		}
	}
	return f.links[id]
}

// lines is how many lines a card's moves take once folded.
func (f *folder) lines(moves []legal.Move) int {
	idx := make([]int, len(moves))
	for i := range idx {
		idx[i] = i
	}
	shown, _ := f.fold(moves, idx)
	n := len(shown)
	for _, r := range f.targetRows(moves, shown) {
		n -= len(r.moves) - 1
	}
	return n
}

// foldNote is the tail of a line that stands for more moves than its own.
func foldNote(more []int) string {
	return fmt.Sprintf(" [and %d more like it, each naming another identical permanent: %s]", len(more), moveRanges(more))
}

// creatureNote is foldNote for a row foldCreatures joined others to.
func creatureNote(more []int) string {
	return fmt.Sprintf(" [and %d more like it, each with another identical creature: %s]", len(more), moveRanges(more))
}

// moveRanges writes ascending move numbers as runs: "moves 14-308, 312".
func moveRanges(idx []int) string {
	var parts []string
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && idx[j+1] == idx[j]+1 {
			j++
		}
		if j > i {
			parts = append(parts, strconv.Itoa(idx[i])+"-"+strconv.Itoa(idx[j]))
		} else {
			parts = append(parts, strconv.Itoa(idx[i]))
		}
		i = j + 1
	}
	word := "moves "
	if len(idx) == 1 {
		word = "move "
	}
	return word + strings.Join(parts, ", ")
}
