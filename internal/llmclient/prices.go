package llmclient

// checkedOn is when the price table was last compared with
// https://platform.claude.com/docs/en/about-claude/pricing. Re-verify before
// relying on cost numbers; prices and model IDs change.
const checkedOn = "2026-12-09"

// price is USD per 1M tokens.
type price struct {
	Input        float64
	Output       float64
	CacheRead    float64
	CacheWrite5m float64
}

// prices is read-only data; never write to it.
//
// Note: claude-haiku-5-5 prices apply to prompts up to 100K tokens; longer
// prompts are billed at a higher rate ($0.50 in / $2.50 out). Not modelled here.
var prices = map[string]price{
	"claude-haiku-5-5": {
		Input:        0.10,
		Output:       0.50,
		CacheRead:    0.01,
		CacheWrite5m: 0.125,
	},
	"claude-sonnet-5-5": {
		Input:        2.00,
		Output:       10.00,
		CacheRead:    0.10,
		CacheWrite5m: 2.50,
	},
}

// Cost returns the USD cost of u for model.
//
// TODO(owner): implement by hand (week 1).
// Decide what an unknown model returns, and how cache tokens are counted.
func Cost(model string, u Usage) (float64, error) {
	return 0, ErrNotImplemented
}
