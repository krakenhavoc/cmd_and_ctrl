package game

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/google/uuid"
)

// coin_flip_door.go — a coin flip that can pause between the coins landing
// and the rest of the effect (S10-07, #6479), as a dice roll can
// (dice_roll.go, dice_modifiers.go).
//
// # The cards
//
// Goblin Bookie: "{R}, {T}: Reflip any coin or reroll any die. (Activate
// only any time it makes sense.)" Pokey, the Scallywagg: "If you would flip
// a coin, you may instead roll a d20. 1−10 is tails and 11−20 is heads. (It
// counts as rolling a die, not flipping a coin.) If you would roll a d20,
// you may instead flip a coin. Tails is 1 and heads is 20. (It counts as
// flipping a coin, not rolling a die.)"
//
// # The door
//
// Every coin an effect flips while it can wait goes through
// continueCoinFlipLocked: a called flip once its call is answered
// (ResolveCoinCall), and an uncalled one through FlipCoinsThenForEffect,
// whose rest is a registered tail (KeyedTail) told the faces
// (TailOutcome.Faces). A flip that cannot wait (an entry replacement) keeps
// the synchronous door, FlipCoinsPreferringForEffect, and nobody is asked,
// as a settled dice roll asks nobody (DiceRoll.Settle).
//
//  1. Each coin in turn: if its flipper controls a CoinToD20 rule (Pokey)
//     they are asked whether to roll a d20 instead ("coin/pokey-roll").
//     The d20 goes through the dice door with the paused flip riding the
//     instruction (DiceRoll.ResumeCoin), so the die can be rerolled and
//     modified like any other; its result decides the face, and the coin
//     is announced as the die it was (ByDie), never as a flip. Otherwise
//     the coin is drawn from the flip stream, doubled by Krark's Thumb as
//     before.
//  2. The reflip window ("coin/reflip"): every player with a usable
//     ReflipCoin modifier (Goblin Bookie), the flipper first and then in
//     seat order, may reflip one coin; a reflip resets the round, as a
//     reroll resets the dice window. A coin that was a d20 is not a coin.
//  3. One EventFlipCoin per coin that was flipped, in one batch, with the
//     final faces, then the continuation: the called flip's keyed
//     CoinFlipThen, or the uncalled flip's tail. A flip that replaced a
//     d20 (Pokey's other half, dice side: DiceRoll's pause ForDie) hands
//     the die its result instead: tails is 1 and heads is 20.
//
// The paused flip is plain data (coinFlipPause), carried on its prompts
// inside the dice pause (diceRollPause.Coin, written as
// diceRollPauseSnapshot.Coin), so a table waiting on either question is a
// restore point.

// The coin door's keyed prompts. On-disk identities: never renamed, never
// reused.
const (
	coinReflipKey    = "coin/reflip"
	coinPokeyRollKey = "coin/pokey-roll"
)

var (
	coinReflipThen    OptionPickThen
	coinPokeyRollThen OptionPickThen
)

func init() {
	coinReflipThen = RegisterOptionPickThen(coinReflipKey, coinReflipAnswered)
	coinPokeyRollThen = RegisterOptionPickThen(coinPokeyRollKey, coinPokeyRollAnswered)
}

// UncalledFlip is one instruction to flip coins nobody calls (CR 705.2:
// only the face matters).
type UncalledFlip struct {
	// Player flips; Source is the card whose effect it is. Together they
	// name the flip stream (RandomDraw).
	Player, Source uuid.UUID
	// Prefer is the face the flipper wants for each coin, one entry per
	// coin (true is heads), as FlipCoinsPreferringForEffect reads it.
	Prefer []bool
	// Then is the rest of the effect, told the faces (TailOutcome.Faces).
	Then KeyedTail
}

