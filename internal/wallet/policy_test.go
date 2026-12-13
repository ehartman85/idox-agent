package wallet

import "testing"

func TestGuardBlocksUnauthorizedIntents(t *testing.T) {
	g := NewGuard(Policy{
		AllowedRealms:      map[string]bool{"gno.land/r/edwin/idox_rooms": true},
		AllowedFuncs:       map[string]bool{"PostPublic": true},
		MaxSingleSendUgnot: 100_000,
		DailySpendCapUgnot: 150_000,
	})

	cases := []struct {
		name   string
		intent CallIntent
	}{
		{"bad realm", CallIntent{RealmPath: "gno.land/r/attacker/drain", FuncName: "PostPublic"}},
		{"bad func", CallIntent{RealmPath: "gno.land/r/edwin/idox_rooms", FuncName: "WithdrawAll"}},
		{"over single cap", CallIntent{RealmPath: "gno.land/r/edwin/idox_rooms", FuncName: "PostPublic", SendUgnot: 200_000}},
	}

	for _, tc := range cases {
		if err := g.Check(tc.intent); err == nil {
			t.Fatalf("%s: expected policy denial, got nil", tc.name)
		}
	}

	// Verify daily rolling cap
	okIntent := CallIntent{RealmPath: "gno.land/r/edwin/idox_rooms", FuncName: "PostPublic", SendUgnot: 100_000}
	if err := g.Check(okIntent); err != nil {
		t.Fatalf("first valid spend failed: %v", err)
	}
	g.RecordSpend(100_000)

	if err := g.Check(okIntent); err == nil {
		t.Fatal("expected second spend to breach 150k daily cap, got nil")
	}
}
