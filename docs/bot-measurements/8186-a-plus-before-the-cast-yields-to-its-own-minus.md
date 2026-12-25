# A plus before the cast yields to its own walker's minus (#8186, bot113)

bot113 (#3615) played 32 all-heuristic four-seat Commander games with
planeswalkers on develop `7a1829317` (roll-up 88). The seeds were
11300000 + 100·t + g on four tables:

- the blc precons;
- `atraxa-superfriends, selesnya-tokens, blc-family-matters, blc-squirreled-away`;
- `dsc-endless-punishment, dsc-death-toll, m3c-tricky-terrain, blc-peace-offering`;
- `atraxa-superfriends, blc-peace-offering, blc-animated-army, dsc-death-toll`.

**In seed 11300300, round 7, the `dsc-death-toll` seat's Grist, the Hunger Tide
was on 2. It made its +1 Insect (+1.44) before Convert to Slime, and its −2 was lost:
that sacrifice destroys Boss's Chauffeur 10/10 (+5.31). In round 8 the same happened
before Night's Whisper, against a −2 at +9.11.** That was 4 of the 23 before-the-cast
activations.

**The cause.** `Config.LoyaltyBeforeCast` (`loyalty_before_cast.go`, #7088)
fires the best free plus ability before an instant or a sorcery. It
leaves a minus "to the ordinary ranking", but the plus is the walker's
one activation of the turn (CR 606.3), so the ranking never gets to the
minus.

**The change.** `Config.BeforeCastYieldsToOwnLoyalty`
(`loyalty_before_cast.go`'s `ownLoyaltyOutbids`; off is
`heuristic-without:BeforeCastYieldsToOwnLoyalty`) passes over a plus when
another loyalty ability of the same planeswalker is priced above it. The
ranking then makes that ability or the cast, and the next window still
offers the other.

| measurement | result |
|---|---|
| unit test `TestBeforeCastYieldsToOwnLoyalty8186` (Professor Onyx's +1 before an exile, its −3 edict on offer) | on: not the +1. Off: the +1 |
| replay of the audit's 559 main-phase windows with a loyalty ability on offer (32 decision-logged games) | 3 change: Grist's two windows (the cast goes first, and the −2 is still on offer) and one Tezzeret the Seeker +1 whose −X priced higher |
| head to head: two `heuristic` vs two `heuristic-without:BeforeCastYieldsToOwnLoyalty` on `dsc-endless-punishment, dsc-death-toll, m3c-tricky-terrain, blc-peace-offering` (seeds 11310000–007) and `atraxa-superfriends, blc-peace-offering, blc-animated-army, dsc-death-toll` (11310100–107), both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 16 / 32, 50.0% (Wilson 33.6–66.4%). Same policy won both seatings: on 0, off 0, 16 split. 2 deals played differently, each with the same winner on the same turn |
| `boteval strength --seeds 4` (curated tables, `work/s82-cards` dump with its 35 `reversible_card` printings flattened) against the pin `7f9090ce8b6f` | identical to develop `7a1829317` game for game: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 6 same (current 5, pin 1) / 6 split, 0 stalls |
| strength suite | 2630 / 2848 on both, 0 new misses |

It is kept because it removes a clearly wrong decision and changes nothing
else measured. The games are noise: the switch fires in about one
window in 200 that has a loyalty ability on offer.
