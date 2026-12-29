package protocol

import "testing"

// trig133 (#9868): attack triggers whose order the suggestion got wrong.
// Myriad's current reminder and Shredder, Shadow Master's copy weren't
// read as creatures entering attacking, and Sovereign Okinec Ahau's
// comparison with base power wasn't read as a power read. Labels are the
// engine's, ability texts the printed lines.

var (
	trig133Myriad = [2]string{"Tabaxi Toucaneers — myriad: token copies attacking each other opponent",
		"Myriad (Whenever this creature attacks, for each opponent other than defending player, you may create a token copy that's tapped and attacking that player or a planeswalker they control. Exile the tokens at end of combat.)"}
	trig133Shredder = [2]string{"Shredder — for each other opponent, a nonlegendary token copy tapped and attacking them",
		"Whenever Shredder attacks a player, for each other opponent, create a token that's a copy of Shredder tapped and attacking that player, except it isn't legendary. Sacrifice those tokens at end of combat."}
	trig133Patron = [2]string{"Patron of the Akki — creatures you control get +2/+0 until end of turn",
		"Whenever this creature attacks, creatures you control get +2/+0 until end of turn."}
	trig133Bast = [2]string{"Bast — target attacking creature gets +X/+X until end of turn, where X is the number of creatures you control",
		"Whenever Bast attacks, target attacking creature gets +X/+X until end of turn, where X is the number of creatures you control."}
	trig133Ahau = [2]string{"Sovereign Okinec Ahau — +1/+1 counters equal to each creature's power above its base power",
		"Whenever Sovereign Okinec Ahau attacks, for each creature you control with power greater than that creature's base power, put a number of +1/+1 counters on that creature equal to the difference."}
	trig133Tsagan = [2]string{"Tsagan, Raider Warlord — creatures you control get +1/+0 until end of turn for each creature you control with first strike or double strike",
		"Whenever Tsagan attacks, creatures you control get +1/+0 until end of turn for each creature you control with first strike or double strike."}
	trig133Copy = [2]string{"Mirror Clone — a token copy",
		"Whenever this creature attacks, create a token copy of target artifact you control."}
)

func TestTrig133AttackingCopiesAreCreatures(t *testing.T) {
	for _, maker := range [][2]string{trig133Myriad, trig133Shredder} {
		if tr := traitsOf(maker); !tr.MakesCreatures || !tr.MakesAttackers {
			t.Errorf("%q: not read as creatures entering attacking: %+v", maker[0], tr)
		}
		wantFirst(t, 40, maker, trig60Signal, "tokens before what counts them")
		wantFirst(t, 40, maker, trig133Patron, "tokens before what counts them")
		wantFirst(t, 40, maker, trig133Bast, "tokens before what counts them")
	}
	// A token copy of an artifact names no creature and doesn't attack.
	if traitsOf(trig133Copy).MakesCreatures {
		t.Error(`"a token copy of target artifact" was read as a creature`)
	}
}

func TestTrig133PumpsBeforeOkinecAhauReadsPower(t *testing.T) {
	if tr := traitsOf(trig133Ahau); !tr.ReadsPower || !tr.ReadsBoardPower {
		t.Fatalf("Okinec Ahau's base-power comparison is not a board power read: %+v", tr)
	}
	wantFirst(t, 40, trig133Tsagan, trig133Ahau, "pumps before what reads power")
	wantFirst(t, 40, trig60Signal, trig133Ahau, "pumps before what reads power")
	wantFirst(t, 40, trig133Patron, trig133Ahau, "pumps before what reads power")
}

var (
	trig133Apothecary = [2]string{"Apothecary White — create a Food for each player being attacked",
		"Whenever you attack, you create a Food token for each player being attacked. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")"}
	trig133Strandcatcher = [2]string{"Dimir Strandcatcher — surveil X, where X is the number of opponents being attacked",
		"Whenever you attack, surveil X, where X is the number of opponents being attacked."}
)

func TestTrig133CopiesAttackingOthersBeforeACountOfPlayersAttacked(t *testing.T) {
	for _, maker := range [][2]string{trig133Myriad, trig133Shredder, trig60Adeline} {
		wantFirst(t, 40, maker, trig133Apothecary, "attacking tokens before what counts the players attacked")
		wantFirst(t, 40, maker, trig133Strandcatcher, "attacking tokens before what counts the players attacked")
	}
	// Hero of Bladehold's Soldiers attack the player she attacks: no new
	// player is attacked.
	wantUnsorted(t, 40, trig60HeroTokens, trig133Apothecary)
}
