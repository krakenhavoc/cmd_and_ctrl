# The knobs, and measuring the plan

Each rule is a `heuristic.Config` field. Each is on in `DefaultConfig()`
and off in `BaselineConfig()`:

| Field | Default | What it turns on |
|---|---|---|
| `PlanTurnMana` | on | The plan itself (§1–§4, §6, §7). |
| `PlanMaxCards` | 10 | How many cards the search considers. |
| `PlanLandDropsAsRamp` | on | Extra land drops order with the mana (§4, 2026-10-08). |
| `PlanFilterLands` | on | Filter lands modelled as filters (§2). |
| `PlanRestrictedMana` | on | Restricted mana counted for the casts it admits (§2, 2026-10-16). |
| `PlanLandRefunds` | on | Lands a spell untaps counted as mana back, and such a spell paid with lands (#6767). |
| `PlanOneShotRefunds` | on | A Treasure may pay for a spell that untaps lands worth its whole cost (#7628). |
| `PlanSweepBeforeLoot` | on | In a set the mana pays for either way, a declared sweep goes before the draw whose discard may take it (#6767, `plan_sweep.go`): Damnation, then Faithless Looting. |
| `PlanEnterTreasures` | on | The Treasures a permanent makes as it enters may pay for the casts after it, in a set nothing else pays for (#7871). |
| `PlanSkipsTappedRockMana` | on | A rock whose own row says it enters tapped (Worn Powerstone, Coldsteel Heart, the Diamonds) adds no mana for the casts after it this turn (#8510, `plan_tapped_rock.go`). The land two-turn model still counts it next turn. `heuristic-without:PlanSkipsTappedRockMana` turns it off. |
| `PlanTriggerMana` | **off** (off in both) | Triggered mana (`trigger_adds`) counted on each source (#4770). |
| `PlanRockTwoTurns`, `PlanNextTurnDiscount` | on, 0.75 | The two-turn comparison. |
| `PlanCommanderEngine` | 0.50 | In the two-turn comparison, the commander's cast counts its price again at this share, in whichever turn a line casts it (#6655, `rocknow.go`). The commander is the deck's engine, so landing it a turn earlier is worth more than a body's turn: the commander on curve beats a rock and a two-drop, and a rock that puts it out a turn early beats a two-drop. The arena's `heuristic-nocommanderengine` turns it off. |
| `PlanRockFundsSet` | true | A late mana rock (priced below zero, no open deficit) in a pair with one other cast, not a sweep, that the bot can pay for only with the rock first counts at 0.10 instead of its own price (#7484, `plan_rock_funds.go`): Arcane Signet off two Swamps, then Vihaan, Goldwaker off the Mountain, Commander's Sphere and the Signet, beats Vihaan alone with the Signet stranded. A pair the bot can pay either way, and any set of three or more, keeps the rock's price. The arena's `heuristic-rockfundsnothing` turns it off. |
| `PlanCastPayoffsFirst` | true | A turn-plan permanent with a triggered row that pays on each spell the bot casts (`cast_payoff`, or `fires: you_cast`) goes before the members it pays on, unless a sweep in the window would remove it (#7622, `plan_cast_payoff.go`): Guttersnipe before a burn spell, Sunbird's Invocation before Karn and Jace. A set that order can't pay for is tried in §4's order. |
| `PlanCostCuts` | true | A turn-plan set the bot can't pay for at today's prices is tried again with its cost reducers first and the later members at the price they leave (#7614, `plan_cost_cuts.go`): Goreclaw, Terror of Qal Sisma, then Polukranos for {G}{G}. It reads the reducer's `ability_rows[i].discounts` (a type word, a colour, a power, or no colour at all: Ugin, the Ineffable makes Thran Dynamo {2}, #8288) and the spell's `purpose.affinity_for`. A set the bot can pay for today keeps its order, and a token the reducer makes is not counted. `heuristic-without:PlanCostCuts` turns it off. |
| `PlanDiscountTwoTurns` | true | The two-turn comparison weighs a permanent that makes a card the bot holds cheaper, next turn's casts charged less under it (#6659, `plan_early.go`): Goreclaw, Terror of Qal Sisma now, and Phyrexian Hydra for {2} less next turn. It never puts off a spell that targets or removes something. |
| `PlanLandfallTwoTurns` | true | While a land drop is left, the two-turn comparison weighs a permanent with a landfall payoff against the turn's line, less this turn's trigger when it waits (#6659, `plan_early.go`): Tatyova, Benthic Druid before Wurmcoil Engine and before the land. |
| `PlanCountedDrawsLast` | true | A turn-plan member whose draw is counted over the bot's creatures goes after the creature members that add to the count (#6655, `plan_counted_draw.go`): Armorcraft Judge after the dorks Grumgully, the Generous puts a counter on, Shamanic Revelation after the creatures. A creature whose counted draw reads its own +1/+1 counter counts itself. The arena's `heuristic-nocounteddrawslast` turns it off. |
| `PlanHandDiscardsLast` | true | A turn-plan member that discards the bot's whole hand (`discards_hand`: Windfall, Wheel of Fortune) goes after every other member (#7634, `plan_hand_discard.go`): two mana rocks and Lightning Greaves, then Windfall. Only the order moves, not a price, and a spell that also sweeps the board (Apocalypse) keeps a sweep's place. `heuristic-without:PlanHandDiscardsLast` turns it off. |
| `PlanEnterPayoffsFirst` | true | A turn-plan member whose triggered row is a declared creature-enter payoff (Impact Tremors, Purphoros) goes before the creature and creature-token members it pays on, and moves up to the earliest class of such a member that adds no mana (#7589, `plan_enter_payoff.go`): Impact Tremors, then Goblin Rabblemaster, so the Tremors deal 1 to each opponent for it (seed 7740606). A set the new order can't pay for keeps §4's order. `heuristic-without:PlanEnterPayoffsFirst` turns it off. |
| `PriceCastEngines` | true | A cast is credited with the bot's own "whenever you cast a <kind> spell" rows it sets off, and the turn plan casts a permanent with such a row before the spells it fires on (#6696, `cast_engines.go`). |
| `LandSpendRocks` | true | The land drop's spend search (`land_spend.go`, `land_two_turns.go`) pays for a mana permanent cast this turn first and counts its mana for the spells after it (`castAddsMana`: a Signet, a Talisman, Arcane Signet), and reads a land's `trigger_adds` mana (Wolfwillow Haven), #7050. Forest, Gruul Signet and Bello off the Signet now beats Temple of Abandon on turn 3. Next turn's set in the two-turn rule still reads a rock as a spell. The arena's `heuristic-nolandspendrocks` turns it off. |
| `IdleLateRocks` | on | The idle late rock (ADR 0126 §2). |
| `IdleRockPastWaits` | on | A move the window does not make (an instant or an instant-speed activation, which waits for the end step) no longer vetoes the idle late rock; it keeps its mana (#6754, `idle_rock_waits.go`). |
| `PlanWeighTaxes` | on | An opponent's tax weighed against the plan. |
| `PlanHoldInstants` | on | Held ramp and draw instants, and Harrow as a member (§5). |

Two [arena](../bot.md#arena) contestants measure the plan:

- `heuristic-noplan` is `DefaultConfig()` with `PlanTurnMana` off. It
  measures the plan alone, and every plan rule above except the idle
  late rock is off with it.
- `heuristic-baseline` is the heuristic as it priced cards before S66,
  with every rule above off ([The old prices, kept runnable](the-old-prices-kept-runnable.md)).

The arena's Turn mana section reports stranded mana and plan misses for
each contestant ([Reading the report](../bot.md#reading-the-report)). The
acceptance bars P1 to P7, and how the final run met them, are in the
ADR's [Measurements](../decisions/0136-planning-the-turns-mana.md#measurements).
