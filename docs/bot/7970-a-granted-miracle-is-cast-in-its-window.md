# A granted miracle is cast in its window (#7970, S75)

A miracle cast is offered while the card's miracle trigger resolves, and
the bot's pass ends it for good (CR 702.94a). The wait-for-the-main-phase
gate ([`3566-extra-and-skipped-turns.md`](3566-extra-and-skipped-turns.md),
`Config.WaitForMainFromHand`) let a printed miracle through by its
alternative-cost key, `miracle`. The miracle that Aminatou, Veil Piercer
grants every enchantment card in its controller's hand is keyed
`granted-miracle`, so the gate held it "for the main phase", which offers
only the full cost. A hold's pass (`hold for an opponent's turn: …` and the
other three of `free_before_hold.go`) threw a miracle away too.

With `Config.MiracleWindowCloses` (`miracle_window.go`) a granted miracle
closes before the main phase like a printed one, and when a hold's pass
would end the window the best miracle cast priced above `PassThreshold` is
made in its place. The held card stays in hand, and the next window
decides the hold again.

In #3615 judged64 the dsc-miracle-worker seat was offered 15 granted
miracle casts in 24 games and took none. `judged-1d141191-769-s3` (Fate
Unraveler for {B}, the gate) and `judged-045734f6-864-s1` (Soaring
Lightbringer for {W} beside a held Stroke of Midnight, the hold) pin it.
`judged-d9a33676-792-s1` (Cramped Vents for {B}) is a known miss for
another cause: a Room in hand projects no ability rows, so its door's
damage is unpriced (#8251).

`BaselineConfig()` turns it off, and `heuristic-without:MiracleWindowCloses`
seats today's heuristic without it. The measurement is
[`../bot-measurements/7970-a-granted-miracle-cast-in-its-window.md`](../bot-measurements/7970-a-granted-miracle-cast-in-its-window.md).
