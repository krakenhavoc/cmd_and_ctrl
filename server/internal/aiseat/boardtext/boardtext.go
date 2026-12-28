// Package boardtext renders a seat's filtered view of the table as the
// plain text the bot's prompt and (ADR 0122 §5) the MCP seat's compact
// view both carry: the turn line, each seat with its zones, the stack,
// and the seat's owed choices.
//
// It is the board half of what model.buildDelta used to do, moved here
// so the two readers share one renderer: a fix to one is a fix to the
// other. It is pure. Input is a protocol.GameView that has already been
// through FilterViewFor, so it can only say what the seat may see, and
// the package imports nothing from internal/game, ws, lobby or actions
// (board_imports_test.go holds that). The one engine-adjacent import is
// aiseat/heuristic, for WontUntap, a function of a CardView.
//
// Battlefield lines group identical permanents and, over the zone cap,
// cut tokens and basic lands before anything else and count what they
// cut (battlefieldOf, #2792). Other capped zones end "… and N more".
//
// The text is byte-for-byte what the bot's prompt carried before the
// move, and the model package's prompt tests hold it there.
package boardtext

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// DefaultMaxZoneCards is the zone cap an Options with no MaxZoneCards uses.
const DefaultMaxZoneCards = 24

// UnimplementedNote is the text an agent is given on a card whose
// text the engine does not run, when Options.NoteUnimplemented is set.
const UnimplementedNote = "unimplemented: the engine does not run this card's text"

// Options are the renderer's knobs.
type Options struct {
	// MaxZoneCards caps how much of a zone is listed. Zero or less
	// means DefaultMaxZoneCards.
	MaxZoneCards int
	// NoteUnimplemented spells out the unimplemented flag for a reader
	// that has no primer explaining it (the MCP seat, ADR 0122 §5). The
	// bot leaves it off and keeps its terse "(unimplemented)".
	NoteUnimplemented bool
	// ChoiceIDs prints each owed choice's id beside its kind, the handle
	// the MCP seat's legal_moves(choice) takes (#2794). The bot has no
	// such tool and leaves it off, so its prompt does not grow.
	ChoiceIDs bool
	// MoreHint follows the count in a capped zone's tail ("… and 12
	// more" + MoreHint), naming the tool that shows the rest. The MCP
	// seat sets it; the bot has no such tool and leaves it empty.
	MoreHint string
	// OpponentMaxZoneCards, when above zero, caps an opponent's
	// battlefield at this many GROUPS where MaxZoneCards caps the
	// viewer's own. The cut is the same one (grouping first, then the
	// class order, then an exact "… and N more" tail), so a seat that
	// must shrink the board trims opponents without ever dropping a
	// permanent unannounced (#3123).
	OpponentMaxZoneCards int
	// Detail adds the public facts a decision turns on that the bot's
	// prompt has never carried (detail.go): commander damage and tax,
	// who attacks whom, goad and restrictions, land drops, untapped mana,
	// the text of what is on the stack, known hidden cards. It also puts
	// the stack, the combat and the owed choices above the seats, so a
	// reader that cuts from the end never cuts those. The bot leaves it
	// off: its prompt is held byte for byte, and changing it needs an
	// arena measurement.
	Detail bool
	// Exile lists every seat's face-up exiled cards, not only the ones it
	// may play. Read only with Detail; the MCP seat's full view sets it.
	Exile bool
	// KnownCommanders names commanders by instance id, for commander damage
	// dealt by one that is in no zone the viewer can see now (its owner left
	// the game, a library). Name and Owner are read. Only with Detail.
	KnownCommanders map[string]protocol.CardView
	// OmitOpponentGraveyards prints how many cards an opponent's
	// graveyard holds in place of their names, for a prompt that must
	// fit a small context (ADR 0052 §5).
	OmitOpponentGraveyards bool
}

func (o Options) maxZoneCards() int {
	if o.MaxZoneCards <= 0 {
		return DefaultMaxZoneCards
	}
	return o.MaxZoneCards
}