// coinFlipPause is a flip between its call and its continuation. Plain
// data: it is written as is. Never mutated once queued.
type coinFlipPause struct {
	Flipper uuid.UUID `json:"flipper"`
	Source  uuid.UUID `json:"source,omitempty"`
	N       int       `json:"n"`

	// A called flip (Called): the call and the CoinFlipSpec it was asked
	// with, as data.
	Called        bool        `json:"called,omitempty"`
	Call          string      `json:"call,omitempty"`
	Question      string      `json:"question,omitempty"`
	AllowStop     bool        `json:"allowStop,omitempty"`
	MaxUsefulWins int         `json:"maxUsefulWins,omitempty"`
	Wins          int         `json:"wins,omitempty"`
	ThenKey       string      `json:"thenKey,omitempty"`
	Carry         []uuid.UUID `json:"carry,omitempty"`
	Nums          []int       `json:"nums,omitempty"`
	Words         []string    `json:"words,omitempty"`
	Asked         *AskedItem  `json:"asked,omitempty"`

	// An uncalled flip: the faces wanted and the rest of the effect.
	Prefer []bool             `json:"prefer,omitempty"`
	Then   *keyedTailSnapshot `json:"then,omitempty"`

	// Progress: the coins drawn so far (Faces, Won, ByDie per coin), the
	// coins whose Pokey question has been answered (AskedUpTo), the
	// window's stage (0 drawing, 1 reflips, 2 done) and the players who
	// passed since the last change.
	Faces     []bool      `json:"faces,omitempty"`
	Won       []bool      `json:"won,omitempty"`
	ByDie     []bool      `json:"byDie,omitempty"`
	AskedUpTo int         `json:"askedUpTo,omitempty"`
	Stage     int         `json:"stage,omitempty"`
	Passed    []uuid.UUID `json:"passed,omitempty"`

	// ForDie is the d20 roll these coins stand in for (Pokey, dice side):
	// its first N dice take the faces as 1 and 20.
	ForDie *diceRollPauseSnapshot `json:"forDie,omitempty"`
}

// copyCoinFlipPause is a deep copy, so a pause written on one prompt is
// never shared with the next.
func copyCoinFlipPause(p *coinFlipPause) *coinFlipPause {
	if p == nil {
		return nil
	}
	out := *p
	out.Carry, out.Nums, out.Words = copyUUIDs(p.Carry), copyInts(p.Nums), copyStrings(p.Words)
	out.Asked = copyAskedItem(p.Asked)
	out.Prefer = append([]bool(nil), p.Prefer...)
	out.Faces, out.Won, out.ByDie = append([]bool(nil), p.Faces...), append([]bool(nil), p.Won...), append([]bool(nil), p.ByDie...)
	out.Passed = append([]uuid.UUID(nil), p.Passed...)
	if p.Then != nil {
		t := *p.Then
		out.Then = &t
	}
	if p.ForDie != nil {
		d := *p.ForDie
		out.ForDie = &d
	}
	return &out
}

// FlipCoinsThenForEffect flips the coins of f and runs f.Then with the
// faces, now or after the questions a Goblin Bookie or a Pokey asks (see
// the file comment). ErrInvalidParam for a flip of no coins.
//
// Caller must hold g.mu (write).
func (g *Game) FlipCoinsThenForEffect(f UncalledFlip) error {
	if len(f.Prefer) == 0 {
		return ErrInvalidParam
	}
	p := coinFlipPause{
		Flipper: f.Player, Source: f.Source, N: len(f.Prefer),
		Prefer: append([]bool(nil), f.Prefer...),
	}
	if !f.Then.IsZero() {
		p.Then = snapshotKeyedTail(f.Then)
	}
	return g.continueCoinFlipLocked(p)
}

// calledCoinFlipPause is the pause of a called flip whose call was
// answered.
func calledCoinFlipPause(spec CoinFlipSpec, call string) coinFlipPause {
	return coinFlipPause{
		Flipper: spec.Flipper, Source: spec.Source, N: spec.Coins,
		Called: true, Call: call, Question: spec.Question, AllowStop: spec.AllowStop,
		MaxUsefulWins: spec.MaxUsefulWins, Wins: spec.Wins, ThenKey: spec.ThenKey.key,
		Carry: copyUUIDs(spec.Carry), Nums: copyInts(spec.Nums), Words: copyStrings(spec.Words),
		Asked: copyAskedItem(spec.Asked),
	}
}

