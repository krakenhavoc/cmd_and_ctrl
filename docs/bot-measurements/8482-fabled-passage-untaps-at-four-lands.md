# Fabled Passage's land is mana once it is the fourth (#8482, bot180)

bot180 (#3615, round 11 A) audited mana sequencing and land drops: fetches,
tapped lands and ramp timing. No arena deck runs a fetch land, so the audit used
local decks (not committed). These are the eight wide decks, each with six or
seven basics swapped for fetch lands (Evolving Wilds, Terramorphic Expanse,
Fabled Passage, Prismatic Vista, Krosan Verge and the Zendikar fetches in its
colours), named `af-<deck>`. There were 32 all-heuristic four-seat games on
develop `4a4ba2659` (roll-up 113): seeds 1–8 on two tables (`af-jund, af-golgari,
af-selesnya, af-atraxa` and `af-mardu, af-hug, af-dimir, af-azorius`),
1800000–007 (`af-jund, af-hug, af-golgari, af-mardu`) and 1800100–107
(`af-selesnya, af-dimir, af-atraxa, lcc-veloci-ramp-tor`), with `--rotate
--lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log
`all`, `--oracle-text` and the flattened `work/s82-cards` dump. There were 0
stalls.

**The miss.** Seed 1800005, round 7, seat 3 (seq 1363): eight other lands
tapped, a Treasure and the Passage untapped, and Night's Whisper in hand. The
pick was `hold for a later window: Fabled Passage (+1.50)`.

**The change.** `Config.FetchUntapAtLands` (`fetch_untap_at_lands.go`; off is
`heuristic-without:FetchUntapAtLands`), reading the new
`Purpose.LandsUntappedAtLands` on Fabled Passage's row. See
[`../bot/8482-fabled-passage-untaps-at-four-lands.md`](../bot/8482-fabled-passage-untaps-at-four-lands.md).

| measurement | result |
|---|---|
| unit tests (`fetch_untap_at_lands_test.go`) | the seed's board cracks the Passage, and so does three other lands. With two it waits. Before a cast, five Mountains, a 3/3 on offer and a six-drop in hand crack the Passage first. Each of these fails with the switch off. Plus `TestFabledPassageDeclaresItsUntapAtFourLands` on the catalog row and the wire test in `protocol` |
| the 32 games' 1,518 windows that offered a Passage activation, replayed through `Decide` on and off, with the declaration stamped onto the logged views (which predate it) | 20 change, every one to the Passage: 14 from a hold for a later window, 4 from a cast (Kindred Dominance and Ocelot Pride before the casts, #6903; Nature's Lore; Ripples of Undeath), and 2 from a fetch that pays 1 life (Polluted Delta, Windswept Heath) |
| head to head, two on and two off, both seatings, the two `af-` tables above, seeds 18050000–015, on develop `4a4ba2659` | on 34 / 64, 53.1% (Wilson 41.1–64.8), Elo +22. Pairs: on 2, off 0, 30 split. 0 stalls |
| `boteval strength --seeds 4 --parallel 3` (curated tables) against the pin `7f9090ce8b6f`, develop `aedf32e47` (roll-up 114) vs the branch rebased on it | both 13 / 24 (54.2%, 35.1–72.1%), Elo +29, pairs 3 / 2 / 7 split; 24 of 24 games identical (no curated deck runs the Passage), 0 stalls |
| strength suite | 2626 / 2915 on both (mana 73 / 73, judged 2321 / 2518), 0 new misses |

Kept because it removes a clearly wrong decision, a turn's card waiting on a land
that would have paid for it, with no regression in the games or the suite. The
head to head can't show much, because the window is rare: 20 of 1,518 Passage
windows.
