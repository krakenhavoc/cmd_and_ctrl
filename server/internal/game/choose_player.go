package game

import (
	"sort"
	"strconv"

	"github.com/google/uuid"
)

// choose_player.go — "choose a player" / "choose an opponent", asked
// of a named seat while an effect resolves (#929).
//
// # No new prompt kind
//
// This is a PendingChoiceOptionPick (option_pick.go) whose options are
// SEATS: one option per eligible player, labelled with that player's
// name, addressed to the chooser. The question a player choice asks —
// here is a closed list of things, pick exactly one — is the question
// that kind already asks, so every consumer answers it unchanged: the
// choice gate has its row, `internal/legal` enumerates it, the wire
// projection carries it, and the client renders the same modal. A
// `choose_player` kind would have been a second spelling of an
// existing question and four files' worth of new cases for nothing
// (the reason MayChoice rides `confirm` and a pile split rides
// `option_pick`).
//
// # The choice is at RESOLUTION, and it is not a target
//
// "Choose a player" is not "target player". A target is named at
// announce (CR 601.2c), is public from that moment, is re-checked on
// resolution (CR 608.2b), and can be answered with hexproof or a
// redirection. A chosen player is picked while the effect resolves,
// by whoever the card says, and nothing may respond to it. Slithermuse
// draws off "choose an opponent", not "target opponent", and the
// difference is what stops a Slithermuse trigger from being fizzled by
// the opponent it was aimed at.
//
// The CR 614.12 "AS this enters, choose a player" form (True-Name
// Nemesis) is a THIRD thing again — a replacement-time choice made as
// the permanent enters, stored on the permanent, and read for the rest
// of its life. That form is designed, not built: see the note on
// ChoosePlayerPrompt below and ADR 0018's #929 amendment. It waits on
// protection (#662), which is the only thing that would read it.
//
// # The answer rides the item's payload
//
// StackItem.Payload already carries "what the effect that created this
// item had to tell it" as []TargetRef (#636, reflexive triggers). A
// chosen player is exactly that shape — a TargetPlayer ref — so it
// goes there rather than on a second payload field. Targets was not an
// option: a pick_target answer REPLACES Targets wholesale, so a chosen
// player parked there would be erased by the next re-target prompt.
//
// A clause that asks twice appends twice, in the order the card asks
// (Gluntch's first, second and third player), which is what makes
// "choose a SECOND player" expressible: the caller passes the players
// already chosen as the ones to leave out. ChosenPlayersOn reads them
// back in that order; ChosenPlayerOn reads the most recent.
//
// # Bots
//
// The eligible seats are offered in DESCENDING LIFE order, ties by
// seat. That ordering is the whole bot policy: `legal.choiceMoves`
// marks an option pick's FIRST option always-legal, and docs/bot.md's
// posture for a prompt from somebody else's card is "price what you
// can see and take the first offer otherwise" — so a bot with nothing
// better to say chooses the player with the most life. It is a
// legality-and-termination policy, not a strength one; see docs/bot.md.

// ChoosePlayerPrompt is the queue-side description of a
// resolution-time player choice.
//
// Among is the CANDIDATE list the card's clause admits — every player
// for "choose a player", the chooser's opponents for "choose an
// opponent", somebody else's opponents for "choose an opponent of
// target player". The caller computes it; this function drops the
// seats that have left the game (CR 800.4a) and orders what is left.
//
// The answer is recorded on the asking item by the keyed continuation
// (effects.ChoosePlayerThen records it on the copy rebuilt from Asked).
// Nothing in the engine re-checks a recorded player against the board —
// it is a record of a choice, not a target — so an effect that cares
// whether that seat is still seated asks.
type ChoosePlayerPrompt struct {
	// Chooser answers the prompt. Required, and frequently NOT the
	// player the options are about.
	Chooser uuid.UUID

	// Among are the players the clause admits, in any order.
	Among []uuid.UUID

	// Source is the card asking.
	Source uuid.UUID

	// Question is the prompt's header — the card's own sentence.
	Question string

	// Purpose is what the choice does to the chosen player, harm or
	// benefit, when the card says (#3615): Myrkul's Edict makes them
	// sacrifice a creature, Wishclaw Talisman gives them the Talisman.
	// A policy reads it to pick the seat; empty when the card gave
	// none.
	Purpose ControlPurpose

	// ThenKey is the rest of the card, a REGISTERED option-pick
	// continuation, with Carry the plain data it is handed (#2040,
	// option_pick_keyed.go): a table waiting on the answer stays a restore
	// point. The chosen seat is the continuation's Option.Player; Option
	// is nil when nobody was chosen — no eligible seat at queue time, or a
	// prompt dropped before it was answered (#1006). It runs with g.mu
	// held and may queue further choices, which is how a chain continues.
	// Required: #4253 retired the closure Then and the Item it recorded
	// the answer on (the card side records it on the asked item,
	// effects.ChoosePlayerThen).
	ThenKey OptionPickThen
	Carry   []uuid.UUID
	// Asked is the asking stack item as data (NewAskedItem, #4253 slice
	// 10b), handed to the keyed continuation as OptionPicked.Asked: the
	// card side records the answer on it (effects.ChoosePlayerThen), so a
	// chain of choices reads the players chosen before it after a restore.
	// Ignored without ThenKey.
	Asked *AskedItem
}