// Render writes the board for the seat named by seat (a player ID)
// from view alone. The result ends with a newline, so a caller can
// append its own section after a blank line.
func Render(v *protocol.GameView, seat string, opts Options) string {
	me := seat
	max := opts.maxZoneCards()
	var b strings.Builder

	// Number is the ROUND (every seat has had a turn); Seq counts turns.
	// Print both, labelled, in the words the log's step lines use,
	// "Turn 3 (round 2) — …", so a model never reconciles two counts
	// under one name (#2279, #2790). The human client's "T4" is the round.
	if v.Turn.Seq > 0 {
		fmt.Fprintf(&b, "TURN %d (round %d) — %s", v.Turn.Seq, v.Turn.Number, StepName(v.Turn.Step))
	} else {
		fmt.Fprintf(&b, "ROUND %d — %s", v.Turn.Number, StepName(v.Turn.Step))
	}
	// ADR 0188 Decision 10: an added phase (Relentless Assault's combat,
	// a second postcombat main) repeats its step names, so say which
	// one this is: "declare attackers (combat 2)".
	if ph := phaseOrdinalNote(v.Turn); ph != "" {
		fmt.Fprintf(&b, " (%s)", ph)
	}
	// ADR 0059 Decision 13: the round number repeats on an extra turn
	// (CR 500.7), so say so, or a model reads "TURN 3" twice as a
	// replay of the same turn.
	if v.Turn.Extra {
		b.WriteString(" (extra turn)")
	}
	// Under shared team turns both teammates are active (CR 805.4a).
	if active := v.TurnTakers(v.Turn.ActiveSeat); len(active) == 1 {
		fmt.Fprintf(&b, " — active player: %s", seatLabels(active, me))
	} else if len(active) > 1 {
		fmt.Fprintf(&b, " — active players: %s", seatLabels(active, me))
	}
	if ph := seatAt(v, v.Turn.PriorityHolder); ph != nil {
		fmt.Fprintf(&b, " — priority: %s", SeatLabel(ph, me))
	}
	// ADR 0188 Decision 10, #3566: whose turn is next, as the engine
	// decides it (an extra turn, a skip charge, a departed seat), so a
	// model never reads the answer off the seat order.
	if v.Turn.NextSeat != nil {
		if next := v.TurnTakers(*v.Turn.NextSeat); len(next) > 0 {
			fmt.Fprintf(&b, " — next turn: %s", seatLabels(next, me))
		}
	}
	// #3826: the engine's answer to "what does my pass hand over", so a
	// model or the MCP seat weighs a last chance to act before the turn
	// changes. Only the viewer's own frame carries it.
	switch v.Turn.PassHint {
	case protocol.PassHintEndsTurn:
		b.WriteString(" — last priority this turn: passing ends your turn")
	case protocol.PassHintYourTurnNext:
		b.WriteString(" — last priority before your turn: passing starts your turn")
	}
	if opts.Detail {
		b.WriteString(gameNotes(v, me))
	}
	b.WriteByte('\n')
	if opts.Detail {
		writeStack(&b, v, me, opts)
		writeCombat(&b, v, me)
		writeChoices(&b, v, me, opts)
	}

	// Seats, starting with this one.
	order := make([]*protocol.PlayerView, 0, len(v.Seats))
	for i := range v.Seats {
		if v.Seats[i].ID == me {
			order = append(order, &v.Seats[i])
		}
	}
	for i := range v.Seats {
		if v.Seats[i].ID != me {
			order = append(order, &v.Seats[i])
		}
	}
	for _, s := range order {
		b.WriteByte('\n')
		if s.Eliminated {
			fmt.Fprintf(&b, "%s%s — ELIMINATED\n", SeatLabel(s, me), TeamNote(v, s, me))
			continue
		}
		fmt.Fprintf(&b, "%s%s — %d life, %d cards in hand, %d in library",
			SeatLabel(s, me), TeamNote(v, s, me), s.Life, s.Hand.Count, s.Library.Count)
		if len(s.ManaPool) > 0 {
			fmt.Fprintf(&b, ", mana pool %s", manaPoolText(s.ManaPool))
		}
		// ADR 0129 §7: the seat's player counters ("4 energy, 2
		// poison"), so a model seat and the MCP seat see the energy they
		// can pay and the poison they are racing.
		if pc := PlayerCounters(s.Counters); pc != "" {
			fmt.Fprintf(&b, ", %s", pc)
		}
		// ADR 0138 §8: the seat's speed (CR 702.179), so a model seat
		// sees who is close to switching their max-speed abilities on.
		if sp := SpeedPhrase(s.Speed); sp != "" {
			fmt.Fprintf(&b, ", %s", sp)
		}
		// ADR 0057 Decision 6: a seat behind a "can't lose" or "can't
		// win" gate plays by different arithmetic, and the model is
		// told so on the seat line, with the sources.
		if gates := endGateNote(s); gates != "" {
			fmt.Fprintf(&b, ", %s", gates)
		}
		// ADR 0188 Decision 10: a turn this seat owes (Magosi, Eater of
		// Days) changes whose turn comes next and what a spell is worth.
		if s.TurnSkips == 1 {
			b.WriteString(", skips their next turn")
		} else if s.TurnSkips > 1 {
			fmt.Fprintf(&b, ", skips their next %d turns", s.TurnSkips)
		}
		// #2559: Memory Vessel's hand ban changes what this seat can do
		// next, so a model seat is told on the seat line.
		if s.CantPlayFromHand != "" {
			b.WriteString(", CAN'T PLAY CARDS FROM HAND")
		}
		b.WriteByte('\n')
		if opts.Detail {
			writeSeatDetail(&b, v, s, me, max, opts)
		}
		// ADR 0114 §7: one line per emblem, the Ring with its count.
		for _, e := range s.Emblems {
			fmt.Fprintf(&b, "  emblem: %s\n", EmblemLine(e))
		}
		if bf := battlefieldOf(v, s.ID, me, opts); bf != "" {
			fmt.Fprintf(&b, "  battlefield: %s\n", bf)
		}
		if n := len(s.Graveyard.Cards); opts.OmitOpponentGraveyards && s.ID != me && n > 0 {
			fmt.Fprintf(&b, "  graveyard: %d cards, not listed\n", n)
		} else if gy := cardNames(s.Graveyard.Cards, max, opts); gy != "" {
			fmt.Fprintf(&b, "  graveyard: %s\n", gy)
		}
		// #2559: the exiled cards this seat may play (impulse exile,
		// Memory Vessel's seven, Rocco's one), for every seat, since a
		// grant is public.
		if ex := cardNames(playableExileOf(v, s.ID), max, opts); ex != "" {
			fmt.Fprintf(&b, "  may play from exile: %s\n", ex)
		}
		// ADR 0172 §7: a revealed companion is public, so every seat's
		// is shown while it waits outside the game; the seat's own with
		// its text, since it is a card that seat can take.
		if s.Companion != nil {
			describe := cardNames
			if s.ID == me {
				describe = describeCards
			}
			if co := describe([]protocol.CardView{*s.Companion}, max, opts); co != "" {
				fmt.Fprintf(&b, "  companion (outside the game): %s\n", co)
			}
		}
		// ADR 0191 §8: the sideboard is the seat's own to read (the
		// cards an effect can bring in from outside the game); every
		// other seat shows its size, which is all the view gives.
		if s.ID == me {
			if sb := describeCards(s.Sideboard, max, opts); sb != "" {
				fmt.Fprintf(&b, "  your sideboard (outside the game): %s\n", sb)
			}
		} else if s.SideboardCount > 0 {
			fmt.Fprintf(&b, "  sideboard (outside the game): %d cards\n", s.SideboardCount)
		}
		// ADR 0207: a seat's Attraction deck is face down, so every seat,
		// its own included, is a count; the junkyard is public.
		if s.AttractionDeckCount > 0 {
			fmt.Fprintf(&b, "  attraction deck (face down, command zone): %d cards\n", s.AttractionDeckCount)
		}
		if jy := cardNames(s.Junkyard, max, opts); jy != "" {
			fmt.Fprintf(&b, "  junkyard (command zone): %s\n", jy)
		}
		if s.ContraptionDeckCount > 0 {
			fmt.Fprintf(&b, "  contraption deck (face down, command zone): %d cards\n", s.ContraptionDeckCount)
		}
		if s.CrankSprocket > 0 {
			fmt.Fprintf(&b, "  crank counter: sprocket %d\n", s.CrankSprocket)
		}
		if sh := cardNames(s.Scrapheap, max, opts); sh != "" {
			fmt.Fprintf(&b, "  scrapheap (command zone): %s\n", sh)
		}
		if s.ID == me {
			if hand := describeCards(s.Hand.Cards, max, opts); hand != "" {
				fmt.Fprintf(&b, "  your hand: %s\n", hand)
			}
			// Detail prints every seat's command zone with its tax.
			if cmd := describeCards(s.Command.Cards, max, opts); cmd != "" && !opts.Detail {
				fmt.Fprintf(&b, "  your command zone: %s\n", cmd)
			}
		}
	}

	if !opts.Detail {
		writeStack(&b, v, me, opts)
		writeChoices(&b, v, me, opts)
	}
	return b.String()
}

