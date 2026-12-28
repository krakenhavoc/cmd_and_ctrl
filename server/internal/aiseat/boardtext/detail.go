package boardtext

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// detail.go is what Options.Detail adds: facts the seat's own frame
// already carries, that a person reads off the table at a glance and that
// the text never said. Nothing here is a recommendation, and nothing is
// derived that the frame does not state, beyond adding numbers up.

// defaultCommanderDamage is CR 903.10a's 21, for a view with no settings.
const defaultCommanderDamage = 21

// maxAbilityText bounds one stack item's printed text.
const maxAbilityText = 400

// gameNotes are the designations that belong to the game, for the turn
// line: the monarch, the initiative, day or night.
func gameNotes(v *protocol.GameView, me string) string {
	var b strings.Builder
	if v.Monarch != "" {
		b.WriteString(" — monarch: " + SeatLabelByID(v, v.Monarch, me))
	}
	if v.Initiative != "" {
		b.WriteString(" — initiative: " + SeatLabelByID(v, v.Initiative, me))
	}
	if v.DayNight != "" {
		b.WriteString(" — " + v.DayNight)
	}
	return b.String()
}

// writeSeatDetail is the lines under a seat's own line.
func writeSeatDetail(b *strings.Builder, v *protocol.GameView, s *protocol.PlayerView, me string, max int, opts Options) {
	var facts []string
	// The land drop is only worth a word on the turn it can be used.
	active := func(p *protocol.PlayerView) bool { return p.ID == s.ID }
	if s.LandDropsPerTurn > 0 && slices.ContainsFunc(v.TurnTakers(v.Turn.ActiveSeat), active) {
		facts = append(facts, fmt.Sprintf("land drops used %d of %d", s.LandsPlayedThisTurn, s.LandDropsPerTurn))
	}
	if ready, all := manaSources(v, s.ID); all > 0 {
		facts = append(facts, fmt.Sprintf("untapped mana sources %d of %d", ready, all))
	}
	if n, power := creatureTotals(v, s.ID); n > 0 {
		facts = append(facts, fmt.Sprintf("creatures %d, total power %d", n, power))
	}
	if s.CitysBlessing {
		facts = append(facts, "has the city's blessing")
	}
	if len(facts) > 0 {
		fmt.Fprintf(b, "  status: %s\n", strings.Join(facts, "; "))
	}
	if cd := commanderDamage(v, s, me, opts.KnownCommanders); cd != "" {
		fmt.Fprintf(b, "  commander damage taken: %s\n", cd)
	}
	if cmd := commandZone(s, me, max, opts); cmd != "" {
		label := "command zone"
		if s.ID == me {
			label = "your command zone"
		}
		fmt.Fprintf(b, "  %s: %s\n", label, cmd)
	}
	if s.ID != me {
		if known := knownCards(s.Hand.Cards); len(known) > 0 {
			fmt.Fprintf(b, "  cards you know in their hand: %s\n", cardNames(known, max, opts))
		}
	}
	if top := knownFromTop(s.Library.Cards); len(top) > 0 {
		fmt.Fprintf(b, "  known top of library (next draw first): %s\n", cardNames(top, max, opts))
	}
	var phased []protocol.CardView
	for i := range v.PhasedOut.Cards {
		if v.PhasedOut.Cards[i].Controller == s.ID {
			phased = append(phased, v.PhasedOut.Cards[i])
		}
	}
	if len(phased) > 0 {
		fmt.Fprintf(b, "  phased out: %s\n", cardNames(phased, max, opts))
	}
	if opts.Exile {
		var exiled []protocol.CardView
		for i := range v.Exile.Cards {
			if v.Exile.Cards[i].Owner == s.ID {
				exiled = append(exiled, v.Exile.Cards[i])
			}
		}
		if len(exiled) > 0 {
			fmt.Fprintf(b, "  exile: %s\n", cardNames(exiled, max, opts))
		}
	}
}

// manaSources counts a seat's permanents with a {T} mana ability, and how
// many could use one now: untapped, not a sick creature, its condition
// met. It counts sources, not mana: a Sol Ring is one.
func manaSources(v *protocol.GameView, seat string) (ready, all int) {
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		taps, usable := false, false
		for j := range c.ManaAbilities {
			m := &c.ManaAbilities[j]
			if !m.TapCost {
				continue
			}
			taps = true
			if !m.ConditionUnmet && !m.Exhausted && !m.AddsNoMana && m.CantActivate == "" {
				usable = true
			}
		}
		if !taps {
			continue
		}
		all++
		if usable && !c.Tapped && (!c.SummoningSick || c.ActivatesAsThoughHaste) {
			ready++
		}
	}
	return ready, all
}

func creatureTotals(v *protocol.GameView, seat string) (n, power int) {
	for i := range v.Battlefield.Cards {
		if c := &v.Battlefield.Cards[i]; c.Controller == seat && isCreatureLine(c.TypeLine) {
			n++
			power += c.Power
		}
	}
	return n, power
}

