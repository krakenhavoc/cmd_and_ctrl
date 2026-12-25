package testsr

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// TestReanimatingActivationsDeclareIt pins #7625: an activated or loyalty
// ability that puts a targeted creature card onto the battlefield under its
// controller's control, to stay, declares it, as the spells that do the same
// have since #3161. Not here: one that costs X, one whose creature leaves at
// a set time (Lukka, Coffin Queen) or comes back changed (Xu-Ifit, The
// Master), one that asks for more as it resolves (Daretti), and those that
// return only another kind of card.
func TestReanimatingActivationsDeclareIt(t *testing.T) {
	for _, tc := range []struct{ name, oracleID, label string }{
		{"Ajani, Adversary of Tyrants", "b25bea73-7444-4ee2-8022-611461506117", "−2:"},
		{"Altar of Bhaal", "0a364b66-95df-480b-a733-e90f6d5c4d2b", "{2}{B}, {T}, Exile a creature you control:"},
		{"Bonecaller Cleric", "fe8d2874-c626-4d4e-a7f5-11c175a2b3bb", "{3}{B}, Sacrifice this creature:"},
		{"Broodheart Engine", "1b759831-abe8-4996-a897-3c6d6d30a1c7", "{2}{B}{G}, {T}, Sacrifice this artifact:"},
		{"Chief Medical Officer (Rank)", "53310037-4e69-46eb-8025-1126a668700f", "Resuscitation Pack — {5}:"},
		{"Demon of Dark Schemes", "2b2f2abd-6c0f-49a5-a44b-f366614c944d", "{2}{B}, Pay {E}{E}{E}{E}:"},
		{"Doomed Necromancer", "155422a0-a0cd-4399-8ed9-fa68ac2c80a6", "{B}, {T}, Sacrifice this creature:"},
		{"Geth, Thane of Contracts", "b868de48-3271-4f33-94a4-3dd9b67dd72c", "{1}{B}{B}, {T}:"},
		{"Gravewaker", "7ceec1c7-c1f9-4d47-a203-6ee98c5d30d2", "{5}{B}{B}:"},
		{"Hell's Caretaker", "2f0d797e-d897-453d-92b6-a90e1a548dc5", "{T}, Sacrifice a creature:"},
		{"Hell's Caretaker Avatar", "1b035589-31eb-49a8-9677-692547091ba7", "{3}, Sacrifice a creature:"},
		{"Liliana the Repentant", "5eb4403f-f199-4f75-a7c6-e76783f9b07d", "Exhaust — {5}{B}:"},
		{"Liliana, Death's Majesty", "7fca595e-1902-40fd-a359-622caa612b6a", "−3:"},
		{"Nicol Bolas, the Arisen", "55e4b27e-5447-4fc2-8cae-a03e344600c6#1", "−4:"},
		{"Nighteyes the Desecrator", "1373fa8d-0a39-4451-a482-ce2071438dc8#1", "{4}{B}:"},
		{"Obsessive Stitcher", "e8210145-a6ac-4f84-a74c-a5799c5e9434", "{2}{U}{B}, {T}, Sacrifice this creature:"},
		{"Order of Whiteclay", "16c46eaf-7a31-4957-ab7c-ff07fbbd9ddc", "{1}{W}{W}, {Q}:"},
		{"Priest of Fell Rites", "ec6ccd8f-cc75-4a50-8639-f4ec31a280aa", "{T}, Pay 3 life, Sacrifice this creature:"},
		{"Propagator Primordium", "ba399fe7-3597-49e2-a291-6051e52d27aa", "Remove three spore counters from Propagator Primordium:"},
		{"Ral Zarek, Guest Lecturer", "0dc76b7f-6405-44a1-8c55-31fa480ff70b", "−2:"},
		{"Reaping Willow", "ce60402c-34cd-44fe-ae1d-4a5404298f5b", "{1}{W/B}, Remove two counters from this creature:"},
		{"Scarecrone", "f45716dc-c613-4b14-865d-419395fb02f6", "{4}, {T}:"},
		{"Seedship Broodtender", "15c994b9-901a-46d6-804b-24560a14a481", "{3}{B}{G}, Sacrifice this creature:"},
		{"The Cinematic Phoenix", "35358853-7443-4f3f-8922-fbcfc88bbd81", "{1}, {T}:"},
		{"Whisper, Blood Liturgist", "496ab82e-24a9-4a74-ba4b-992c7309b44a", "{T}, Sacrifice two creatures:"},
	} {
		spec, ok := effects.Lookup(tc.oracleID)
		if !ok {
			t.Errorf("%s is not registered", tc.name)
			continue
		}
		found := false
		for _, a := range spec.Activated {
			if !strings.HasPrefix(a.Label, tc.label) {
				continue
			}
			found = true
			targets := a.Purpose.Targets
			if targets == nil || len(*targets) != 1 || !(*targets)[0].Reanimates || (*targets)[0].ReanimatesForTurn {
				t.Errorf("%s: %q declares targets %+v, want one that reanimates", tc.name, a.Label, targets)
			}
		}
		if !found {
			t.Errorf("%s has no row %q", tc.name, tc.label)
		}
	}
}
