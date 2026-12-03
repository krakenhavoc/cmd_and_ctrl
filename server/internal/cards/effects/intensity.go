package effects

// intensity.go — the catalog side of S82 GAP7 seam S7-14 (#6479):
// Intensity, an MTG Arena mechanic. The engine half is game/intensity.go.
//
//	"Starting intensity N"                     Spec.StartingIntensity: Intensity(N)
//	"X's intensity" / "this spell's intensity"  SourceIntensity(ctx)
//	"<this> intensifies (by N)"                 IntensifySelf{N}
//	"cards you own named X intensify by N"      IntensifyOwnedNamed{N}
//	"all Chorus cards you own intensify by N"   IntensifyOwnedWithSubtype{Subtype: "Chorus", N}
//
// An intensify is perpetual: it follows the card into every zone.

// Intensity is Spec.StartingIntensity's value: "Starting intensity n".
func Intensity(n int) *int { return &n }

// SourceIntensity is the intensity of the resolving item's source card
// ("this spell's intensity", "Great Desert Hellion's intensity"), read
// from the card wherever it is now: an intensity is the card's, so a
// source that has left the battlefield still has it (CR 608.2h's
// last-known information is the same number).
func SourceIntensity(ctx *Context) int {
	return ctx.Game.IntensityForEffect(ctx.Source())
}

// IntensifySelf is "<this permanent> intensifies (by N)": the item's
// own source card, while it is still the permanent that made the item
// (CR 400.7). "Intensifies" alone is N 1; N <= 0 does nothing (Quickbeast
// Amulet's "by X, where X is that creature's power" with power 0).
type IntensifySelf struct{ N int }

func (s IntensifySelf) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Game.AbilitySourceGoneForEffect(ctx.Item) {
		return nil
	}
	ctx.Game.IntensifyForEffect(intensifySourceName(ctx), s.N, ctx.Source())
	return nil
}

// IntensifyOwnedNamed is "cards you own named <Name> intensify by N":
// every card the item's controller owns with that name in every zone of
// the game (OwnedCardsNamed), the source itself among them wherever it
// is. Name "" is the source card's own name.
type IntensifyOwnedNamed struct {
	Name string
	N    int
}

func (s IntensifyOwnedNamed) Apply(ctx *Context) error {
	name := s.Name
	if name == "" {
		src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
		if !ok {
			return nil
		}
		name = src.Name
	}
	ids := OwnedCardsNamed(ctx.Game, ctx.Controller(), name)
	ctx.Game.IntensifyForEffect(intensifySourceName(ctx), s.N, ids...)
	return nil
}

// IntensifyOwnedWithSubtype is "all <Subtype> cards you own intensify by
// N" (the Chorus cards): every card the item's controller owns with the
// subtype in every zone of the game.
type IntensifyOwnedWithSubtype struct {
	Subtype string
	N       int
}

func (s IntensifyOwnedWithSubtype) Apply(ctx *Context) error {
	ids := ctx.Game.OwnedCardsWithSubtypeForEffect(ctx.Controller(), s.Subtype)
	ctx.Game.IntensifyForEffect(intensifySourceName(ctx), s.N, ids...)
	return nil
}

func intensifySourceName(ctx *Context) string {
	if src, ok := ctx.Game.LookupCardForEffect(ctx.Source()); ok {
		return src.Name
	}
	return ""
}
