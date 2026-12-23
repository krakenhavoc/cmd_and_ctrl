# A searched land's second landfall (#7224, S75)

`Config.SearchLaterLandfall` (`search_landfall.go`; off is the arena's
`heuristic-searchlandfallblind`; see [bot.md](../bot.md)) counts, for a
searched land, the landfall it brings after its own: a fetch land's when it
is cracked, and a bounce land's when the land it returns is the turn's land
drop. A search's options carry no ability rows, so the fetch half needed
`fetches_lands` and `fetch_life` on the card's purpose. They were added to
the fetch options of the six frozen positions that hold one, as a live view
of the same window now sends them; nothing else in those views changed.

`judged-9d6ee84c-1321-s2`, `judged-8013af6d-1224-s2` and #6764's
`judged-a50cd815-1692-s1` pass and leave `known-misses.txt`; no other
position changes. Counting the fetch alone lost `judged-f5a4e379-1944-s0`
(Fabled Passage over Simic Growth Chamber, whose landfall is this turn),
which is why the bounce land is counted too.
`TestASearchCountsAFetchsLaterLandfall` fails with the switch off, and
`TestASearchCountsTheBouncedLandsLandfall` without the bounce half.

Two tables: simic-ramp, selesnya-tokens, mkc-deadly-disguise,
lcc-ahoy-mateys; and simic-ramp, jund-landfall, gruul-counters,
mono-blue-artifacts. Both seatings, rotated.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-searchlandfallblind` | 1600000–1600005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| against the pin | 1601000–1601003 | 16 | 12 / 4, 75.0% (50.5–89.8), Elo +191; pairs 4 / 0 / 4 split |
| the same deals with the switch off | 1601000–1601003 | 16 | 12 / 4, Elo +191; pairs 4 / 0 / 4 split |

The games cannot tell the switch from noise. It is kept because it fixes
three judged wrong picks with no regression in games or the suite.
