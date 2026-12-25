# A land search fills the colour a card is short of (#7343, S75)

judged33 found three searches that ignored what the hand needed. Three
Visits took Canopy Vista, a third white source, over Overgrown Tomb, the
second black source Yawgmoth, Thran Physician's {B}{B} needs
(`judged-f89d3a49-881-s1`). Farseek took Raffine's Tower, three colours
the deck had, over Sacred Foundry, the dual for red, the colour it had
least of (`judged-9d38fcd0-1535-s1`). Rampant Growth took an Island
beside an Island in hand while Titania, Nature's Force made a 5/3 for
each Forest that entered (`judged-5cc7c03c-972-s3`). The colour fit
summed every colour a land makes, so a tri-land outscored a dual for the
colour the deck lacked, and nothing read a land-type payoff.

With `Config.SearchFillsShortColor` (on, `search_short_color.go`) a
searched land is priced by its best colour, plus `landColorUnneeded` for
each other colour it makes. Each colour it makes that one card the bot
needs (in hand, in the command zone, or its commander on the
battlefield) has more pips of than the bot has sources (battlefield and
lands in hand) adds 0.5, above the 0.45 between an untapped and a tapped
source: a tapped land costs one mana this turn, a missing colour keeps
the card uncastable. A landfall row that pays only for one land subtype
(`land_subtype`, Titania's Forest) adds its full payout for a land that
has it. The search alone reads it. `BaselineConfig()` turns it off;
`heuristic-searchcolorsum` seats today's heuristic without it.

With `Config.SearchReadsDest` (on, `search_entry.go`) a land search reads
where the land goes, from the prompt's `search_dest` and
`search_enters_tapped`. A land headed for the hand after the turn's land
drops are spent, or put onto the battlefield tapped by the search's own
text (Cultivate's first land), casts nothing this turn, so only its
next-turn unlock counts. Kodama's Reach's second basic showed why
(`judged-0ffa0b68-1280-s2`): the land drop was spent, yet a Swamp
"unlocked" Liliana, Dreadhorde General this turn and beat the Forest the
deck's only colour gap asked for. A land to hand while a land drop is
left, and one a fetch puts onto the battlefield untapped, keep their
this-turn unlock. `heuristic-searchdestblind` seats today's heuristic
without it.

With `Config.NextTurnHandLand` (on, `search_entry.go`) a searched land's
next-turn unlock also counts next turn's land drop: one land from the
hand that can enter untapped (or a shockland's for life) is played beside
the bot's permanents, with and without the searched land, and a card that
hand land casts anyway is no unlock. A land search headed for the hand is
itself next turn's drop, so no second land joins it. Kodama's Reach's
first basic showed why (`judged-4e4c3f58-458-s3`): a Plains "unlocked"
Atraxa ({G}{W}{U}{B}) next turn, though the Godless Shrine in hand casts
her too, and only a Forest gave Garruk his green.
`heuristic-searchnodrop` seats today's heuristic without it.

A mana row whose output is computed (the Tron lands, Gaea's Cradle,
Cabal Coffers) sends no `produced`, so the bot used to guess one mana of
no colour for it. With `Config.ReadComputedMana` (on,
`computed_mana.go`, #7249) the policy reads the row's `produces_now`
([protocol.md](../protocol.md)) as its `produced`, on the battlefield and
on a search's options, so `repeatableMana`, `producedColors`, the turn
plan and `manaSources` see an assembled Tron as seven mana. A searched
land is also priced `Weights.ManaSource` for each mana its computed row
adds past the first (`searchComputedMana`): Sylvan Scrying takes Urza's
Tower beside a Mine and a Power-Plant (three mana) over Sunken Hollow,
and Urza's Mine beside a Tower and a Power-Plant over Command Tower. A
fixed `{C}{C}` (Ancient Tomb) prices as before. On a search option the
server stamps `produces_now` only for a row the catalog declares reads
the board alone (`ProducedReadsBoard`, the Tron lands today).
`heuristic-computedmanablind` seats today's heuristic without it.

A land the bot gives up is priced by the colours it makes as well as its
mana, with `Config.LandGiveUpColors` (on, `land_give_up.go`, #7258). That
covers a sacrifice for a payoff (Yuma, Proud Protector's draw), a pick
among its own permanents (Annihilator, a karoo's return) and, since #7496,
a sacrifice an effect asks for (`sacrifice_choice`, and an edict's
`choose_cards` pick): Custody Battle's "sacrifice a land", Fade Away's
"sacrifice a permanent". Before #7496 those priced every land alike, and in
data52's seed 7560102 A the bot gave up Brushland, its one green source,
over two Plains with Prosperous Innkeeper {G} in hand. Each colour the
land makes is worth `LandColorNeed / sources` when the hand or a
commander asks for it (the sources include the land itself and the lands
in hand, as `searchColorFit` counts them), or `landColorUnneeded` when
nothing does. The last red source goes after a fifth Forest. In a land
audit game Yuma sacrificed Rootbound Crag with four Forests out and
Cataclysmic Prospecting {X}{R}{R} in hand (otc, seed 250104, seat 1, turn
11). `heuristic-landgiveupflat` seats today's heuristic without it.

`Config.LandGiveUpKeepsEntry` (on, `land_give_up_entry.go`, #7911) adds
the entry a land given up gives a land in hand. For each land in hand
that would enter untapped now (`landEntry`: a battle land's basics, a
checkland's land types, a slowland's land count) and tapped once the land
is gone, it costs `landGiveUpEntryPrice` (0.45, the gap between an
untapped and a tapped source). judged61's Yuma sacrificed a Forest, one
of the two basics the Canopy Vista in hand needed, over Sunpetal Grove,
Spectator Seating and Command Tower (`judged-22173c63-1664-s3`).
`heuristic-without:LandGiveUpKeepsEntry` turns it off.

Both prices read a searched land's own `land_entry`. A battle land, check
land, slow land or fast land has an empty one and a condition, so Three
Visits with Drowned Catacomb and Overgrown Tomb out and no basic took
Canopy Vista, which enters tapped, over Temple Garden (data27, 3-seat
56209 A). With `Config.SearchEntryByBoard` (on, `search_entry_board.go`,
