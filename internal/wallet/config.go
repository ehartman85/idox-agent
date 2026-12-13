package wallet

import (
	"encoding/json"
	"fmt"
	"os"
)

type PolicyFile struct {
	AllowedRealms      []string `json:"allowed_realms"`
	AllowedFuncs       []string `json:"allowed_funcs"`
	MaxSingleSendUgnot int64    `json:"max_single_send_ugnot"`
	DailySpendCapUgnot int64    `json:"daily_spend_cap_ugnot"`
}

func LoadPolicy(path string, allowBroadcast bool) (Policy, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, fmt.Errorf("read policy file %s: %w", path, err)
	}
	var pf PolicyFile
	if err := json.Unmarshal(raw, &pf); err != nil {
		return Policy{}, fmt.Errorf("parse policy file %s: %w", path, err)
	}

	realms := make(map[string]bool, len(pf.AllowedRealms))
	for _, r := range pf.AllowedRealms {
		realms[r] = true
	}
	funcs := make(map[string]bool, len(pf.AllowedFuncs))
	for _, f := range pf.AllowedFuncs {
		funcs[f] = true
	}

	return Policy{
		AllowedRealms:      realms,
		AllowedFuncs:       funcs,
		MaxSingleSendUgnot: pf.MaxSingleSendUgnot,
		DailySpendCapUgnot: pf.DailySpendCapUgnot,
		AllowBroadcast:     allowBroadcast,
	}, nil
}