// QueueChoosePlayerForEffect queues a "choose a player" and returns
// its ID, or uuid.Nil when it queued nothing — no eligible seat, or a
// chooser who has left the game (QueueChoiceForEffect's CR 800.4a
// guard).
//
// A caller with more of the effect to run must check the return the
// way QueueOptionPickForEffect's callers do: nothing queued means
// nothing will call ThenKey, and the caller runs it itself with nobody
// chosen (effects.ChoosePlayer does, through RunOptionPickThenForEffect),
// which records the ABSENCE of a choice on the item. A later
// ChosenPlayerOn on the same item then reads "nobody was chosen" rather
// than the PREVIOUS clause's answer. A prompt with no ThenKey queues
// nothing (#4253 retired the closure form).
//
// Caller must hold g.mu.
func (g *Game) QueueChoosePlayerForEffect(p ChoosePlayerPrompt) uuid.UUID {
	// CR 801.5a: the chooser picks a player within their range.
	eligible := g.eligibleChosenPlayersLocked(g.chooserReachesAllLocked(p.Chooser, p.Among))
	if len(eligible) == 0 || p.ThenKey.key == "" {
		return uuid.Nil
	}
	// The answer is read off the chosen option's own seat, never an index
	// into a slice captured here (#994): a seat that leaves the game is
	// pruned off this prompt while it is open (CR 800.4a,
	// pruneDepartedSeatOptionsLocked), which renumbers every option after
	// it.
	return g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  p.Chooser,
		Source:   p.Source,
		Question: p.Question,
		Options:  g.seatChoiceOptionsLocked(eligible),
		Purpose:  p.Purpose,
		ThenKey:  p.ThenKey,
		Carry:    p.Carry,
		Asked:    p.Asked,
	})
}

// EventPlayerChosen records a CR 614.12 "as this enters, choose a
// player" answer in the event log, the way EventColorChosen and
// EventCreatureTypeChosen record theirs. `Target` carries the chosen
// seat and `CardID` the permanent it was chosen for, so the log reads
// "True-Name Nemesis — Alice".
//
// Only the STORED form emits it. A resolution-time choice is part of
// one effect's resolution and is reported by whatever that effect then
// does; a stored one is a lasting fact about a permanent, and the
// window in which it was made is the only place the log can say so.
const EventPlayerChosen EventKind = "player_chosen"

