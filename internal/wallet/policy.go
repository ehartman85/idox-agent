package wallet

import (
	"fmt"
	"sync"
	"time"
)

type Policy struct {
	AllowedRealms      map[string]bool
	AllowedFuncs       map[string]bool
	MaxSingleSendUgnot int64
	DailySpendCapUgnot int64
	AllowBroadcast     bool
}

type Guard struct {
	mu         sync.Mutex
	policy     Policy
	dailySpent int64
	windowDay  int
}

func NewGuard(p Policy) *Guard {
	return &Guard{
		policy:    p,
		windowDay: time.Now().UTC().YearDay(),
	}
}

type CallIntent struct {
	RealmPath string   `json:"realm_path"`
	FuncName  string   `json:"func_name"`
	Args      []string `json:"args"`
	SendUgnot int64    `json:"send_ugnot"`
}

func (g *Guard) Check(intent CallIntent) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	today := time.Now().UTC().YearDay()
	if today != g.windowDay {
		g.dailySpent = 0
		g.windowDay = today
	}

	if !g.policy.AllowedRealms[intent.RealmPath] {
		return fmt.Errorf("policy denied: realm %q not in allowlist", intent.RealmPath)
	}
	if !g.policy.AllowedFuncs[intent.FuncName] {
		return fmt.Errorf("policy denied: function %q not in allowlist", intent.FuncName)
	}
	if intent.SendUgnot < 0 || intent.SendUgnot > g.policy.MaxSingleSendUgnot {
		return fmt.Errorf("policy denied: send %d ugnot exceeds single-tx cap (%d)", intent.SendUgnot, g.policy.MaxSingleSendUgnot)
	}
	if g.dailySpent+intent.SendUgnot > g.policy.DailySpendCapUgnot {
		return fmt.Errorf("policy denied: daily spend cap (%d ugnot) would be exceeded", g.policy.DailySpendCapUgnot)
	}
	return nil
}

func (g *Guard) RecordSpend(ugnot int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.dailySpent += ugnot
}

func (g *Guard) AllowBroadcast() bool {
	return g.policy.AllowBroadcast
}
