package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_07_helpers.go — S82 seam S10-07 (#6479): an uncalled coin flip
// whose rest is a registered tail, so the flip can wait for a Goblin
// Bookie's reflip or Pokey's d20 (game/coin_flip_door.go).

// FlipCoins is "flip N coins" that nobody calls (CR 705.2: only the face
// matters) with the rest of the effect after it. Prefer is the face the
// flipper wants for each coin (one entry per coin; HeadsWanted when the
// card says nothing), read only when Krark's Thumb has them keep one of
// several. Then is a registered tail (CoinFacesTail), told the faces; it
// runs against the resolving item, carried as data, so a table waiting on
// a reflip is a restore point. TailN and TailCarry are what the tail reads
// besides (TailOutcome.Tail.N and .Carry).
type FlipCoins struct {
	Prefer    []bool
	Then      game.TailRef
	TailN     int
	TailCarry []uuid.UUID
	// Player flips instead of the effect's controller when set (Mana
	// Clash: "you and target opponent each flip a coin").
	Player uuid.UUID
}

// Apply flips the coins.
func (f FlipCoins) Apply(ctx *Context) error {
	var then game.KeyedTail
	if f.Then.Key() != "" {
		then = WithN(ctx.ItemTail(f.Then), f.TailN)
		then.Carry = append([]uuid.UUID(nil), f.TailCarry...)
	}
	d := RandomDraw(ctx)
	if f.Player != uuid.Nil {
		d.Player = f.Player
	}
	return ctx.Game.FlipCoinsThenForEffect(game.UncalledFlip{Player: d.Player, Source: d.Source, Prefer: f.Prefer, Then: then})
}

// HeadsWanted is n coins on each of which heads is wanted: the face every
// flip that does not say otherwise is better off with (Ral Zarek's extra
// turns).
func HeadsWanted(n int) []bool {
	if n <= 0 {
		return nil
	}
	out := make([]bool, n)
	for i := range out {
		out[i] = true
	}
	return out
}

// CoinFacesTail registers the rest of an uncalled flip, told the faces
// (true for heads). Call it once, from a package-level var; the key is an
// on-disk identity (ledgered "tail <key>"): never renamed, never reused.
func CoinFacesTail(key string, body func(ctx *Context, faces []bool, o game.TailOutcome) error) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		return body(ctx, o.Faces, o)
	})
}

// CountHeads is how many of faces are heads.
func CountHeads(faces []bool) int {
	n := 0
	for _, h := range faces {
		if h {
			n++
		}
	}
	return n
}