// writeStack is the STACK section, absent for an empty stack.
func writeStack(b *strings.Builder, v *protocol.GameView, me string, opts Options) {
	if len(v.StackItems) > 0 {
		b.WriteString("\nSTACK (bottom first — the last entry resolves next)\n")
		for i := range v.StackItems {
			it := &v.StackItems[i]
			fmt.Fprintf(b, "  %s — %s", StackLabel(it, v), StackOwnership(it, v, me))
			if len(it.Targets) > 0 {
				fmt.Fprintf(b, " — targets: %s", targetList(v, it.Targets, me))
			}
			if opts.Detail {
				b.WriteString(stackDetail(v, it))
			}
			b.WriteByte('\n')
		}
	}
}

// writeChoices is one block per choice the seat owes.
func writeChoices(b *strings.Builder, v *protocol.GameView, me string, opts Options) {
	for i := range v.PendingChoices {
		ch := &v.PendingChoices[i]
		if ch.Chooser != me {
			continue
		}
		fmt.Fprintf(b, "\nYOU OWE A CHOICE: %s", ch.Kind)
		if opts.ChoiceIDs && ch.ID != "" {
			fmt.Fprintf(b, " [id %s]", ch.ID)
		}
		if ch.Reason != "" {
			fmt.Fprintf(b, " — %s", ch.Reason)
		}
		earlier := earlierChoicesText(v, ch.EarlierChoices, me)
		// ADR 0115 decision 4: the one fact the CR 903.9a question
		// carries beyond its card.
		if ch.Kind == "commander_return" && ch.PlayableFromZone {
			b.WriteString(" (you could cast it from where it is now)")
		}
		// #2390: CR 903.9b's question about a commander headed for a
		// hand, which the Reason does not name.
		if ch.Kind == "optional_replacement" && ch.PlayableFromZone {
			b.WriteString(" (if you say no it goes to your hand, where you can cast it without the commander tax)")
		}
		// #3015: why the order was asked, the sentence the browser's
		// prompt shows. The moves name each ordering by its triggers.
		if ch.Kind == "trigger_order" && ch.TriggerOrderWhy != "" {
			fmt.Fprintf(b, " (%s)", ch.TriggerOrderWhy)
		}
		// ADR 0129 §3: what an energy payment asks, beside the energy
		// the seat line already shows.
		if ch.PayEnergy != nil {
			fmt.Fprintf(b, " (pay %d energy)", *ch.PayEnergy)
		}
		if ch.PayLife != nil {
			fmt.Fprintf(b, " (pay %d life)", *ch.PayLife)
		}
		if ch.PayDamage != nil {
			fmt.Fprintf(b, " (take %d damage)", *ch.PayDamage)
		}
		// ADR 0187 §5: an either payment names each way to pay (the
		// moves repeat them by index), so a reader of the board alone
		// sees what the one question offers.
		if len(ch.PayEither) > 0 {
			words := make([]string, 0, len(ch.PayEither))
			for _, o := range ch.PayEither {
				w := o.Words
				if !o.Payable {
					w += " (you can't)"
				}
				words = append(words, w)
			}
			fmt.Fprintf(b, " (pay one of: %s)", strings.Join(words, "; or "))
		}
		if ch.Kind == "pay_unless" && ch.LifeCost > 0 {
			fmt.Fprintf(b, " (also pay %d life)", ch.LifeCost)
			if ch.LifeCostUnpayable {
				b.WriteString(" (life payment unavailable)")
			}
		}
		if ch.Kind == "confirm" && ch.PoisonCost > 0 {
			fmt.Fprintf(b, " (accepting gives you %d poison counters)", ch.PoisonCost)
		}
		if pa := ch.PayAmount; pa != nil {
			writePayAmount(b, pa)
		}
		if ch.Count > 0 && ch.PayAmount == nil {
			fmt.Fprintf(b, " (choose %d)", ch.Count)
		}
		b.WriteByte('\n')
		if earlier != "" {
			fmt.Fprintf(b, "  earlier choices: %s\n", earlier)
		}
	}
}

