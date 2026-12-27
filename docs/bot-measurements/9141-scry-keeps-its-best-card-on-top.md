# A scry keeps its best card on top and can send several away (#9141, S75)

look11's audit of the heuristic's scry, surveil and library-top choices
(the #8362 look-ahead series). `legal` offered a scry or a surveil four
answers: keep all in the order seen, all away, and exactly one away with
the rest in the order seen. The heuristic never priced `top_order`. So the
kept cards were never reordered, and two of three could not go away.

- **legal** (`scry_order.go`): when the seat's `Options.OrderSearch`
  (#8154's hook) ranks the shown cards and the ranks differ, it also offers
  "keep the k best, best first, the rest away" for each k, and keep all with
  each card pulled to the front. Without the hook, or with every card ranked
  the same, the answers are exactly the four they were.
- **heuristic** `Config.ScryKeepsByRank` (`scry_rank.go`), on in
  `DefaultConfig` and off in `BaselineConfig`. `SearchOrder` ranks a scry's
  or a surveil's own cards by the price of keeping each, the negative of the
  price of sending that card alone away. The answer is also priced by its
  top card, a tenth of what that card's draw value falls short of the best
  kept card's, so which cards are kept never changes. A card the bot can't
  cast next turn over the land it needs, with no land in hand, is priced as
  a dead draw (`topStrandsLand`, #6764). Off:
  `heuristic-without:ScryKeepsByRank`.

| run | games | current wins | share (95% CI) | Elo | same policy won both seatings |
|---|---:|---:|---|---:|---|
| curated, seeds 1000–1047, against `heuristic-without:ScryKeepsByRank` | 288 | 143 | 49.7% (43.9–55.4%) | −2 (−42 to +38) | 1 (current 0, baseline 1), 143 split |
| precon, seeds 1000–1015, the same | 192 | 96 | 50.0% (43.0–57.0%) | +0 (−49 to +49) | 4 (2 each way), 92 split |
| curated against the pin `7f9090ce8b6f`, `--seeds 4`, develop `c0f503768` | 24 | 14 | 58.3% (38.8–75.5%) | +58 (−79 to +196) | |
| the same, the branch | 24 | 14 | 58.3% (38.8–75.5%) | +58 (−79 to +196) | the same winner on the same turn in all 24 |

0 stalls in every run. The strength suite is 2768 / 2959 on develop and on
the branch, with 0 new misses. Its positions store the moves the bot was
offered, so they never hold the new answers.

**Before and after, one table of decisions.** 24 four-seat heuristic games,
seeds 1110000–1110005 on curated tables 1 and 3 and the `dsc` and `mkc`
precon tables (`--lockstep --rotate --block-grace 0 --decision-log-mode all
--oracle-text`), held 137 scry and surveil prompts on develop and 138 on the
branch. On the branch, 11 of them took an answer develop doesn't offer. For
example:

- `mkc` seed 1110005, turn 6, a surveil 3 at six lands with a land in hand:
  develop bins Master of Death, which returns itself, and keeps Port of
  Karfell on top of Foreboding Steamboat. The branch keeps the Steamboat and
  bins both.
- `dsc` seed 1110000, turn 4, a surveil 2 at three lands: develop keeps
  Swords to Plowshares over Prairie Stream, and the branch draws the land
  first.

The rest only reorder two kept cards. Most curated decks run few scry
cards, which is why the games are neutral.

**Kept on.** It shows no loss and no gain in games. It removes a plain
limit: a player orders the cards they keep, and sends every card they
don't want to the bottom.

Tests: `legal/scry_order_test.go` (the ranked answers with and without
the hook, and the engine taking one), `heuristic/scry_rank_test.go` (Serra
Angel over the Plains it needs, with four lands and none in hand, draws
the Plains first; a surveil 3 bins both late lands around a removal
spell). `draw_fit_internal_test.go`'s off case turns the switch off too,
because its recorded moves don't hold the reordered keeps.
