package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// saga_chapters.go is #6719's Config.PriceSagaChapters: an opposing
// Saga, as a removal target, is worth the chapters it has left.
//
// A Saga is sacrificed after its final chapter resolves (CR 704.5s), and
// a chapter whose lore counter is already on it has triggered. So
// destroying one denies its controller only the chapters still to come.
// In judged17's judged-b602e94c-920-s3, Loran of the Third Path's
// destroy went at The Mending of Dominaria at lore 1 (+3.44), priced as
// a whole permanent, over an opponent's Guardian Project (+3.04) and
// Elemental Bond (+2.16), two draw engines that stay. With two of three
// chapters left the Saga is priced at two thirds, below Guardian Project.
//
// A Saga creature and a Saga that transforms are left as they
// were: its body or its back face outlasts the chapters.

// sagaShareLeft is the share of an opposing noncreature Saga's chapters
// still to come, in [0, 1]; 1 for every other permanent.
func sagaShareLeft(c *protocol.CardView) float64 {
	if c == nil || isCreature(c) || c.Layout == "transform" {
		return 1
	}
	last := sagaFinalChapter(c)
	if last <= 0 {
		return 1
	}
	left := last - c.Counters["lore"]
	if left <= 0 {
		return 0
	}
	if left >= last {
		return 1
	}
	return float64(left) / float64(last)
}