// earlierChoicesText names prior selectors and their chosen permanents
// from the viewer-filtered battlefield. CardName preserves the public
// face-down object description without exposing its underlying identity.
func earlierChoicesText(v *protocol.GameView, choices []protocol.EarlierChoiceView, me string) string {
	if len(choices) == 0 {
		return ""
	}
	entries := make([]string, 0, len(choices))
	for _, choice := range choices {
		selected := make([]string, 0, len(choice.CardIDs))
		for _, id := range choice.CardIDs {
			selected = append(selected, nameOfPermanent(v, id))
		}
		what := "nothing"
		if len(selected) > 0 {
			what = strings.Join(selected, ", ")
		}
		entries = append(entries, SeatLabelByID(v, choice.PlayerID, me)+" chose "+what)
	}
	return strings.Join(entries, "; ")
}

func nameOfPermanent(v *protocol.GameView, id string) string {
	for i := range v.Battlefield.Cards {
		card := &v.Battlefield.Cards[i]
		if card.InstanceID == id {
			return CardName(card)
		}
	}
	return "a permanent"
}

// writePayAmount describes a pay_amount prompt's answers (ADR 0129 §3
// and its amendment of 2026-10-09): what is paid, the bounds, the card's
// threshold and what each point buys. An energy prompt reads as it
// always has.
func writePayAmount(b *strings.Builder, pa *protocol.PayAmountView) {
	lo := pa.Min
	if lo < 1 {
		lo = 1
	}
	switch pa.Resource {
	case "life":
		fmt.Fprintf(b, " (pay no life, or %d to %d life", lo, pa.Max)
	case "none":
		if pa.NoMax {
			fmt.Fprintf(b, " (choose a number, %d or more", pa.Min)
		} else {
			fmt.Fprintf(b, " (choose a number from %d to %d", pa.Min, pa.Max)
		}
	default:
		fmt.Fprintf(b, " (pay nothing, or %d to %d energy", lo, pa.Max)
	}
	if pa.Goal > 0 {
		fmt.Fprintf(b, "; %d reaches the card's threshold", pa.Goal)
	}
	if pa.SelfDamage {
		b.WriteString("; you are dealt the same amount")
	}
	switch pa.Resource {
	case "life":
		fmt.Fprintf(b, "; one life is one point of %s)", pa.Unit)
	case "none":
		fmt.Fprintf(b, "; each point is one point of %s)", pa.Unit)
	default:
		fmt.Fprintf(b, "; one energy is one point of %s)", pa.Unit)
	}
}