// commanderDamage is each commander's running total against a seat, worst
// first, with the number that loses the game (CR 903.10a; a table can set
// another).
func commanderDamage(v *protocol.GameView, s *protocol.PlayerView, me string, known map[string]protocol.CardView) string {
	type hit struct {
		name string
		n    int
	}
	var hits []hit
	for id, n := range s.CommanderDamage {
		if n > 0 {
			hits = append(hits, hit{commanderName(v, id, me, known), n})
		}
	}
	if len(hits) == 0 {
		return ""
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].n != hits[j].n {
			return hits[i].n > hits[j].n
		}
		return hits[i].name < hits[j].name
	})
	lethal := defaultCommanderDamage
	if v.Settings != nil && v.Settings.CommanderDamage > 0 {
		lethal = v.Settings.CommanderDamage
	}
	parts := make([]string, len(hits))
	for i, h := range hits {
		parts[i] = fmt.Sprintf("%d from %s", h.n, h.name)
	}
	return fmt.Sprintf("%s (%d from one commander loses the game)", strings.Join(parts, ", "), lethal)
}

// commanderName finds a commander in whichever zone the viewer can see it,
// and says whose it is: two seats can bring the same one.
func commanderName(v *protocol.GameView, id, me string, known map[string]protocol.CardView) string {
	zones := [][]protocol.CardView{v.Battlefield.Cards, v.Stack.Cards, v.Exile.Cards, v.PhasedOut.Cards}
	for i := range v.Seats {
		s := &v.Seats[i]
		zones = append(zones, s.Command.Cards, s.Graveyard.Cards, s.Hand.Cards, s.Library.Cards)
	}
	for _, z := range zones {
		for i := range z {
			if z[i].InstanceID == id && z[i].Name != "" {
				return CardName(&z[i]) + " (" + SeatLabelByID(v, z[i].Owner, me) + "'s)"
			}
		}
	}
	if c, ok := known[id]; ok {
		return CardName(&c) + " (" + SeatLabelByID(v, c.Owner, me) + "'s)"
	}
	return "a commander you can't see now"
}