// QueueChoosePlayerAsEntersForEffect queues the STORED form of the
// question: "As this permanent enters, choose a player" (CR 614.12),
// True-Name Nemesis. The answer lands on `source`'s Card.ChosenPlayer
// and is read for the rest of that permanent's life. Returns the choice
// ID, or uuid.Nil when nothing was queued.
//
// THE THIRD FORM, and the differences from the two above it are the
// reason it is a separate door rather than a flag. A target is named at
// announce and re-checked at resolution; a resolution-time chosen
// player lives on one StackItem.Payload and is gone when the item is;
// this one is made as the permanent enters, is stored on the permanent,
// and outlives every stack item involved. What it shares with the
// resolution-time form is the PROMPT — the same option_pick, built by
// the same seatChoiceOptionsLocked, so it is enumerated, gated,
// projected and (CR 800.4a) PRUNED identically. A seat that leaves
// while a Nemesis is still asking comes off its buttons exactly as it
// comes off Gluntch's (#994).
//
// It is queued from the permanent's AsEnters hook, not by pausing the
// CR 614 entry pipeline, and that is S26's declared simplification
// carried forward unchanged — creature_type_choice.go has the long form
// of the argument and color_choice.go took the same call. What it costs
// here: the Nemesis is on the battlefield with no chosen player for the
// window between entering and the answer arriving. Nothing can act in
// that window (an open PendingChoice stops priority), and the direction
// is the safe one — an unchosen player is nobody, so the protection
// applies to nothing rather than to everything.
//
// `among` is the candidate list the card's clause admits; the seats
// that have left are dropped and the rest ordered by the shared
// eligibility rule. Nothing queued — no eligible seat, or a chooser who
// has gone — leaves ChosenPlayer at uuid.Nil, which reads as "protected
// from nobody".
//
// Caller must hold g.mu (an AsEnters hook does).
func (g *Game) QueueChoosePlayerAsEntersForEffect(chooser, source uuid.UUID, question string, among []uuid.UUID) uuid.UUID {
	return g.QueueChoosePlayerAsEntersWithPurposeForEffect(chooser, source, question, among, "")
}

// QueueChoosePlayerAsEntersWithPurposeForEffect is
// QueueChoosePlayerAsEntersForEffect for a card that says what the
// chosen player is in for (#7471): Sawhorn Nemesis doubles the damage
// dealt to them, so its choice is a harm. The purpose rides the prompt
// as ChoosePlayerPrompt.Purpose does at resolution (control_purpose on
// the wire); it changes nothing about who may be chosen or what the
// answer does. Empty when the card gives none.
//
// Caller must hold g.mu (an AsEnters hook does).
func (g *Game) QueueChoosePlayerAsEntersWithPurposeForEffect(chooser, source uuid.UUID, question string, among []uuid.UUID, purpose ControlPurpose) uuid.UUID {
	// CR 801.5a: the chooser picks a player within their range.
	eligible := g.eligibleChosenPlayersLocked(g.chooserReachesAllLocked(chooser, among))
	if len(eligible) == 0 {
		return uuid.Nil
	}
	// Keyed (#4361 slice 6), and the answer is the option's own seat
	// (OptionPicked.Option.Player), so a prune cannot renumber it (#994).
	return g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Options:  g.seatChoiceOptionsLocked(eligible),
		Purpose:  purpose,
		ThenKey:  choosePlayerAsEntersThen,
		Carry:    []uuid.UUID{source},
	})
}

// chosenSeat is the seat a keyed seat prompt was answered with, or
// uuid.Nil when it ended unanswered (a dropped prompt hands no Option).
func chosenSeat(r OptionPicked) uuid.UUID {
	if r.Option == nil {
		return uuid.Nil
	}
	return r.Option.Player
}

// choosePlayerAsEntersThen stores an as-enters "choose a player" answer
// on the permanent, Carry's one ID. A dropped prompt stores uuid.Nil,
// "protected from nobody", as the closure form did. An on-disk key:
// never renamed, never reused.
var choosePlayerAsEntersThen OptionPickThen

// Registered from init: the continuation can reach code that names the
// key, which a package-level initializer cannot.
func init() {
	choosePlayerAsEntersThen = RegisterOptionPickThen("option-pick/choose-player-as-enters", choosePlayerAsEntersAnswered)
}

func choosePlayerAsEntersAnswered(g *Game, r OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	return g.setChosenPlayerLocked(r.Carry[0], chosenSeat(r))
}