// battlefieldOf lists one seat's permanents, identical ones grouped.
//
// Two permanents are identical when PermanentLabel renders them the same:
// name, P/T, tapped, sick, damage, counters, attacking, blocking and the
// rest of the flags. So 23 untapped Plants with four +1/+1 counters are
// one "Plant 4/5 (4 +1/+1) x23", and a tapped one among them is a second
// entry (#2792). Groups keep the order their first member entered.
//
// Over MaxZoneCards groups, entries are cut and the line says exactly how
// many permanents went: "… and 12 more (hint)". Nothing is dropped
// silently. The cut order protects what a decision turns on. Kept first:
// anything that is neither a token nor a land (creatures, planeswalkers,
// artifacts, enchantments); then non-basic lands; then tokens and basic
// lands, the bulk. Within a class the group that arrived most recently
// stays, since the newest permanents are the ones a player just made. The
// kept groups print in their original battlefield order.
func battlefieldOf(v *protocol.GameView, seat, viewer string, opts Options) string {
	type group struct {
		label string
		n     int
		class int // 0 token or basic land, 1 non-basic land, 2 the rest
		last  int // battlefield index of the newest member
	}
	var groups []*group
	byLabel := map[string]*group{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		label := permanentLabelWith(c, opts, labelPhrases(v, c, viewer, opts))
		g := byLabel[label]
		if g == nil {
			g = &group{label: label, class: permanentClass(c)}
			byLabel[label] = g
			groups = append(groups, g)
		}
		g.n++
		g.last = i
	}
	keep := make([]bool, len(groups))
	max := opts.maxZoneCards()
	if seat != viewer && opts.OpponentMaxZoneCards > 0 {
		max = opts.OpponentMaxZoneCards
	}
	if len(groups) > max {
		rank := make([]int, len(groups))
		for i := range rank {
			rank[i] = i
		}
		sort.SliceStable(rank, func(x, y int) bool {
			gx, gy := groups[rank[x]], groups[rank[y]]
			if gx.class != gy.class {
				return gx.class > gy.class
			}
			return gx.last > gy.last
		})
		for _, i := range rank[:max] {
			keep[i] = true
		}
	} else {
		for i := range keep {
			keep[i] = true
		}
	}
	var parts []string
	cut := 0
	for i, g := range groups {
		if !keep[i] {
			cut += g.n
			continue
		}
		if g.n > 1 {
			parts = append(parts, fmt.Sprintf("%s x%d", g.label, g.n))
		} else {
			parts = append(parts, g.label)
		}
	}
	if cut > 0 {
		parts = append(parts, moreTail(cut, opts))
	}
	return strings.Join(parts, ", ")
}

// moreTail is the exact-count tail every capped zone ends with.
func moreTail(n int, opts Options) string {
	return fmt.Sprintf("… and %d more%s", n, opts.MoreHint)
}

// permanentClass ranks a permanent for the battlefield cut: 2 survives
// longest, 0 goes first.
func permanentClass(c *protocol.CardView) int {
	land := strings.Contains(c.TypeLine, "Land")
	switch {
	case c.IsToken, land && strings.Contains(c.TypeLine, "Basic"):
		return 0
	case land:
		return 1
	}
	return 2
}

func PermanentLabel(c *protocol.CardView, opts Options) string {
	return permanentLabelWith(c, opts, nil)
}

// GroupLabel is the label the battlefield line groups a permanent under:
// permanents of one controller with the same label print once, as
// "Treasure x3". A reader that folds moves naming such permanents (the
// MCP seat, #4737) groups by this same text, so it never merges two
// permanents the board tells apart.
func GroupLabel(v *protocol.GameView, c *protocol.CardView, opts Options) string {
	return permanentLabelWith(c, opts, labelPhrases(v, c, "", opts))
}

// labelPhrases is what the label says beyond the card's own fields.
func labelPhrases(v *protocol.GameView, c *protocol.CardView, me string, opts Options) []string {
	out := relationPhrases(v, c)
	if opts.Detail {
		out = append(out, detailPhrases(v, c, me)...)
	}
	return out
}

