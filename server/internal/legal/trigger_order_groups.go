package legal

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_groups.go is #9519 (trig124, ADR 0122's fourth
// amendment): the orders an agent seat is offered for a long
// trigger_order prompt.
//
// triggerOrders offers 2n orders of n triggers, each labelled with all n.
// At 320 triggers (80 Soldier tokens beside Soul Warden, Impact Tremors,
// Cathars' Crusade and Marauding Raptor) a legal_moves_request was
// 23.9 MB, 15.8 MB of it labels, and an agent reads an order by its
// label. The bot reads no label and keeps every order. An agent seat, past
// agentTriggerOrderFull triggers, is offered instead the orders of the
// prompt's rows: the triggers of one row (one source's one ability, the
// rows TriggerOrderRowsLocked numbers; or one label, on a prompt with no
// key) kept together in the order collected, and the collected order, its
// reverse, and each row moved first and moved last. That is 2k+2 orders
// for k rows, each labelled by its shape. A prompt whose triggers are all
// of different rows keeps the trigger-level list.

// agentTriggerOrderFull is the most triggers an agent seat's prompt
// offers every trigger-level order for: 32 orders of 16 names at most.
const agentTriggerOrderFull = 16

// triggerOrderGroups is a prompt's triggers by row: of[i] is trigger i's
// row, 0-based in first-appearance order, and names[r] row r's name.
type triggerOrderGroups struct {
	of    []int
	names []string
	sizes []int
}

// groupTriggerOrder groups prompt c's triggers ids by row, nil when no
// two triggers share one. Caller holds g's read lock.
func groupTriggerOrder(g *game.Game, c *game.PendingChoice, ids []uuid.UUID) *triggerOrderGroups {
	base := triggerOrderBaseNames(g, ids)
	keys := make([]string, len(ids))
	if rows := g.TriggerOrderRowsLocked(c); len(rows) == len(ids) {
		for i, r := range rows {
			keys[i] = fmt.Sprintf("row %d", r)
		}
	} else {
		copy(keys, base)
	}
	gr := &triggerOrderGroups{of: make([]int, len(ids))}
	index := map[string]int{}
	for i, k := range keys {
		r, ok := index[k]
		if !ok {
			r = len(gr.names)
			index[k] = r
			gr.names = append(gr.names, base[i])
			gr.sizes = append(gr.sizes, 0)
		}
		gr.of[i] = r
		gr.sizes[r]++
	}
	if len(gr.names) == len(ids) {
		return nil
	}
	// Two rows with one name (two Soul Wardens) are told apart by the
	// first trigger of each.
	seen := map[string]int{}
	for _, n := range gr.names {
		seen[n]++
	}
	for r, n := range gr.names {
		if seen[n] > 1 {
			gr.names[r] = fmt.Sprintf("%s (from trigger %d)", n, slices.Index(gr.of, r)+1)
		}
	}
	return gr
}

// named is row r's name with its count of triggers: "Soul Warden — you
// gain 1 life (80 triggers)".
func (gr *triggerOrderGroups) named(r int) string {
	if gr.sizes[r] == 1 {
		return gr.names[r]
	}
	return fmt.Sprintf("%s (%d triggers)", gr.names[r], gr.sizes[r])
}

// orders is the row-level orders and their labels: the collected order
// first (so an agent that takes the first is the bot's first), its
// reverse, then each row moved first and moved last, leaving out an order
// already offered.
func (gr *triggerOrderGroups) orders(reason string) ([][]int, []string) {
	n := len(gr.of)
	collected := make([]int, n)
	for i := range collected {
		collected[i] = i
	}
	reversed := make([]int, n)
	for i := range reversed {
		reversed[i] = n - 1 - i
	}
	rows := make([]string, len(gr.names))
	for r := range gr.names {
		rows[r] = gr.named(r)
	}
	orders := [][]int{collected, reversed}
	labels := []string{
		fmt.Sprintf("%s: resolve in the order collected (%d triggers: %s)", reason, n, strings.Join(rows, ", ")),
		fmt.Sprintf("%s: resolve in the reverse of the order collected", reason),
	}
	add := func(order []int, label string) {
		for _, o := range orders {
			if slices.Equal(o, order) {
				return
			}
		}
		orders = append(orders, order)
		labels = append(labels, label)
	}
	for r := range gr.names {
		in, rest := make([]int, 0, gr.sizes[r]), make([]int, 0, n-gr.sizes[r])
		for i, x := range gr.of {
			if x == r {
				in = append(in, i)
			} else {
				rest = append(rest, i)
			}
		}
		add(slices.Concat(in, rest), fmt.Sprintf("%s: resolve %s first, then the rest in the order collected", reason, rows[r]))
		add(slices.Concat(rest, in), fmt.Sprintf("%s: resolve the rest in the order collected, then %s last", reason, rows[r]))
	}
	return orders, labels
}

// runLabel labels any order by its runs of one row, "resolve Soul Warden
// (80 triggers) first, then Impact Tremors (80 triggers)", as the
// remembered order (each row's copies together) reads.
func (gr *triggerOrderGroups) runLabel(reason string, order []int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: resolve ", reason)
	for i := 0; i < len(order); {
		r, j := gr.of[order[i]], i
		for j < len(order) && gr.of[order[j]] == r {
			j++
		}
		if i > 0 {
			b.WriteString(", then ")
		}
		if j-i == 1 {
			b.WriteString(gr.names[r])
		} else {
			fmt.Fprintf(&b, "%s (%d triggers)", gr.names[r], j-i)
		}
		if i == 0 {
			b.WriteString(" first")
		}
		i = j
	}
	return b.String()
}
