package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// choose_player.go — the card-facing shape of "choose a player" /
// "choose an opponent" at resolution (#929).
//
// The engine side is game/choose_player.go, which explains why this
// rides the option_pick kind and why the answer lives on the item's
// payload. What this file adds is the vocabulary a card writes in:
// the POOL the clause admits, the seats to leave out, and a branch
// that is an ordinary ctx-taking effect.
//
// Anything printed after the choice goes in ThenKey, not after Apply
// returns — Apply only queues the prompt, exactly as Scry.ThenTail and
// MayChoice.Then exist.
//
// "Choose a player" is not "target player". A card that prints
// "target" declares a TargetSpec and reads item.Targets; this
// primitive is for the clause that does not, and nothing can respond
// to the pick because it is made mid-resolution.

// PlayerPool is the set of seats a ChoosePlayer admits, read off the
// card's own words. The zero value is Players.
type PlayerPool struct {
	kind poolKind
	of   uuid.UUID
}

type poolKind uint8

const (
	poolPlayers poolKind = iota
	poolOpponents
	poolOthers
)

var (
	// Players is every seated player, the chooser included — "choose
	// a player" (Gluntch, the Bestower). The zero value of
	// PlayerPool, so a ChoosePlayer that names no pool offers the
	// whole table.
	Players = PlayerPool{kind: poolPlayers}

	// Opponents is every opponent of the CHOOSER — "choose an
	// opponent" (Slithermuse, Skullwinder).
	Opponents = PlayerPool{kind: poolOpponents}

	// OtherPlayers is everyone but the CHOOSER, a teammate included:
	// "another player of your choice" (Stardew Valley).
	OtherPlayers = PlayerPool{kind: poolOthers}
)

// OpponentsOf is every opponent of `id` rather than of the chooser —
// "target player chooses an opponent", where the two are different
// seats. Nothing in the catalog prints it yet; it exists because the
// pool and the chooser are genuinely independent and a primitive that
// conflated them would have to be re-cut the first time a card
// separated them.
func OpponentsOf(id uuid.UUID) PlayerPool {
	return PlayerPool{kind: poolOpponents, of: id}
}

// seats resolves the pool against the live game. Eligibility (a seat
// that has left) and ordering are the engine's, not this function's —
// see game.QueueChoosePlayerForEffect.
func (p PlayerPool) Seats(ctx *Context, chooser uuid.UUID) []uuid.UUID {
	var all []uuid.UUID
	for _, seat := range ctx.Game.Seats {
		if seat == nil {
			continue
		}
		all = append(all, seat.ID)
	}
	if p.kind == poolPlayers {
		return all
	}
	me := p.of
	if me == uuid.Nil {
		me = chooser
	}
	out := all[:0:0]
	for _, id := range all {
		if id != me && (p.kind == poolOthers || PlayerIsAnOpponent(ctx.Game, me, id)) {
			out = append(out, id)
		}
	}
	return out
}

// ChoosePlayer asks Chooser to name a player while an effect resolves,
// records the answer on the resolving item, and runs ThenKey.
//
// ThenKey reads the answer with ctx.ChosenPlayer(). It runs even when no
// question could be asked — an empty pool, or a chooser who has left
// (CR 800.4a) — and ctx.ChosenPlayer() is uuid.Nil in that case, so a
// branch always checks before it acts. That is the #544 rule: a
// continuation that is silently never called is a card that stops
// halfway.
type ChoosePlayer struct {
	// Chooser is asked. Zero means the resolving effect's controller,
	// which is what every printed "choose a player" means.
	Chooser uuid.UUID

	// Among is the pool the clause admits. Zero value is Players.
	Among PlayerPool

	// Only, when set, is exactly the seats the clause admits, in place of
	// Among — for a clause whose pool is computed from the board:
	// "choose an opponent with the most life among your opponents" (The
	// Master, Gallifrey's End) is the tied opponents. Except still
	// applies. The engine drops any seat that has left the game.
	Only []uuid.UUID

	// Except are seats the clause rules out — "choose a SECOND
	// player" is Players minus the players already chosen, which is
	// ctx.ChosenPlayers().
	Except []uuid.UUID

	// Question is the prompt's header, written the way the card is.
	Question string

	// Purpose is what the choice does to the chosen player, read off
	// the card (#3615): game.ControlForHarm when the rest of the card
	// hurts them ("that player sacrifices a creature"),
	// game.ControlForBenefit when it gives them something ("that player
	// gains control of it", "an opponent draws a card"). A bot then
	// picks the strongest opponent for a harm and the weakest for a
	// benefit. Leave it empty when the card does neither, or both, or
	// when who decides something matters more than who it happens to
	// (an opponent who separates piles).
	Purpose game.ControlPurpose

	// Decides marks a question whose answer is the player who then makes
	// a choice: "an opponent separates those cards into two piles", "an
	// opponent chooses one of the piles", "an opponent guesses". At a
	// table with a limited range where nobody the card admits is within
	// its controller's range, that player is not chosen but found: the
	// closest one to the controller's left (CR 801.5c). Leave it false
	// when the chosen player is the one the effect then happens to
	// ("that player gains control of it"): CR 801.5a and 801.10 cover
	// those.
	Decides bool

	// ThenKey is the rest of the card, a registered continuation
	// (ChoosePlayerThen, #4253), and Carry the IDs it is handed. It runs
	// once the answer is in (or once it is settled that there is none),
	// with g.mu held, and may queue further choices. The prompt holds no
	// closure, so a table waiting on the answer is a restore point. The
	// asking item rides the prompt as data (#4253 slice 10b) and the
	// answer is recorded on the copy the continuation runs against, so
	// ctx.ChosenPlayer() and ctx.ChosenPlayers() read it, and a later
	// question carries every answer before it. Required.
	ThenKey game.OptionPickThen
	Carry   []uuid.UUID
}