// permanentLabelWith is PermanentLabel plus relation phrases the view
// alone can answer ("attached to X", "exiling Y"), appended last.
func permanentLabelWith(c *protocol.CardView, opts Options, extra []string) string {
	var b strings.Builder
	b.WriteString(CardName(c))
	if isCreatureLine(c.TypeLine) {
		fmt.Fprintf(&b, " %d/%d", c.Power, c.Toughness)
	}
	var flags []string
	if c.Tapped {
		flags = append(flags, "tapped")
	}
	if heuristic.WontUntap(c) {
		flags = append(flags, "won't untap")
	}
	if c.SummoningSick {
		flags = append(flags, "sick")
	}
	if c.DamageMarked > 0 {
		flags = append(flags, strconv.Itoa(c.DamageMarked)+" damage")
	}
	if c.AttackingTarget != "" && !opts.Detail {
		flags = append(flags, "attacking")
	}
	if c.BlockingTarget != "" && !opts.Detail {
		flags = append(flags, "blocking")
	}
	if c.IsCommander {
		flags = append(flags, "commander")
	}
	if c.RingBearer {
		// ADR 0114 §7: whose Ring-bearer it is, is its controller.
		flags = append(flags, "Ring-bearer")
	}
	if len(c.AttractionLights) > 0 {
		// ADR 0207, CR 717.1: the numbers a roll to visit must match.
		lit := make([]string, len(c.AttractionLights))
		for i, n := range c.AttractionLights {
			lit[i] = strconv.Itoa(n)
		}
		flags = append(flags, "lit "+strings.Join(lit, ", "))
	}
	if c.Sprocket > 0 {
		// A Contraption's sprocket: it may be cranked when its
		// controller's crank counter moves there.
		flags = append(flags, "sprocket "+strconv.Itoa(c.Sprocket))
	}
	if c.Suspected {
		// CR 701.60: the menace and the can't-block are in the ability
		// list and the restriction, but the word is what the table says.
		flags = append(flags, "suspected")
	}
	if c.Unimplemented {
		if opts.NoteUnimplemented {
			flags = append(flags, UnimplementedNote)
		} else {
			flags = append(flags, "unimplemented")
		}
	}
	flags = append(flags, sortedCounters(c.Counters)...)
	if len(c.Abilities) > 0 {
		flags = append(flags, strings.Join(c.Abilities, " "))
	}
	flags = append(flags, extra...)
	if len(flags) > 0 {
		b.WriteString(" (" + strings.Join(flags, ", ") + ")")
	}
	return b.String()
}

// EmblemLine renders one emblem for the board text: its label and its
// current text, and for the Ring how many times it has tempted ("The
// Ring (tempted 3 times): …"). The text's line breaks become spaces.
func EmblemLine(e protocol.EmblemView) string {
	label := e.Label
	if e.Level > 0 {
		times := "times"
		if e.Level == 1 {
			times = "time"
		}
		label = fmt.Sprintf("%s (tempted %d %s)", label, e.Level, times)
	}
	if e.Text == "" {
		return label
	}
	return label + ": " + strings.ReplaceAll(e.Text, "\n", " ")
}

// sortedCounters renders counters deterministically. Map iteration
// order is randomised in Go, and an unsorted render would change the
// prompt bytes between two identical boards — noise in the log, and a
// cache miss if any of this ever moved into the static block.
func sortedCounters(m map[string]int) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%d %s", m[k], k))
	}
	return out
}