// continueCoinFlipLocked takes the flip as far as it goes without an
// answer: draw (or ask Pokey's question), the reflip window, then finish.
//
// Caller must hold g.mu (write).
func (g *Game) continueCoinFlipLocked(p coinFlipPause) error {
	if p.N <= 0 {
		return g.finishCoinFlipLocked(p)
	}
	if p.Stage == 0 && len(p.Faces) == 0 {
		// Edgar's Two-Headed Coin is read before this flip's events
		// exist, so "the first time each turn" sees an earlier flip only.
		forced := g.coinsComeUpHeadsLocked(p.Flipper)
		p.Faces, p.Won, p.ByDie = make([]bool, 0, p.N), make([]bool, 0, p.N), make([]bool, 0, p.N)
		if forced {
			// Every coin comes up heads and is won; nothing is drawn, as
			// before (the stream is not consulted for a forced coin's face
			// only on a called flip; an uncalled one draws below).
			p.Stage = -1
		}
	}
	// One stream for every coin drawn in this pass, as the flip always
	// drew them, so a flip nobody asks about draws exactly as before.
	var r *rand.Rand
	for len(p.Faces) < p.N {
		i := len(p.Faces)
		if p.Stage != -1 && p.ForDie == nil && p.AskedUpTo <= i && g.coinToD20Locked(p.Flipper) && g.playerInGameLocked(p.Flipper) {
			p.AskedUpTo = i + 1
			return g.askCoinPokeyRollLocked(p)
		}
		if r == nil {
			r = g.randForLocked(rngStream{kind: rngStreamFlip, player: p.Flipper, source: p.Source})
		}
		face, won := g.drawCoinLocked(r, &p, i)
		if p.Stage == -1 {
			face, won = true, true
		}
		p.Faces = append(p.Faces, face)
		p.Won = append(p.Won, won)
		p.ByDie = append(p.ByDie, false)
	}
	if p.Stage <= 0 {
		p.Stage = 1
	}
	return g.reflipCoinsLocked(p)
}

// drawCoinLocked draws coin i of p from the flip stream: the face and, for
// a called flip, whether it was won. Krark's Thumb doubles it (the player
// keeps a won coin, or the face they want), as before.
func (g *Game) drawCoinLocked(r *rand.Rand, p *coinFlipPause, i int) (face, won bool) {
	per := g.coinsPerFlipLocked(p.Flipper)
	if p.Called {
		for j := 0; j < per; j++ {
			if r.IntN(2) == 0 {
				won = true
			}
		}
		return (p.Call == "heads") == won, won
	}
	want := true
	if i < len(p.Prefer) {
		want = p.Prefer[i]
	}
	face = r.IntN(2) == 0
	for j := 1; j < per; j++ {
		if f := r.IntN(2) == 0; f == want {
			face = f
		}
	}
	return face, false
}

// coinToD20Locked reports whether `player` controls a CoinToD20 rule
// (Pokey). Caller must hold g.mu.
func (g *Game) coinToD20Locked(player uuid.UUID) bool {
	return g.controlsCoinFlipRuleLocked(player, func(r CoinFlipRule) bool { return r.CoinToD20 })
}

// d20ToCoinLocked reports whether `player` controls a D20ToCoin rule
// (Pokey). Caller must hold g.mu.
func (g *Game) d20ToCoinLocked(player uuid.UUID) bool {
	return g.controlsCoinFlipRuleLocked(player, func(r CoinFlipRule) bool { return r.D20ToCoin })
}

// controlsCoinFlipRuleLocked reports whether a permanent `player` controls
// carries a coin-flip rule `match` accepts.
func (g *Game) controlsCoinFlipRuleLocked(player uuid.UUID, match func(CoinFlipRule) bool) bool {
	if CatalogCoinFlipRules == nil || g.Battlefield == nil || player == uuid.Nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller != player {
			continue
		}
		key := catalogAbilityKeyOf(src)
		if key == "" {
			continue
		}
		if slices.ContainsFunc(CatalogCoinFlipRules(key), match) {
			return true
		}
	}
	return false
}

// askCoinPokeyRollLocked asks the flipper whether to roll a d20 instead of
// the next coin.
func (g *Game) askCoinPokeyRollLocked(p coinFlipPause) error {
	i := len(p.Faces)
	question := "You would flip a coin. You may instead roll a d20: 1–10 is tails and 11–20 is heads."
	if p.N > 1 {
		question = fmt.Sprintf("You would flip a coin (coin %d of %d). You may instead roll a d20: 1–10 is tails and 11–20 is heads.", i+1, p.N)
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  p.Flipper,
		Source:   p.Source,
		Question: question,
		Options:  []ChoiceOption{{Label: "Flip the coin"}, {Label: "Roll a d20 instead"}},
		ThenKey:  coinPokeyRollThen,
		dice:     &diceRollPause{Coin: copyCoinFlipPause(&p)},
	})
	return nil
}

