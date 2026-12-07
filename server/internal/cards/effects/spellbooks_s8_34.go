package effects

// spellbooks_s8_34.go — the spellbooks S82 GAP8 seam S8-34 (#6479; owner
// answer Q16 of s82/GAP8PLAN.md) adds, names only, transcribed from the
// Wizards card image galleries cited in
// s82/data/q16_digital_definitions.json. Every card's data still comes
// from Scryfall (spellbook_cards_s8_34.go). Filed into spellbooks.go's
// map at package init, before any card's init calls CheckSpellbook.
func init() {
	for owner, names := range map[string][]string{
		// Alchemy: New Capenna card image gallery, "Bind to Secrecy's
		// spellbook includes the following cards:"
		// https://magic.wizards.com/en/news/card-image-gallery/alchemy-new-capenna-card-image-gallery
		"Bind to Secrecy": {
			"Reassembling Skeleton", "Unmarked Grave", "Strategic Planning", "Corpse Churn",
			"Corpse Hauler", "Durable Coilbug", "Necrotic Wound", "Obsessive Stitcher",
			"Gorging Vulture", "Liliana's Elite", "Courier Bat", "Locked in the Cemetery",
			"Fear of Death", "Naga Oracle", "Wonder",
		},
		// Alchemy: Innistrad card image gallery, "Ominous Traveler's
		// spellbook includes the following cards:" (a double-faced card
		// by its front face, the name its record is filed under).
		// https://magic.wizards.com/en/news/card-image-gallery/alchemy-innistrad
		"Ominous Traveler": {
			"Dominating Vampire", "Vampire Socialite", "Stromkirk Bloodthief", "Falkenrath Pit Fighter",
			"Wolfkin Outcast", "Howlpack Piper", "Tovolar, Dire Overlord", "Patrician Geist",
			"Shipwreck Sifters", "Steelclad Spirit", "Heron-Blessed Geist", "Archghoul of Thraben",
			"Champion of the Perished", "Headless Rider", "Bladestitched Skaab",
		},
	} {
		if _, dup := spellbooks[owner]; dup {
			panic("effects: spellbook " + owner + " is checked in twice")
		}
		spellbooks[owner] = names
	}
}
