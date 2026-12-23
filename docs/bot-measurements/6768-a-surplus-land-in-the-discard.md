# A surplus land in the discard (#6768, S75)

From round 11's lost games on the standard tables (#3615, seeds
11000–11041, develop `98c3df32e`): in the 111 games the pin won, the
current seats discarded removal to hand size 15 times. Two kinds of window
are mixed there. In some, a one-mana removal spell went beside Jegantha or
Lightning Greaves, a judgement call the blind judge split on. In others,
the bot kept every land in hand at the land floor: Doom Blade discarded at
five lands with Flooded Strand, Misty Rainforest, Reflecting Pool and a
Plains in hand (B 11038, R4), An Offer You Can't Refuse beside Shattered
Sanctum and Underground Sea (A 11022, R5).

A first fix kept removal at a floor of 3.00 in any discard. It changed 10
of the 15 windows but leaned negative head to head, so it was dropped. The
kept fix, `Config.LandFloorCountsHand`, only takes the floor from a
surplus land. It changes exactly the two land windows. Two seats with the
change against two without, the curated tables, seeds 1000–1023, both
seatings, lockstep, rotation, turn budget 60, Wilson 95% intervals:

| version | develop | games | current / other | share | Elo | deals won both seatings |
|---|---|---:|---|---|---|---|
| removal floor 3.00 (dropped), against `heuristic-noanswerfloor` | `98c3df32e` | 144 | 66 / 78 | 45.8% (37.9–54.0) | −29 (−86 to +28) | 0 current, 6 other |
| **surplus land (kept), against `heuristic-landfloorall`** | `e3d433d03` | **144** | **73 / 71** | **50.7% (42.6–58.7)** | **+5 (−52 to +61)** | **1 current, 0 other** |

The kept fix is a mirror in games and is kept for the decision it fixes.
The suite gains the Doom Blade window (`judged-7a9007b9-585-s1`, passes)
and three blind-judged discards that are known misses (the removal still
goes before Jegantha or Lightning Greaves).