func describeCards(cards []protocol.CardView, max int, opts Options) string {
	noteUnimplemented := opts.NoteUnimplemented
	var parts []string
	for i := range cards {
		if len(parts) >= max {
			parts = append(parts, moreTail(len(cards)-i, opts))
			break
		}
		c := &cards[i]
		s := CardName(c)
		if c.ManaCost != "" {
			s += " " + c.ManaCost
		}
		if c.TypeLine != "" {
			s += " — " + c.TypeLine
		}
		// 0/0 is left out: it is also how a size the wire can't state (a
		// printed star) reads.
		if opts.Detail && isCreatureLine(c.TypeLine) && (c.Power != 0 || c.Toughness != 0) {
			s += fmt.Sprintf(" %d/%d", c.Power, c.Toughness)
		}
		if c.Unimplemented {
			if noteUnimplemented {
				s += " (" + UnimplementedNote + ")"
			} else {
				s += " (unimplemented)"
			}
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, "; ")
}

func cardNames(cards []protocol.CardView, max int, opts Options) string {
	var parts []string
	for i := range cards {
		if len(parts) >= max {
			parts = append(parts, moreTail(len(cards)-i, opts))
			break
		}
		parts = append(parts, CardName(&cards[i]))
	}
	return strings.Join(parts, ", ")
}

// CardName respects the view's own redaction. A face-down card the
// seat may not look at arrives with no name, and the prompt says so
// rather than inventing one.
//
// ADR 0069: the question is `face_visible` — the rules permission to
// look at the face (CR 406.3a, CR 702.143d, CR 708.5) — not
// `known_by_you`. They agree on the wire today, but naming the
// permission is what stops a bot reading a hidden face if they ever
// come apart, and it is what makes a face-down PERMANENT read as the
// public CR 708.2 object it is: "a face-down 2/2" to the table, not
// the card under it even to its own controller, who sees the card in
// their client but is playing against an object with no name.
func CardName(c *protocol.CardView) string {
	if c.IsFaceDownPermanent() {
		return "a face-down 2/2 creature"
	}
	if c.FaceDown && !c.FaceVisible {
		return "a face-down card"
	}
	if c.Name == "" {
		return "an unknown card"
	}
	return c.Name
}

func isCreatureLine(t string) bool { return strings.Contains(strings.ToLower(t), "creature") }

func StepName(step string) string { return strings.ReplaceAll(step, "_", " ") }

// phaseOrdinalNote names the phase in progress when it is not the first
// of its family this turn: "combat 2", "main 3" (CR 505.1b counts the
// precombat and postcombat main phases as one family). Empty for the
// first of each, which is every ordinary turn. The family comes from
// Phase, and from Step for a view that does not carry it.
func phaseOrdinalNote(t protocol.TurnView) string {
	if t.PhaseOrdinal <= 1 {
		return ""
	}
	family := ""
	switch t.Phase {
	case "combat":
		family = "combat"
	case "precombat_main", "postcombat_main":
		family = "main"
	case "beginning":
		family = "beginning"
	case "ending":
		family = "ending"
	default:
		switch t.Step {
		case "begin_combat", "declare_attackers", "declare_blockers", "first_strike_damage", "combat_damage", "last_strike_damage", "end_combat":
			family = "combat"
		case "precombat_main", "postcombat_main":
			family = "main"
		case "untap", "upkeep", "draw":
			family = "beginning"
		case "end", "cleanup":
			family = "ending"
		}
	}
	if family == "" {
		return ""
	}
	return fmt.Sprintf("%s %d", family, t.PhaseOrdinal)
}

func seatAt(v *protocol.GameView, i int) *protocol.PlayerView {
	if i < 0 || i >= len(v.Seats) {
		return nil
	}
	return &v.Seats[i]
}

func SeatLabel(s *protocol.PlayerView, me string) string {
	if s == nil {
		return "?"
	}
	name := s.Name
	if name == "" {
		name = "seat " + strconv.Itoa(s.Seat)
	}
	if s.ID == me {
		return name + " (YOU)"
	}
	return name
}

// TeamNote is what a seat's line adds at a table with teams (#9630): " [team
// 1, your teammate, emperor]". It is empty at every other table, Star's
// included, whose allies are opponents (ADR 0252 §2).
func TeamNote(v *protocol.GameView, s *protocol.PlayerView, me string) string {
	if s.Team == 0 {
		return ""
	}
	note := " [team " + strconv.Itoa(s.Team)
	if v.IsTeammate(me, s) {
		note += ", your teammate"
	}
	if s.Emperor {
		note += ", emperor"
	}
	return note + "]"
}

// seatLabels is SeatLabel for several seats, "Ann, Bo (YOU)".
func seatLabels(seats []*protocol.PlayerView, me string) string {
	names := make([]string, len(seats))
	for i, s := range seats {
		names[i] = SeatLabel(s, me)
	}
	return strings.Join(names, ", ")
}

func SeatLabelByID(v *protocol.GameView, id, me string) string {
	for i := range v.Seats {
		if v.Seats[i].ID == id {
			return SeatLabel(&v.Seats[i], me)
		}
	}
	return "someone"
}

// StackOwnership is who a stack item belongs to, as the prompt says it.
// A spell is "cast by X" (CR 601); an activated ability is "activated by
// X" (CR 602) and a triggered one "triggered, controlled by X" (CR 603),
// since nobody casts an ability (#2279). A spell another player took on
// the stack (ADR 0104) is "controlled by X (cast by Y)" — the model has to
// know that it now acts for X, and that Y is who lost it.
func StackOwnership(it *protocol.StackItemView, v *protocol.GameView, me string) string {
	ctl := SeatLabelByID(v, it.Controller, me)
	switch it.Kind {
	case "activated":
		return "activated by " + ctl
	case "triggered":
		return "triggered, controlled by " + ctl
	}
	if it.DefaultController == "" {
		return "cast by " + ctl
	}
	return "controlled by " + ctl +
		" (cast by " + SeatLabelByID(v, it.DefaultController, me) + ")"
}

func StackLabel(it *protocol.StackItemView, v *protocol.GameView) string {
	if it.Label != "" {
		return it.Label
	}
	for i := range v.Stack.Cards {
		if v.Stack.Cards[i].InstanceID == it.SourceCardID {
			return CardName(&v.Stack.Cards[i])
		}
	}
	return it.Kind
}

func targetList(v *protocol.GameView, targets []protocol.TargetRefView, me string) string {
	parts := make([]string, 0, len(targets))
	for _, t := range targets {
		switch t.Kind {
		case "player":
			parts = append(parts, SeatLabelByID(v, t.ID, me))
		default:
			parts = append(parts, nameOfInstance(v, t.ID))
		}
	}
	return strings.Join(parts, ", ")
}

func nameOfInstance(v *protocol.GameView, id string) string {
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].InstanceID == id {
			return CardName(&v.Battlefield.Cards[i])
		}
	}
	for i := range v.Stack.Cards {
		if v.Stack.Cards[i].InstanceID == id {
			return CardName(&v.Stack.Cards[i])
		}
	}
	// A graveyard or exile target is public too: Animate Dead, Victimize
	// and Eternal Witness read "targets: something" until 2026-10-14.
	for _, s := range v.Seats {
		for i := range s.Graveyard.Cards {
			if s.Graveyard.Cards[i].InstanceID == id {
				return CardName(&s.Graveyard.Cards[i]) + " (in a graveyard)"
			}
		}
	}
	for i := range v.Exile.Cards {
		if v.Exile.Cards[i].InstanceID == id {
			return CardName(&v.Exile.Cards[i]) + " (in exile)"
		}
	}
	return "something"
}

