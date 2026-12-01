package game

// exiled_counter_keywords.go — a static ability that reads the keywords of
// cards in exile (#5458). Rayami, First of the Fallen is the card:
//
//	"If a nontoken creature would die, exile that card with a blood
//	 counter on it instead.
//	 As long as an exiled creature card with a blood counter on it has
//	 flying, Rayami has flying. The same is true for first strike, double
//	 strike, deathtouch, haste, hexproof, indestructible, lifelink, menace,
//	 protection, reach, trample, and vigilance."
//
// The first ability is Dauthi Voidwalker's replacement
// (ReplacementEvent.ExileCounter). The second is a layer 6 static of the
// permanent's own (CR 613.1f) whose inputs are cards in exile. A card in
// exile has no layered characteristics, so what it "has" is what it prints
// (plus a keyword counter, CR 122.1b), which is exactly what
// forEachAbilityToken answers off the battlefield. This file is that read,
// for a layer pass: it walks the exile zone and nothing else, so the pass
// that calls it does not depend on its own output.
//
// "Protection" is every protection the exiled cards have, each with its
// own quality (CR 702.16a): an exiled card with protection from red gives
// protection from red. The protection tokens are copied as they are.

// KeywordsOfExiledCreatureCardsWithCounterLocked returns the ability
// tokens, among `keywords` (canonical tokens: "flying", "first strike"),
// that at least one creature card in exile with a `counter` counter on it
// has, in the order of `keywords`; and, when `protection` is set, every
// protection token any of those cards has, in the order found, each once.
// A face-down card gives nothing: its characteristics are hidden (CR 406.3).
//
// Caller must hold g.mu (a layer pass does).
func (g *Game) KeywordsOfExiledCreatureCardsWithCounterLocked(counter string, keywords []string, protection bool) []string {
	if g.Exile == nil || counter == "" {
		return nil
	}
	has := map[string]bool{}
	var prot []string
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.FaceDown || c.Counters[counter] <= 0 || !c.IsCreature() {
			continue
		}
		forEachAbilityToken(c, func(tok string) bool {
			if protection {
				if _, ok := ParseProtectionQuality(tok); ok && !has[tok] {
					prot = append(prot, tok)
				}
			}
			has[tok] = true
			return true
		})
	}
	var out []string
	for _, kw := range keywords {
		if has[kw] {
			out = append(out, kw)
		}
	}
	return append(out, prot...)
}
