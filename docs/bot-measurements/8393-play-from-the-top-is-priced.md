# #8393: a permanent that plays from the top of the library is priced by it

**What changed.** A card's own standing permission to play or cast from the top
of its controller's library is on its purpose (`top_of_library_play`, ADR 0126
amendment 2026-12-26), projected and never declared. Its cast now adds, for
each of the bot's next two turns, the chance the top card is one it may play,
at a card in hand apiece. The chance is estimated from the bot's own cards it
can see.

**Switch.** `PriceTopOfLibraryPlay`; off with `heuristic-without:PriceTopOfLibraryPlay`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls.

| table | seeds | games | wins | share (95% Wilson) | same policy won both seatings |
|---|---|---:|---:|---|---:|
| m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-eldrazi-incursion, m3c-creative-energy | 8393000 to 8393015 | 32 | 16 | 50.0% (33.6% to 66.4%) | 0 of 16 |

Against the switch off. `boteval strength --seeds 8` against `heuristic-pinned`
(curated, seeds 1000 to 1007): 29 of 48, 60.4% (46.3% to 73.0%), the same as
develop: the curated decks hold no such permanent.

**Suite.** 2696 of 2901 on develop `0d46e8755` and on this branch, no new misses.

**The data102 window.** Seed 10210000 (`blc-peace-offering, mkc-deadly-disguise,
m3c-eldrazi-incursion, mkc-revenant-recon`, the data102 settings) replayed with a
decision log: Mystic Forge is offered 5 times in rounds 4 to 7 at +3.15 to
+3.23, up from +2.20. It is still not cast, because Ulalek (+5.67), Sifter of
Skulls (+4.15), Abrade and Hideous Taskmaster are priced above it.

**What the games cannot show.** Any gain: every deal split between its two
seatings.

**Known limits.** The share is estimated from the cards the bot can see, since
the view does not carry its deck. A `narrow` filter (historic, snow, a rarity,
a keyword, a chosen type) counts half. Bolas's Citadel's life payment isn't in
the price, and the window is landfall's two turns, so a permanent that keeps
playing cards for the rest of the game is still priced low.

**Why it is kept.** It removes a clearly wrong price (a card-advantage engine
priced as a do-nothing artifact) and changes nothing measured.