// ChoosePlayerThen registers the answer to a keyed ChoosePlayer (#4253). The
// body runs against a Context rebuilt from the asking item, with the answer
// recorded on it (uuid.Nil when nobody could be chosen, or the prompt was
// dropped: the body runs on every outcome, the way ChoosePlayer.Then does),
// and is handed the player chosen and the Carry the card put on the prompt.
// The key is an on-disk identity ("option-pick/<card>-<what>", ledgered
// "option <key>"): never renamed, never reused.
func ChoosePlayerThen(key string, body func(ctx *Context, chosen uuid.UUID, carry []uuid.UUID) error) game.OptionPickThen {
	return OptionPickThen(key, func(ctx *Context, r game.OptionPicked) error {
		chosen := uuid.Nil
		if r.Option != nil {
			chosen = r.Option.Player
		}
		game.RecordChosenPlayerForEffect(ctx.Item, chosen)
		return body(ctx, chosen, r.Carry)
	})
}

func (c ChoosePlayer) Apply(ctx *Context) error {
	chooser := c.Chooser
	if chooser == uuid.Nil {
		chooser = ctx.Controller()
	}
	if c.ThenKey.Key() == "" {
		return fmt.Errorf("%w: ChoosePlayer with no registered continuation (ChoosePlayerThen)", game.ErrInvalidParam)
	}
	pool := c.Only
	if pool == nil {
		pool = c.Among.Seats(ctx, chooser)
	}
	carry := append([]uuid.UUID{ctx.Controller()}, c.Carry...)
	asked := game.NewAskedItem(ctx.Item)
	if c.Decides {
		// CR 801.5c: nobody who could decide is in range, so the closest
		// one to the controller's left decides, and nobody is asked.
		if d := ctx.Game.ClosestDeciderToTheLeftForEffect(ctx.Controller(), exceptPlayers(pool, c.Except)); d != uuid.Nil {
			return ctx.Game.RunOptionPickThenForEffect(c.ThenKey, game.OptionPicked{
				Chooser: chooser, Source: ctx.Source(), Index: 0, Option: &game.ChoiceOption{Player: d},
				Carry: carry, Asked: asked.StackItem(),
			})
		}
	}
	if ctx.Game.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
		Chooser:  chooser,
		Among:    exceptPlayers(pool, c.Except),
		Source:   ctx.Source(),
		Question: c.Question,
		Purpose:  c.Purpose,
		ThenKey:  c.ThenKey,
		Carry:    carry,
		Asked:    asked,
	}) != uuid.Nil {
		return nil
	}
	// Nothing could be asked: the rest of the card still happens, with
	// nobody chosen (#544).
	return ctx.Game.RunOptionPickThenForEffect(c.ThenKey, game.OptionPicked{
		Chooser: chooser, Source: ctx.Source(), Index: game.NoChoiceIndex, Carry: carry, Asked: asked.StackItem(),
	})
}

