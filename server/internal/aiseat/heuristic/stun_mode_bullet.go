package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// stun_mode_bullet.go is #7627's Config.StunReadsModeBullet: the target of
// a modal trigger's stun is priced as a stun's target.
//
// The prompt for that target names the trigger in its SharedTargetKey
// ("Constable Odo — choose one") and the chosen bullet in TargetModeLabel.
// stun_picks.go read the key alone, so Odo's "Tap target creature an
// opponent controls. Put two stun counters on it." was priced as removal:
// at 2 life #7500's next lethal attack was not read, and the stun went to
// Vein Ripper (judged-76e76d36-1566-s3). The same reader now reads the
// bullet.

// modeBulletStuns reports whether ch asks for the target of a modal
// trigger's bullet that only taps or stuns it.
func modeBulletStuns(cfg Config, ch *protocol.PendingChoiceView) bool {
	return cfg.StunReadsModeBullet && stunPickLabel(ch.TargetModeLabel)
}