// coinPokeyRollAnswered flips the coin, or rolls the d20 in its place.
func coinPokeyRollAnswered(g *Game, r OptionPicked) error {
	if r.dice == nil || r.dice.Coin == nil {
		return nil
	}
	p := *copyCoinFlipPause(r.dice.Coin)
	if r.Index != 1 {
		return g.continueCoinFlipLocked(p)
	}
	return g.RollDiceThenForEffect(DiceRoll{Player: p.Flipper, Source: p.Source, Sides: 20, N: 1, ResumeCoin: copyCoinFlipPause(&p)})
}

// coinFromDieLocked settles the coin a d20 stood in for (Pokey): 11 or more
// is heads, and the coin is announced as the die it was.
func (g *Game) coinFromDieLocked(p coinFlipPause, result int) error {
	face := result >= 11
	won := p.Called && (p.Call == "heads") == face
	p.Faces = append(append([]bool(nil), p.Faces...), face)
	p.Won = append(append([]bool(nil), p.Won...), won)
	p.ByDie = append(append([]bool(nil), p.ByDie...), true)
	return g.continueCoinFlipLocked(p)
}

// coinOffer is one way a player may reflip one coin now.
type coinOffer struct {
	card uuid.UUID
	slot int
	coin int
	m    DiceModifier
}

// coinOffersLocked lists every reflip `player` may make now.
func (g *Game) coinOffersLocked(p *coinFlipPause, player uuid.UUID) []coinOffer {
	if CatalogDiceModifiers == nil || g.Battlefield == nil {
		return nil
	}
	pl := g.playerByIDLocked(player)
	if pl == nil {
		return nil
	}
	var out []coinOffer
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller != player {
			continue
		}
		key := catalogAbilityKeyOf(src)
		if key == "" {
			continue
		}
		for slot, m := range CatalogDiceModifiers(key) {
			if !m.ReflipCoin || (!m.AnyPlayer && p.Flipper != player) {
				continue
			}
			if m.OncePerTurn && g.diceModifierUsedThisTurnLocked(ObjectRef{ID: src.InstanceID, Epoch: src.ObjectEpoch}, m.Label) {
				continue
			}
			if !g.diceModifierCostPayableLocked(pl, src, m) {
				continue
			}
			for coin := range p.Faces {
				if coin < len(p.ByDie) && p.ByDie[coin] {
					continue
				}
				out = append(out, coinOffer{card: src.InstanceID, slot: slot, coin: coin, m: m})
			}
		}
	}
	return out
}

// reflipCoinsLocked runs the reflip window: it asks the next player with a
// usable reflip, or finishes the flip when nobody has one left.
func (g *Game) reflipCoinsLocked(p coinFlipPause) error {
	if CatalogDiceModifiers != nil && p.Stage == 1 {
		for _, id := range g.diceAskOrderLocked(p.Flipper) {
			if slices.Contains(p.Passed, id) {
				continue
			}
			if offers := g.coinOffersLocked(&p, id); len(offers) > 0 {
				return g.askCoinReflipLocked(p, id, offers)
			}
		}
	}
	p.Stage = 2
	return g.finishCoinFlipLocked(p)
}

// coinFaceWord is "heads" or "tails".
func coinFaceWord(heads bool) string {
	if heads {
		return "heads"
	}
	return "tails"
}

// askCoinReflipLocked asks `player` whether to reflip one coin.
func (g *Game) askCoinReflipLocked(p coinFlipPause, player uuid.UUID, offers []coinOffer) error {
	options := []ChoiceOption{{Label: "Don't reflip"}}
	carry := make([]uuid.UUID, 0, len(offers))
	var nums []int
	flipper := g.playerNameLocked(p.Flipper)
	for _, o := range offers {
		label := fmt.Sprintf("%s: reflip %s's %s (coin %d)", o.m.Label, flipper, coinFaceWord(p.Faces[o.coin]), o.coin+1)
		if o.m.TapSelf || o.m.TapSymbol {
			label += " (tap it)"
		}
		options = append(options, ChoiceOption{Label: label, Cards: []uuid.UUID{o.card}, ManaCost: o.m.Mana, LifeCost: o.m.Life})
		carry = append(carry, o.card)
		nums = append(nums, o.slot, o.coin)
	}
	question := fmt.Sprintf("%s flipped %s. You may reflip a coin.", flipper, g.coinFacesShown(&p))
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   offers[0].card,
		Question: question,
		Options:  options,
		ThenKey:  coinReflipThen,
		Carry:    carry,
		Nums:     nums,
		dice:     &diceRollPause{Coin: copyCoinFlipPause(&p)},
	})
	return nil
}

