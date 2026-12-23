package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// look_purposes.go is Config.ReadLookPurposes (#7411): a card offered by a
// look at the library says what it does.
//
// The options of a library search have carried `purpose` since #6634, but
// those of a look (choose_cards over library cards: Dragonlord Ojutai's pick
// into hand, a hideaway) carried neither `purpose` nor `ability_rows`, and
// the library zone has neither. Every price that reads a declaration
// (tutorBoardValue's returned body and idle removal, resolvedValueFor's
// sweep) saw a blank card there. Dragonlord Ojutai took Rapid Hybridization,
// which gives back a 3/3, over Swords to Plowshares
// (judged-07d9ad78-896-s1), and Evercoat Ursine hid Oversimplify behind the
// bot's own wide board (judged-b99ff3f4-1464-s2). The server now stamps both
// fields on those options, as it does on a hand card.
//
// Off, the arena's `heuristic-lookpurposeflat`, the bot prices such a pick
// as if the fields were absent.

// withoutLookPurposes is ch with purpose and ability_rows taken off its
// options. A search's options are left alone: they carried their purpose
// before the switch existed. The view is read-only, so a changed prompt is
// a copy.
func withoutLookPurposes(ch *protocol.PendingChoiceView) *protocol.PendingChoiceView {
	if ch.Kind == choiceSearchLibrary {
		return ch
	}
	var opts []protocol.CardView
	for i := range ch.Options {
		if ch.Options[i].Purpose == nil && ch.Options[i].AbilityRows == nil {
			continue
		}
		if opts == nil {
			opts = append(opts, ch.Options...)
		}
		opts[i].Purpose, opts[i].AbilityRows = nil, nil
	}
	if opts == nil {
		return ch
	}
	out := *ch
	out.Options = opts
	return &out
}
