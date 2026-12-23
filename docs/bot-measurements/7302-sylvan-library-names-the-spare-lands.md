# Sylvan Library names the spare lands (#7302, S75)

judged30's `judged-b373cc7d-1290-s1` (mono-green-stompy, seed 471611,
round 8): of Forest, Sol Ring and Forest drawn, on seven mana sources, all
three answers to Sylvan Library's pick scored 0.30 and the first offered
won. The bot named Forest and Sol Ring and paid 8 life to keep both.
`Config.PriceSylvanPick` (`sylvan_pick.go`, [bot.md](../bot.md);
`heuristic-sylvanflat` without it) prices the pick by the cards it keeps
for nothing, a land past the turn's land drops at half, and declines to pay
for such a land. The window passes, and fails with the switch off
(`TestSylvanLibraryNamesTheForests`).

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-sylvanflat`, seeds 730200–730205: lcc-veloci-ramp-tor, m3c-eldrazi-incursion, mono-green-stompy, dsc-endless-punishment; and wubrg-dragons, mono-green-stompy, blc-peace-offering, dsc-jump-scare | 24 | 12 / 24, 50.0% (31.4–68.6), Elo 0; all 12 deals split; no stalls |

Three of the eight chairs hold Sylvan Library, one copy each, so 24 games
show only that nothing else moved.
