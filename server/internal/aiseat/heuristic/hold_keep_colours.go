package heuristic

// hold_keep_colours.go is #10205's Config.HoldKeepsHeldColours: holdUp's
// search (holdup.go) pays the casts beside a reserve the way the engine's
// auto-tapper pays them while the reserve's card is in hand.
//
// payMana (plan.go) models the auto-tapper's worst case: where its order
// ties, it spends the unit the later members need most, because the
// auto-tapper does not know what the plan casts next. For a held card
// that is no longer true. game.keepHeldCardsLocked (autotap_held.go,
// #6857) asks of each payment which cards in hand are still payable after
// it, and among plans of the same sources takes the one that leaves more
// of them: Boros Reckoner's {R/W}{R/W}{R/W} is paid with Mountains and the
// Plains a held Seal of Cleansing needs stays untapped
// (TestAutoTapPaysAHybridWithTheColorNoHeldCardNeeds).
//
// In judged145's Two-Headed Giant seed 14510501 (turn 5, seq 511)
// heuristic1 had Rootbound Crag, Forest, two Mountains, a Plains and
// Labyrinth of Skophos untapped, and Swords to Plowshares, Stalking
// Leonin, Boros Reckoner and Lifecrafter's Bestiary in hand. The worst
// case paid a Reckoner {R/W} with the Plains, so Reckoner with Swords held
// (3.61 + 4.48) was never feasible, and the bot cast Leonin and the
// Bestiary (5.11) and tapped out. Swords stayed in hand, and the team died
// the next turn.
//
// With the switch on, the reserve holdUp weighs is marked keepsColours,
// and planWalk passes its coloured symbols to payManaKeeping as keep: for
// each coloured symbol of the members before it (a hybrid {R/W} above
// all), once pain and restriction are equal, the unit fewer of keep's
// symbols can pay is spent first, before the colour count and the later
// members' worst case. That is an ordering only, as the engine's is: the
// same number of units pays each cost. Only holdUp's reserve is marked; a
// plan's own end-step holds (PlanHoldInstants) keep the worst case.
//
// Generic mana keeps the worst case for now. The engine keeps a held
// card's colour there too, but read for generic it trades a suite
// position: in mana-efc4e4c4-1495-s3 (#8045) Nighthawk Scavenger's {1} from
// an Island keeps Curtains' Call's {3}{B} open, a line its label does not
// list (#10205's comment says so).
//
// On in DefaultConfig; off in BaselineConfig and
// `heuristic-without:HoldKeepsHeldColours`.