// coinFacesShown is the coins as a prompt shows them: "heads", or "heads,
// tails".
func (g *Game) coinFacesShown(p *coinFlipPause) string {
	out := ""
	for i, f := range p.Faces {
		if i > 0 {
			out += ", "
		}
		out += coinFaceWord(f)
		if i < len(p.ByDie) && p.ByDie[i] {
			out += " (a d20)"
		}
	}
	return out
}

// coinReflipAnswered reflips the chosen coin, or records the pass, and goes
// on with the window.
func coinReflipAnswered(g *Game, r OptionPicked) error {
	if r.dice == nil || r.dice.Coin == nil {
		return nil
	}
	p := *copyCoinFlipPause(r.dice.Coin)
	i := r.Index - 1
	pass := func() error {
		p.Passed = append(p.Passed, r.Chooser)
		return g.reflipCoinsLocked(p)
	}
	if r.Index <= 0 || i >= len(r.Carry) || 2*i+1 >= len(r.Nums) {
		return pass()
	}
	slot, coin := r.Nums[2*i], r.Nums[2*i+1]
	src := g.diceBattlefieldCardLocked(r.Carry[i])
	if src == nil || coin < 0 || coin >= len(p.Faces) || (coin < len(p.ByDie) && p.ByDie[coin]) {
		return pass()
	}
	mods := CatalogDiceModifiers(catalogAbilityKeyOf(src))
	if slot < 0 || slot >= len(mods) || !mods[slot].ReflipCoin {
		return pass()
	}
	m := mods[slot]
	ref := ObjectRef{ID: src.InstanceID, Epoch: src.ObjectEpoch}
	if !g.payDiceModifierRestLocked(r.Chooser, src, m, uuid.Nil) {
		return pass()
	}
	// A reflip is a flip (Krark's Thumb doubles it); it is not the first
	// flip of the turn, so Edgar's coin does not make it heads.
	face, won := g.drawCoinLocked(g.randForLocked(rngStream{kind: rngStreamFlip, player: p.Flipper, source: p.Source}), &p, coin)
	p.Faces[coin], p.Won[coin] = face, won
	p.Passed = nil
	cause := ref
	g.EmitEvent(Event{
		Kind: EventDieModified, Actor: r.Chooser, CardID: ref.ID, CauseSource: &cause,
		Target: p.Flipper, Source: p.Source, Label: m.Label, Sides: 2, Amount: boolInt(face),
	})
	return g.reflipCoinsLocked(p)
}

// boolInt is 1 for true.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// finishCoinFlipLocked announces the coins that were flipped (one
// EventFlipCoin each, in one batch) and runs the continuation.
//
// Caller must hold g.mu (write).
func (g *Game) finishCoinFlipLocked(p coinFlipPause) error {
	batch := g.eventSeq + 1
	for i, face := range p.Faces {
		if i < len(p.ByDie) && p.ByDie[i] {
			continue
		}
		ev := Event{Kind: EventFlipCoin, Actor: p.Flipper, Source: p.Source, Label: coinFaceWord(face), Won: i < len(p.Won) && p.Won[i], BatchSeq: batch}
		if p.Called {
			ev.Call = p.Call
		}
		g.EmitEvent(ev)
	}
	if p.ForDie != nil {
		// Pokey: tails is 1 and heads is 20, on the dice the coins stood
		// in for, in order.
		d := restoreDiceRollPause(p.ForDie)
		rolls := append([]int(nil), d.Rolls...)
		k := 0
		for i := range rolls {
			if !d.flipped(i) || k >= len(p.Faces) {
				continue
			}
			rolls[i] = 1
			if p.Faces[k] {
				rolls[i] = 20
			}
			k++
		}
		d.Rolls = rolls
		return g.continueDiceRollLocked(*d)
	}
	if p.Called {
		spec := CoinFlipSpec{
			Flipper: p.Flipper, Source: p.Source, Question: p.Question, Coins: p.N,
			AllowStop: p.AllowStop, MaxUsefulWins: p.MaxUsefulWins, Wins: p.Wins,
			ThenKey: CoinFlipThen{key: p.ThenKey}, Carry: copyUUIDs(p.Carry), Nums: copyInts(p.Nums),
			Words: copyStrings(p.Words), Asked: copyAskedItem(p.Asked),
		}
		result := CoinFlipResult{Call: p.Call, Faces: append([]bool(nil), p.Faces...), Won: append([]bool(nil), p.Won...)}
		if err := g.runCoinFlipThen(spec, result); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, Actor: p.Flipper, Source: p.Source, ErrorMsg: err.Error()})
		}
		return nil
	}
	if p.Then == nil {
		return nil
	}
	return g.runKeyedFlipTailLocked(restoreKeyedTail(p.Then), p.Faces)
}

