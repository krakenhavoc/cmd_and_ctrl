package heuristic

// Config tunes the policy on top of the evaluation Weights. The zero
// value is not usable; DefaultConfig is, and New uses it.
//
// The fields live by theme in the config_<theme>.go files. A new
// switch goes in the file of its theme, beside the switches it is
// related to and not at the end: a line in the struct, one in the
// defaults and one in the baseline. Embedding makes each a field of
// Config, read as cfg.OrderLandDrops.
type Config struct {
	LandConfig
	ManaConfig
	PlanConfig
	TimingConfig
	HandConfig
	CardFlowConfig
	GraveyardConfig
	AnswerConfig
	StackConfig
	SaveConfig
	AttackConfig
	BlockConfig
	LethalConfig
	BodyConfig
	PermanentConfig
	LifeConfig
	ChoiceConfig
	GeneralConfig
}

// DefaultConfig is the shipped tuning.
func DefaultConfig() Config {
	var c Config
	landDefaults(&c.LandConfig)
	manaDefaults(&c.ManaConfig)
	planDefaults(&c.PlanConfig)
	timingDefaults(&c.TimingConfig)
	handDefaults(&c.HandConfig)
	cardFlowDefaults(&c.CardFlowConfig)
	graveyardDefaults(&c.GraveyardConfig)
	answerDefaults(&c.AnswerConfig)
	stackDefaults(&c.StackConfig)
	saveDefaults(&c.SaveConfig)
	attackDefaults(&c.AttackConfig)
	blockDefaults(&c.BlockConfig)
	lethalDefaults(&c.LethalConfig)
	bodyDefaults(&c.BodyConfig)
	permanentDefaults(&c.PermanentConfig)
	lifeDefaults(&c.LifeConfig)
	choiceDefaults(&c.ChoiceConfig)
	generalDefaults(&c.GeneralConfig)
	return c
}

// BaselineConfig is the heuristic as it priced cards before S66: the
// frozen reference the arena's `heuristic-baseline` contestant plays
// (ADR 0126 §1 and §9).
//
// ADR 0126 adds its new pricing terms as Config and Weights fields
// whose zero value is the old behaviour. This returns DefaultConfig
// with every one of them zeroed, so a run of `heuristic` against
// `heuristic-baseline` measures exactly what those terms changed.
// Each PR that adds a term zeroes it here in the same change.
//
// TestBaselineConfigRanksTheSuiteAsBefore (aiseat/suite) holds it to
// the rankings the policy gave every suite position before S66,
// whatever DefaultConfig becomes.
func BaselineConfig() Config {
	c := DefaultConfig()
	landBaseline(&c.LandConfig)
	manaBaseline(&c.ManaConfig)
	planBaseline(&c.PlanConfig)
	timingBaseline(&c.TimingConfig)
	handBaseline(&c.HandConfig)
	cardFlowBaseline(&c.CardFlowConfig)
	graveyardBaseline(&c.GraveyardConfig)
	answerBaseline(&c.AnswerConfig)
	stackBaseline(&c.StackConfig)
	saveBaseline(&c.SaveConfig)
	attackBaseline(&c.AttackConfig)
	blockBaseline(&c.BlockConfig)
	lethalBaseline(&c.LethalConfig)
	bodyBaseline(&c.BodyConfig)
	permanentBaseline(&c.PermanentConfig)
	lifeBaseline(&c.LifeConfig)
	choiceBaseline(&c.ChoiceConfig)
	generalBaseline(&c.GeneralConfig)
	return c
}
