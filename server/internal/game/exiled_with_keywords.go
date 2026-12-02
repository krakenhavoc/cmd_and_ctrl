package game

// exiled_with_keywords.go — a static ability that reads the keywords of the
// cards "exiled with" its own permanent (#5605). Death-Mask Duplicant is the
// card:
//
//	"As long as a card exiled with this creature has flying, this creature has
//	 flying. The same is true for fear, first strike, double strike, haste,
//	 landwalk, protection, and trample."
//
// It is Rayami's read (exiled_counter_keywords.go) over the cards linked to the
// source OBJECT instead of the cards with a counter. A card in exile has only
// its printed characteristics (plus a keyword counter, CR 122.1b), which is what
// forEachAbilityToken answers off the battlefield.

// KeywordsOfCreatureCardsExiledWithLocked returns the ability tokens, among
// `keywords` (canonical tokens), that at least one creature card exiled with
// `source` has, in the order of `keywords`; then, when `landwalk` is set, every
// landwalk token any of those cards has; then, when `protection` is set, every
// protection token any of them has, each once, in the order found. A face-down
// card gives nothing (CR 406.3).
//
// Caller must hold g.mu (a layer pass does).
func (g *Game) KeywordsOfCreatureCardsExiledWithLocked(source PermissionCardRef, keywords []string, landwalk, protection bool) []string {
	has := map[string]bool{}
	var walks, prot []string
	for _, c := range g.ExiledWithForEffect(source) {
		if c.FaceDown || !c.IsCreature() {
			continue
		}
		forEachAbilityToken(c, func(tok string) bool {
			if landwalk && IsLandwalkToken(tok) && !has[tok] {
				walks = append(walks, tok)
			}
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
	out = append(out, walks...)
	return append(out, prot...)
}