// commandZone lists a seat's command zone: a commander by name and cost,
// with what its earlier casts from there add (CR 903.8). The seat's own
// cards carry the full description, as its hand's do.
func commandZone(s *protocol.PlayerView, me string, max int, opts Options) string {
	var parts []string
	for i := range s.Command.Cards {
		if i >= max {
			parts = append(parts, moreTail(len(s.Command.Cards)-i, opts))
			break
		}
		c := &s.Command.Cards[i]
		text := CardName(c)
		if s.ID == me {
			text = describeCards([]protocol.CardView{*c}, 1, opts)
		} else if c.ManaCost != "" {
			text += " " + c.ManaCost
		}
		if n := s.CommanderCasts[c.InstanceID]; n > 0 {
			text += fmt.Sprintf(" (cast from here %d time(s): commander tax {%d})", n, 2*n)
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "; ")
}

func knownCards(cards []protocol.CardView) []protocol.CardView {
	var out []protocol.CardView
	for i := range cards {
		if cards[i].Name != "" {
			out = append(out, cards[i])
		}
	}
	return out
}

// knownFromTop is the run of cards the viewer knows from the top of a
// library down, next draw first. The top is the zone's last card. It stops
// at the first unknown one, so a known card's place is never overstated.
func knownFromTop(cards []protocol.CardView) []protocol.CardView {
	var out []protocol.CardView
	for i := len(cards) - 1; i >= 0 && cards[i].Name != ""; i-- {
		out = append(out, cards[i])
	}
	return out
}

// detailPhrases are a permanent's flags the short label leaves out.
func detailPhrases(v *protocol.GameView, c *protocol.CardView, me string) []string {
	var out []string
	if c.AttackingTarget != "" {
		out = append(out, "attacking "+attackedName(v, c, me))
	}
	if ids := blockedIDs(c); len(ids) > 0 {
		names := make([]string, len(ids))
		for i, id := range ids {
			names[i] = nameOfPermanent(v, id)
		}
		out = append(out, "blocking "+strings.Join(names, " and "))
	}
	if len(c.Goaders) > 0 {
		names := make([]string, len(c.Goaders))
		for i, id := range c.Goaders {
			names[i] = SeatLabelByID(v, id, me)
		}
		out = append(out, "goaded by "+strings.Join(names, " and "))
	}
	if c.MustAttack {
		out = append(out, "must attack")
	}
	if c.MustBlock {
		out = append(out, "must block")
	}
	for _, r := range c.Restrictions {
		out = append(out, strings.ReplaceAll(strings.Replace(r, "cant_", "can't ", 1), "_", " "))
	}
	if c.MinBlockers > 1 {
		out = append(out, fmt.Sprintf("needs %d or more blockers", c.MinBlockers))
	}
	if c.RegenerationShields > 0 {
		out = append(out, "regeneration shield x"+strconv.Itoa(c.RegenerationShields))
	}
	var chosen []string
	for _, s := range []string{c.ChosenColor, c.NamedTribe, c.ChosenName, c.ChosenOption} {
		if s != "" {
			chosen = append(chosen, s)
		}
	}
	if len(chosen) > 0 {
		out = append(out, "chosen: "+strings.Join(chosen, ", "))
	}
	return out
}

// attackedName is what an attacker attacks: a seat, or a planeswalker or
// battle and the seat defending it.
func attackedName(v *protocol.GameView, c *protocol.CardView, me string) string {
	if c.AttackingTargetKind == "" || c.AttackingTargetKind == "player" {
		return SeatLabelByID(v, c.AttackingTarget, me)
	}
	name := nameOfPermanent(v, c.AttackingTarget)
	if c.DefendingPlayer != "" {
		name += " (defended by " + SeatLabelByID(v, c.DefendingPlayer, me) + ")"
	}
	return name
}

func blockedIDs(c *protocol.CardView) []string {
	if len(c.BlockingTargets) > 0 {
		return c.BlockingTargets
	}
	if c.BlockingTarget != "" {
		return []string{c.BlockingTarget}
	}
	return nil
}

// writeCombat is the declared attack, one line per player, planeswalker or
// battle attacked: who attacks, who blocks, and the power of the attackers
// that have no blocker against the life or loyalty it is aimed at. It
// states power, not damage: double strike, prevention and triggers are the
// reader's to count.
func writeCombat(b *strings.Builder, v *protocol.GameView, me string) {
	blockers := map[string][]string{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		for _, id := range blockedIDs(c) {
			blockers[id] = append(blockers[id], fmt.Sprintf("%s %d/%d", CardName(c), c.Power, c.Toughness))
		}
	}
	type side struct {
		target    string
		order     []string
		count     map[string]int
		openPower int
	}
	var sides []*side
	byTarget := map[string]*side{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.AttackingTarget == "" {
			continue
		}
		s := byTarget[c.AttackingTarget]
		if s == nil {
			s = &side{target: attackedName(v, c, me), count: map[string]int{}}
			byTarget[c.AttackingTarget] = s
			sides = append(sides, s)
		}
		text := fmt.Sprintf("%s %d/%d", CardName(c), c.Power, c.Toughness)
		if len(c.Abilities) > 0 {
			text += " (" + strings.Join(c.Abilities, " ") + ")"
		}
		if by := blockers[c.InstanceID]; len(by) > 0 {
			text += " blocked by " + strings.Join(by, " and ")
		} else if !c.AssignsNoCombatDamage {
			s.openPower += c.Power
		}
		if s.count[text] == 0 {
			s.order = append(s.order, text)
		}
		s.count[text]++
	}
	if len(sides) == 0 {
		return
	}
	b.WriteString("\nCOMBAT\n")
	for id, s := range byTarget {
		if p := seatByID(v, id); p != nil {
			s.target += fmt.Sprintf(" (%d life)", p.Life)
		}
	}
	for _, s := range sides {
		var parts []string
		hidden := 0
		for i, text := range s.order {
			if i >= DefaultMaxZoneCards {
				hidden += s.count[text]
				continue
			}
			if n := s.count[text]; n > 1 {
				text += fmt.Sprintf(" x%d", n)
			}
			parts = append(parts, text)
		}
		if hidden > 0 {
			parts = append(parts, fmt.Sprintf("… and %d more", hidden))
		}
		fmt.Fprintf(b, "  attacking %s: %s — total power with no blocker: %d\n", s.target, strings.Join(parts, "; "), s.openPower)
	}
}

func seatByID(v *protocol.GameView, id string) *protocol.PlayerView {
	for i := range v.Seats {
		if v.Seats[i].ID == id {
			return &v.Seats[i]
		}
	}
	return nil
}

// stackDetail is what a responder needs of a stack item beyond its name
// and targets: X, modes, how it was cast, whether it can be answered, and
// an ability's printed text (a spell's is one `card` call away).
func stackDetail(v *protocol.GameView, it *protocol.StackItemView) string {
	var notes []string
	if p := seatByID(v, it.AboutPlayer); p != nil {
		notes = append(notes, "for "+p.Name)
	}
	if it.XValue > 0 {
		notes = append(notes, "X = "+strconv.Itoa(it.XValue))
	}
	if len(it.ModeLabels) > 0 {
		notes = append(notes, "chosen: "+strings.Join(it.ModeLabels, " / "))
	}
	if it.AltCost != "" {
		notes = append(notes, "cast with "+strings.ReplaceAll(it.AltCost, "_", " "))
	}
	if it.IsCopy {
		notes = append(notes, "a copy")
	}
	if it.CantBeCountered {
		notes = append(notes, "can't be countered")
	}
	if it.SplitSecond {
		notes = append(notes, "split second")
	}
	out := ""
	if len(notes) > 0 {
		out = " (" + strings.Join(notes, "; ") + ")"
	}
	if text := strings.Join(strings.Fields(it.AbilityText), " "); text != "" {
		if r := []rune(text); len(r) > maxAbilityText {
			text = string(r[:maxAbilityText-1]) + "…"
		}
		out += " — text: " + text
	}
	return out
}