// setChosenPlayerLocked stamps the CR 614.12 answer onto the permanent.
//
// The permanent is located LIVE rather than trusted from the queue: the
// prompt is asynchronous and the Nemesis can have been killed in
// response to its own entry. A missing source is not an error — the
// choice was made and simply has nowhere to land, which is what CR
// 608.2 does with an effect whose object has gone.
//
// The layer-version bump is here for the same reason as a chosen
// colour's or a named tribe's: the answer is an AppliesTo / Apply input
// to the permanent's static abilities when a card reads it (Entropic
// Specter's power and toughness come from the chosen player's hand), so
// the cached resolution has to be dropped when it lands. Protection from
// the chosen player does not need it, since it rides the printed keyword
// token and binds the seat at check time; the bump is one atomic add and
// costs that card nothing.
//
// Caller must hold g.mu.
func (g *Game) setChosenPlayerLocked(source, chosen uuid.UUID) error {
	var actor uuid.UUID
	if i := findCardOnBattlefield(g, source); i >= 0 {
		g.Battlefield.Cards[i].ChosenPlayer = chosen
		actor = g.Battlefield.Cards[i].Controller
		g.layerVersion.Add(1)
	}
	g.EmitEvent(Event{
		Kind:   EventPlayerChosen,
		Actor:  actor,
		CardID: source,
		Target: chosen,
		Label:  g.seatLabelLocked(chosen),
	})
	return nil
}

// QueueChooseTwoPlayersAsEntersForEffect queues "As this permanent
// enters, choose two players" (CR 614.12), Sower of Discord (#3389).
//
// Two prompts in a row, the same option_pick the one-player form uses:
// the first stores Card.ChosenPlayer, then the second is offered the
// remaining candidates and stores Card.ChosenSecondPlayer. The pair is
// two DIFFERENT players, because the second prompt leaves the first
// out. Both prompts go through seatChoiceOptionsLocked, so a seat that
// leaves the game while either is open is pruned off it (CR 800.4a,
// #994) like every other player choice. Nothing can act between the
// two answers (an open choice stops priority), so the permanent is
// never read half-chosen; the declared as-enters simplification of
// QueueChoosePlayerAsEntersForEffect applies unchanged.
//
// With one candidate the first prompt is the only one and the second
// player stays uuid.Nil, which the readers treat as "no pair". Returns
// the first choice's ID, or uuid.Nil when nothing was queued.
//
// Caller must hold g.mu (an AsEnters hook does).
func (g *Game) QueueChooseTwoPlayersAsEntersForEffect(chooser, source uuid.UUID, question string, among []uuid.UUID) uuid.UUID {
	eligible := g.eligibleChosenPlayersLocked(among)
	if len(eligible) == 0 {
		return uuid.Nil
	}
	// Keyed (#4361 slice 6): the first prompt carries the permanent, the
	// seat asked and the candidates; the second only the permanent.
	return g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question + " (first)",
		Options:  g.seatChoiceOptionsLocked(eligible),
		ThenKey:  chooseFirstPlayerAsEntersThen,
		Carry:    append([]uuid.UUID{source, chooser}, eligible...),
		Words:    []string{question},
	})
}

// chooseFirstPlayerAsEntersThen stores the first answer of a two-player
// as-enters choice and asks the second of the candidates left. Carry is
// the permanent, the seat asked and then the candidates; Words[0] is the
// question. A dropped first prompt stores uuid.Nil and still asks the
// second, as the closure form did. An on-disk key: never renamed, never
// reused.
var chooseFirstPlayerAsEntersThen OptionPickThen

// Registered from init: the continuation can reach code that names the
// key, which a package-level initializer cannot.
func init() {
	chooseFirstPlayerAsEntersThen = RegisterOptionPickThen("option-pick/choose-first-player-as-enters", chooseFirstPlayerAsEntersAnswered)
}

func chooseFirstPlayerAsEntersAnswered(g *Game, r OptionPicked) error {
	if len(r.Carry) < 2 {
		return nil
	}
	permanent, chooser, eligible := r.Carry[0], r.Carry[1], r.Carry[2:]
	first := chosenSeat(r)
	if err := g.setChosenPlayerLocked(permanent, first); err != nil {
		return err
	}
	rest := g.eligibleChosenPlayersLocked(without(eligible, first))
	if len(rest) == 0 {
		return nil
	}
	question := ""
	if len(r.Words) > 0 {
		question = r.Words[0]
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   permanent,
		Question: question + " (second)",
		Options:  g.seatChoiceOptionsLocked(rest),
		ThenKey:  chooseSecondPlayerAsEntersThen,
		Carry:    []uuid.UUID{permanent},
	})
	return nil
}