// ChoosePlayerAsEnters builds the `Spec.AsEnters` for "As this
// permanent enters, choose a player" (CR 614.12) — True-Name Nemesis.
// `label` is the prompt header, normally the card's name.
//
// THE THIRD FORM OF THE QUESTION, and the one that lasts. ChoosePlayer
// above is a choice made while an effect RESOLVES: its answer lives on
// the stack item and is gone when the item is. This one is made as the
// permanent enters and is stored on it (game.Card.ChosenPlayer), read
// for the rest of that permanent's life by whatever printed clause
// asked — on True-Name Nemesis, "protection from the chosen player".
// It is the shape ChooseColorAsEnters already has for colours, down to
// the declared simplification: the prompt is queued from the AsEnters
// hook rather than by pausing the CR 614 pipeline, so the permanent is
// briefly on the battlefield with nobody chosen. Nothing can act in
// that window, and an unchosen player is nobody rather than everybody.
//
// `Among` is the pool the clause admits, zero value Players — "choose
// a player" includes the controller, and on the Nemesis that is a legal
// if pointless answer.
func ChoosePlayerAsEnters(label string, among PlayerPool) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueChoosePlayerAsEntersForEffect(
			card.Controller,
			card.InstanceID,
			label+" — choose a player",
			among.Seats(ctx, card.Controller),
		)
		return nil
	}
}

// ChoosePlayerAsEntersFor is ChoosePlayerAsEnters for a card that says
// what the chosen player is in for (#7471): game.ControlForHarm when the
// rest of the card hurts them (Sawhorn Nemesis doubles the damage dealt
// to them, Stuffy Doll redirects its damage to them, True-Name Nemesis
// is protected from them), game.ControlForBenefit when it helps them. A
// policy reads it to pick the seat (control_purpose on the wire); the
// pool and the stored answer are ChoosePlayerAsEnters' own.
func ChoosePlayerAsEntersFor(label string, among PlayerPool, purpose game.ControlPurpose) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueChoosePlayerAsEntersWithPurposeForEffect(
			card.Controller,
			card.InstanceID,
			label+" — choose a player",
			among.Seats(ctx, card.Controller),
			purpose,
		)
		return nil
	}
}

// ChoosePlayersAsEnters is "As this enters, choose two players" (CR
// 614.12), Sower of Discord (#3389): two prompts in a row, the second
// leaving out the first, stored on game.Card.ChosenPlayer and
// ChosenSecondPlayer. Read the pair with ChosenPlayersOf. `among` is
// the pool the clause admits, zero value Players.
func ChoosePlayersAsEnters(label string, among PlayerPool) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueChooseTwoPlayersAsEntersForEffect(
			card.Controller,
			card.InstanceID,
			label+" — choose two players",
			among.Seats(ctx, card.Controller),
		)
		return nil
	}
}

// ChosenPlayersOf is the pair stored on the permanent `source` by a
// two-player as-enters choice; either is uuid.Nil while unchosen.
// Read-only; safe under either lock.
func ChosenPlayersOf(g *game.Game, source uuid.UUID) (first, second uuid.UUID) {
	return g.ChosenPlayersOf(source)
}

// ChosenPlayerOf is the player stored on the permanent `source` by an
// as-enters choice, or uuid.Nil while none has been made. Read-only;
// safe under either lock.
func ChosenPlayerOf(g *game.Game, source uuid.UUID) uuid.UUID {
	return g.ChosenPlayerOf(source)
}

// OpponentsWithTheMostLife is "the opponents with the most life among
// your opponents": every opponent of the effect's controller still in
// the game whose life total is the highest of theirs, in seat order.
// One seat is the answer to "the opponent with the most life"; several
// is the tie the controller breaks (CR 101.4 says nothing, the card
// says "choose"). Empty when the controller has no opponents left.
// Pass the result to ChoosePlayer.Only only when it is not empty: an
// empty list there falls back to the Among pool.
func OpponentsWithTheMostLife(ctx *Context) []uuid.UUID {
	var best []uuid.UUID
	top := 0
	for _, id := range ctx.Opponents() {
		p := ctx.Game.PlayerByIDForEffect(id)
		if p == nil || p.Eliminated {
			continue
		}
		switch {
		case len(best) == 0 || p.Life > top:
			best, top = []uuid.UUID{id}, p.Life
		case p.Life == top:
			best = append(best, id)
		}
	}
	return best
}

// exceptPlayers drops `except` from `ids`, keeping order.
func exceptPlayers(ids, except []uuid.UUID) []uuid.UUID {
	if len(except) == 0 {
		return ids
	}
	drop := make(map[uuid.UUID]bool, len(except))
	for _, id := range except {
		drop[id] = true
	}
	out := ids[:0:0]
	for _, id := range ids {
		if !drop[id] {
			out = append(out, id)
		}
	}
	return out
}