// endGateNote is a seat's "can't lose the game" / "can't win the game"
// state for the seat line (ADR 0057 Decision 6), or "".
func endGateNote(s *protocol.PlayerView) string {
	var parts []string
	if len(s.CantLose) > 0 {
		parts = append(parts, "CAN'T LOSE the game ("+strings.Join(s.CantLose, ", ")+")")
	}
	if s.CantWin {
		parts = append(parts, "CAN'T WIN the game")
	}
	if len(parts) == 0 {
		return ""
	}
	var names []string
	for _, g := range s.EndGates {
		names = append(names, g.SourceName)
	}
	out := strings.Join(parts, ", ")
	if len(names) > 0 {
		out += " because of " + strings.Join(names, ", ")
	}
	return out
}

// playableExileOf is every exiled card whose public grant names
// `seat` (#2559).
func playableExileOf(v *protocol.GameView, seat string) []protocol.CardView {
	var out []protocol.CardView
	for i := range v.Exile.Cards {
		if c := &v.Exile.Cards[i]; c.ExilePlay != nil && c.ExilePlay.Player == seat {
			out = append(out, *c)
		}
	}
	return out
}

// SpeedPhrase is a seat's speed (CR 702.179, ADR 0138) as a phrase:
// "speed 3", "speed 4 (max speed)", or empty for a seat with none.
func SpeedPhrase(speed int) string {
	if speed <= 0 {
		return ""
	}
	if speed >= 4 {
		return "speed 4 (max speed)"
	}
	return "speed " + strconv.Itoa(speed)
}

// PlayerCounters is a seat's non-zero player counters as one phrase,
// in name order: "4 energy, 2 poison". Empty when it has none.
func PlayerCounters(counters map[string]int) string {
	names := make([]string, 0, len(counters))
	for name, n := range counters {
		if n > 0 {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = strconv.Itoa(counters[name]) + " " + name
	}
	return strings.Join(parts, ", ")
}

// relationPhrases are the board relations a permanent's own fields
// cannot say (#3612): what an Aura, Equipment or Fortification is
// attached to, and which card an "until this leaves" exile (Oblivion
// Ring, Banisher Priest) is holding. Both are public state already on
// the wire (CardView.AttachedTo; the delayed-trigger queue's source and
// cards), so no seat learns anything it could not read off the frame.
//
// A held card is named only when the viewer can see it: a face-down
// exile is neither named nor counted, so the line never confirms that
// a hidden card is there.
func relationPhrases(v *protocol.GameView, c *protocol.CardView) []string {
	var out []string
	if c.AttachedTo != nil && c.AttachedTo.ID != "" {
		switch c.AttachedTo.Kind {
		case "player":
			out = append(out, "attached to "+SeatLabelByID(v, c.AttachedTo.ID, ""))
		default:
			out = append(out, "attached to "+nameOfPermanent(v, c.AttachedTo.ID))
		}
	}
	var held []string
	for _, dt := range v.DelayedTriggers {
		// An "until" return carries no step; a step-keyed trigger
		// (flicker-back at end of turn) is not a hold.
		if dt.Source != c.InstanceID || dt.At != "" {
			continue
		}
		for _, id := range dt.Cards {
			for i := range v.Exile.Cards {
				x := &v.Exile.Cards[i]
				if x.InstanceID != id || x.Name == "" || (x.FaceDown && !x.FaceVisible) {
					continue
				}
				held = append(held, CardName(x))
			}
		}
	}
	if len(held) > 0 {
		out = append(out, "exiling "+strings.Join(held, " and "))
	}
	return out
}
