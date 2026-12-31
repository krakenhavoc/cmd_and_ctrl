package heuristic

// emperor_deploy_lasting.go is Config.EmperorDeployLasting (#10357).
//
// CR 804.2's deploy ability is every creature's, so a permanent that is
// a creature only until end of turn has it too: a manland its controller
// animated (Raging Ravine), a crewed Vehicle. In seed 19110001 (Emperor,
// round 9) the emperor paid {2}{R}{G} to animate Raging Ravine and
// deployed it. The deploy's {T} cost taps it, so it can't attack that
// turn. At end of turn it is a land again, now the general's for good.
// The emperor lost a land and four mana, and the general got a tapped
// land and no attacker. deployMove, which takes the deploy with the
// highest power, read only the power.
//
// With the switch on, a permanent the wire marks CreatureThisTurnOnly
// gets no power in deployMove's count, so it is never the one deployed.
// A land that stays a creature (Nissa, Who Shakes the World's +1,
// Earthbend) is a lasting body, and it can still go.
