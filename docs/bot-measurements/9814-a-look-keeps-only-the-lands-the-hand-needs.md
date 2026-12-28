# A scry or surveil keeps only the lands the hand needs (#9814, S75)

data142's DATA round: 48 all-heuristic games on develop `b0e0ebc8f` (six
four-seat precon tables and four heads-up pairings, seeds 14210000 +
100·t and 14230000 + 100·t, `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log-mode all`).

**The window.** Seed 14210600, round 8 (game turn 30), heuristic2 on
`mkc-revenant-recon`: Master of Death's surveil 2, with Enhanced
Surveillance's +2, showed Swamp, Swamp, River of Tears and Labyrinth of
Skophos. The bot had five sources (four Islands and a Swamp), no land in
hand, and Charnel Serenade ({4}{B}{B}) one mana and one {B} short. It
kept all four on top: "keep all on top" 0.00, each land alone to the
graveyard −0.50, all four −2.00.

**The cause.** `drawFit` (`draw_fit.go`, #7331) prices a shown land as a
wanted draw (1.5 × ManaSource) whenever a hand card is within `drawReach`,
and it prices each land alone. An answer never counted the lands it kept
on top, so binning any land cost the same as binning the one the hand
needed. Every land also got one keep score, so `legal` offered none of
#9141's "keep the k best" answers.

**The fix.** `Config.LookLandsFillOnce` (`look_lands_fill.go`), on in
`DefaultConfig` and off in `BaselineConfig`:

- `lookFillsHand`: the kept lands, with the sources and the lands in hand,
  reach LandsWanted, and every hand card within `drawReach` can be cast
  with them, its mana value and each colour's pips. When an answer's kept
  lands do that, each land it sends away is priced as a late land
  (ManaSource × 0.3), in the surveil (`surveilValue`) and the scry pricing
  alike.
- `lookRankLands`, in the ranking hook (`scryKeepScores`): of the shown
  lands, the fewest that fill the hand (those making a missing colour
  first, then in the order shown) keep a wanted draw's score, and the rest
  get a late land's. The lands are now ranked, so `legal` offers "keep the
  land the hand needs, the rest away". Lands that don't fill the hand even
  all together change nothing.

Off: `heuristic-without:LookLandsFillOnce`.

**The window replayed** (`boteval arena`, the same table and seed): round 8
answers "Surveil 4: keep Swamp on top, the rest to graveyard" (+2.10), over
"keep Swamp, Swamp" (+1.40) and one land binned (+0.70). The game then
differs; heuristic1 wins both.

| run | games | current wins | share (95% CI) | Elo | same policy won both seatings |
|---|---:|---:|---|---:|---|
| three surveil and scry precon tables, seeds 98140000–98140011, against `heuristic-without:LookLandsFillOnce` | 72 | 36 | 50.0% (38.7–61.3%) | +0 (−80 to +80) | 2 (current 1, baseline 1), 34 split |
| curated against the pin `7f9090ce8b6f`, `--seeds 4`, develop `b0e0ebc8f` | 24 | 14 | 58.3% (38.8–75.5%) | +58 (−79 to +196) | 4 (current 3, baseline 1), 8 split |
| the same, the branch | 24 | 14 | 58.3% (38.8–75.5%) | +58 (−79 to +196) | the same winner on the same turn in all 24 |

The head-to-head tables were `mkc-revenant-recon, mkc-deep-clue-sea,
dsc-miracle-worker, m3c-graveyard-overdrive`; `mkc-revenant-recon,
lcc-explorers-of-the-deep, dsc-jump-scare, otc-grand-larceny`; and
`mkc-deep-clue-sea, dsc-miracle-worker, lcc-ahoy-mateys,
mkc-deadly-disguise` (turn budget 40). 0 stalls in every run. The strength
suite is 2794 / 2983 on develop and on the branch (judged 2380 / 2569),
with 0 new misses.

**Kept on.** It is neutral in games: a surveil that shows several lands to
a hand one land short is rare (one window in data142's 48 games). It
removes a plain misplay: four dead draws kept on top when one land was
enough.

Tests: `heuristic/look_lands_fill_test.go`. The logged window keeps one
Swamp and bins the rest, and keeps all four with the switch off. Four
Islands and no {B} source keep both Swamps of Swamp, Island, Swamp,
Island. Lands that don't fill the hand together aren't ranked.