// runKeyedFlipTailLocked runs an uncalled flip's continuation, told the
// faces.
func (g *Game) runKeyedFlipTailLocked(t KeyedTail, faces []bool) error {
	if t.IsZero() {
		return nil
	}
	tailMu.RLock()
	body := tailBodies[t.Ref.key]
	tailMu.RUnlock()
	if body == nil {
		return nil
	}
	return body(g, TailOutcome{Tail: copyKeyedTail(t), Amount: len(faces), Faces: append([]bool(nil), faces...)})
}

// The dice side of Pokey: "If you would roll a d20, you may instead flip a
// coin. Tails is 1 and heads is 20. (It counts as flipping a coin, not
// rolling a die.)" An on-disk key: never renamed, never reused.
const dicePokeyFlipKey = "dice/pokey-flip"

var dicePokeyFlipThen OptionPickThen

func init() {
	dicePokeyFlipThen = RegisterOptionPickThen(dicePokeyFlipKey, dicePokeyFlipAnswered)
}

// askDicePokeyFlipLocked asks the roller how many of the d20s to flip a
// coin for instead: one option per count, 0 first.
func (g *Game) askDicePokeyFlipLocked(p diceRollPause) error {
	options := []ChoiceOption{{Label: "Roll the d20"}}
	if p.Roll.N > 1 {
		options[0].Label = fmt.Sprintf("Roll all %d d20s", p.Roll.N)
	}
	for k := 1; k <= p.Roll.N; k++ {
		label := "Flip a coin instead (tails is 1, heads is 20)"
		if p.Roll.N > 1 {
			label = fmt.Sprintf("Flip a coin instead of %d of the d20s (tails is 1, heads is 20)", k)
		}
		options = append(options, ChoiceOption{Label: label})
	}
	pause := p
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  p.Roll.Player,
		Source:   p.Roll.Source,
		Question: "You would roll a d20. You may instead flip a coin.",
		Options:  options,
		ThenKey:  dicePokeyFlipThen,
		dice:     &pause,
	})
	return nil
}

// dicePokeyFlipAnswered marks the dice a coin stands in for, then rolls.
func dicePokeyFlipAnswered(g *Game, r OptionPicked) error {
	if r.dice == nil {
		return nil
	}
	p := *r.dice
	p.PokeyAsked = true
	if k := r.Index; k > 0 && k <= p.Roll.N {
		flipped := make([]bool, p.Roll.N)
		for i := 0; i < k; i++ {
			flipped[i] = true
		}
		p.Flipped = flipped
	}
	return g.continueDiceRollLocked(p)
}

// unknownDiceRollPauseKeys lists the continuations a written dice pause
// names that this binary lacks: its tail, and a coin flip riding it
// (S10-07) with the keys that flip names.
func unknownDiceRollPauseKeys(d *diceRollPauseSnapshot) []string {
	if d == nil {
		return nil
	}
	out := unknownKeyedTail(d.Then)
	out = append(out, unknownCoinFlipPauseKeys(d.ResumeCoin)...)
	return append(out, unknownCoinFlipPauseKeys(d.Coin)...)
}

// unknownCoinFlipPauseKeys lists the continuations a written coin flip
// names that this binary lacks.
func unknownCoinFlipPauseKeys(p *coinFlipPause) []string {
	if p == nil {
		return nil
	}
	var out []string
	if p.Called && p.ThenKey != "" && !KnownCoinFlipThen(p.ThenKey) {
		out = append(out, "coin-flip continuation "+p.ThenKey)
	}
	out = append(out, unknownKeyedTail(p.Then)...)
	return append(out, unknownDiceRollPauseKeys(p.ForDie)...)
}