// chooseSecondPlayerAsEntersThen stores the second answer on the
// permanent, Carry's one ID. An on-disk key: never renamed, never
// reused.
var chooseSecondPlayerAsEntersThen OptionPickThen

// Registered from init: the continuation can reach code that names the
// key, which a package-level initializer cannot.
func init() {
	chooseSecondPlayerAsEntersThen = RegisterOptionPickThen("option-pick/choose-second-player-as-enters", chooseSecondPlayerAsEntersAnswered)
}

func chooseSecondPlayerAsEntersAnswered(g *Game, r OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	return g.setChosenSecondPlayerLocked(r.Carry[0], chosenSeat(r))
}

// without is ids with every occurrence of drop removed.
func without(ids []uuid.UUID, drop uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id != drop {
			out = append(out, id)
		}
	}
	return out
}

// setChosenSecondPlayerLocked stamps the second answer of a two-player
// as-enters choice, located live for setChosenPlayerLocked's reason.
//
// Caller must hold g.mu.
func (g *Game) setChosenSecondPlayerLocked(source, chosen uuid.UUID) error {
	var actor uuid.UUID
	if i := findCardOnBattlefield(g, source); i >= 0 {
		g.Battlefield.Cards[i].ChosenSecondPlayer = chosen
		actor = g.Battlefield.Cards[i].Controller
		g.layerVersion.Add(1)
	}
	g.EmitEvent(Event{
		Kind:   EventPlayerChosen,
		Actor:  actor,
		CardID: source,
		Target: chosen,
		Label:  g.seatLabelLocked(chosen),
	})
	return nil
}

// ChosenPlayersOf returns the pair chosen for the permanent `sourceID`
// currently on the battlefield: first, second. Either is uuid.Nil while
// it has not been chosen (or the permanent is gone).
//
// Caller must hold either lock.
func (g *Game) ChosenPlayersOf(sourceID uuid.UUID) (first, second uuid.UUID) {
	if i := findCardOnBattlefield(g, sourceID); i >= 0 {
		c := g.Battlefield.Cards[i]
		return c.ChosenPlayer, c.ChosenSecondPlayer
	}
	return uuid.Nil, uuid.Nil
}

// ChosenPlayerOf returns the player chosen for the permanent `sourceID`
// currently on the battlefield, or uuid.Nil when none has been chosen
// (or the permanent is gone).
//
// The accessor exists for the reason NamedTribeOf and ChosenColorOf do:
// a caller outside this package reads the answer without reaching into
// the battlefield slice itself. protection.go reads the field directly,
// because it is already holding the card.
//
// Caller must hold either lock.
func (g *Game) ChosenPlayerOf(sourceID uuid.UUID) uuid.UUID {
	if i := findCardOnBattlefield(g, sourceID); i >= 0 {
		return g.Battlefield.Cards[i].ChosenPlayer
	}
	return uuid.Nil
}

// eligibleChosenPlayersLocked narrows a candidate list to the seats
// that can actually be chosen and puts them in the order the prompt
// offers them.
//
// Dropped: a duplicate, a player the game does not have, and a player
// who has left (CR 800.4a — an eliminated seat is not a player, so
// "choose a player" cannot name one). Ordered: most life first, ties
// by seat, which is the bot policy documented at the top of this file.
//
// Caller must hold g.mu.
func (g *Game) eligibleChosenPlayersLocked(ids []uuid.UUID) []uuid.UUID {
	type seat struct {
		id   uuid.UUID
		life int
		n    int
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	seats := make([]seat, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || seen[id] {
			continue
		}
		p := g.playerByIDLocked(id)
		if p == nil || p.Eliminated {
			continue
		}
		seen[id] = true
		seats = append(seats, seat{id: id, life: p.Life, n: p.Seat})
	}
	sort.SliceStable(seats, func(i, j int) bool {
		if seats[i].life != seats[j].life {
			return seats[i].life > seats[j].life
		}
		return seats[i].n < seats[j].n
	})
	out := make([]uuid.UUID, len(seats))
	for i, s := range seats {
		out[i] = s.id
	}
	return out
}

// seatChoiceOptionsLocked turns an ordered, already-eligible seat list
// into the option list a player prompt offers.
//
// THE ONE PLACE A SEAT BECOMES AN OPTION, for both forms of the
// question — the resolution-time prompt above and the CR 614.12
// as-enters one below. Label is what the chooser reads and Player is
// what the engine re-checks (#994), and they are set together here so
// a prompt can never carry a name the pruning paths cannot match back
// to a seat.
//
// Caller must hold g.mu.
func (g *Game) seatChoiceOptionsLocked(seats []uuid.UUID) []ChoiceOption {
	options := make([]ChoiceOption, len(seats))
	for i, id := range seats {
		options[i] = ChoiceOption{Label: g.seatLabelLocked(id), Player: id}
	}
	return options
}

// seatLabelLocked is what a seat is called on an option button. The
// player's name, or "Seat N" for a seat that has none — a nameless
// button is unanswerable, and the option list is the whole of what the
// chooser reads. Caller must hold g.mu.
func (g *Game) seatLabelLocked(id uuid.UUID) string {
	p := g.playerByIDLocked(id)
	if p == nil {
		return "Seat ?"
	}
	if p.Name != "" {
		return p.Name
	}
	return "Seat " + strconv.Itoa(p.Seat+1)
}

// recordChosenPlayer appends one player choice to an item's payload.
//
// uuid.Nil records the ABSENCE of a choice as a TargetNone ref rather
// than appending nothing: a card that asks twice has to be able to
// tell "nobody could be chosen this time" from "this clause was never
// asked", and ChosenPlayerOn reads the most recent answer either way.
func recordChosenPlayer(item *StackItem, chosen uuid.UUID) {
	if item == nil {
		return
	}
	if chosen == uuid.Nil {
		item.Payload = append(item.Payload, TargetRef{Kind: TargetNone})
		return
	}
	item.Payload = append(item.Payload, TargetRef{Kind: TargetPlayer, ID: chosen})
}

// RecordChosenPlayerForEffect records a resolution-time choice of a player on
// `item` (uuid.Nil records that nobody was chosen), as the closure form of
// QueueChoosePlayerForEffect does when its prompt is answered. A keyed
// continuation calls it on the copy of the asking item it runs against
// (#4253 slice 10b), so ChosenPlayerOn and ChosenPlayersOn read the answer,
// and the item a later question carries holds every answer before it.
func RecordChosenPlayerForEffect(item *StackItem, chosen uuid.UUID) {
	recordChosenPlayer(item, chosen)
}

// ChosenPlayerOn is the player most recently chosen for this item, or
// uuid.Nil when the last question could not be asked and when none was
// asked at all.
//
// It scans BACKWARDS to the first player-or-absence ref, so a payload
// that also carries cards (a reflexive trigger's "the creatures
// tapped this way") does not hide the answer and does not fabricate
// one.
func ChosenPlayerOn(item *StackItem) uuid.UUID {
	if item == nil {
		return uuid.Nil
	}
	for i := len(item.Payload) - 1; i >= 0; i-- {
		switch item.Payload[i].Kind {
		case TargetPlayer:
			return item.Payload[i].ID
		case TargetNone:
			return uuid.Nil
		}
	}
	return uuid.Nil
}

// ChosenPlayersOn is every player chosen for this item, in the order
// the card asked. The read behind "choose a SECOND player": pass it
// back as the seats to leave out.
//
// Absences are skipped — a clause nobody could be chosen for excludes
// nobody from the next one.
func ChosenPlayersOn(item *StackItem) []uuid.UUID {
	if item == nil {
		return nil
	}
	var out []uuid.UUID
	for _, ref := range item.Payload {
		if ref.Kind == TargetPlayer {
			out = append(out, ref.ID)
		}
	}
	return out
}

// SetChosenPlayerForEffect stamps `chosen` onto the battlefield permanent
// `source` as its chosen player, for a resolving ability that chooses a player
// and keeps the answer for the permanent's static clause to read ("choose an
// opponent. Creatures attacking the last chosen player have menace", Triarch
// Stalker). A source that has left the battlefield is left alone (CR 400.7).
// Caller must hold g.mu, as an OptionPickThen body does.
func (g *Game) SetChosenPlayerForEffect(source, chosen uuid.UUID) error {
	return g.setChosenPlayerLocked(source, chosen)
}
