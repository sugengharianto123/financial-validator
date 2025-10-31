// transaction_test.go
package main

import "testing"

func TestClassifyTransaction(t *testing.T) {
	tests := []struct {
		name          string
		amount        float64
		userTier      string
		isWeekend     bool
		loginAttempts int
		wantStatus    string
		wantRisk      string
	}{
		{"TC1: Invalid amount (negative)", -10, "basic", false, 0, "blocked", "invalid_amount"},
		{"TC2: Invalid tier", 500, "gold", false, 0, "blocked", "invalid_tier"},
		{"TC3: Suspicious login", 500, "basic", false, -1, "blocked", "suspicious_activity"},
		{"TC4: High risk (login>3 & amount>5000)", 6000, "basic", false, 5, "blocked", "high_risk"},
		{"TC5: Medium risk (login>3 & amount≤5000)", 3000, "premium", true, 4, "verify", "medium"},
		{"TC6: Weekend basic >1000", 1500, "basic", true, 2, "verify", "medium"},
		{"TC7: Weekend basic ≤1000", 800, "basic", true, 2, "approve", "low"},
		{"TC8: Weekend premium >5000", 6000, "premium", true, 1, "verify", "medium"},
		{"TC9: Weekend premium ≤5000", 4000, "premium", true, 1, "approve", "low"},
		{"TC10: Weekend vip >20000", 25000, "vip", true, 0, "verify", "medium"},
		{"TC11: Weekend vip ≤20000", 15000, "vip", true, 0, "approve", "low"},
		{"TC12: Weekday basic >2000", 2500, "basic", false, 1, "verify", "medium"},
		{"TC13: Weekday basic ≤2000", 1500, "basic", false, 1, "approve", "low"},
		{"TC14: Weekday premium >10000", 12000, "premium", false, 0, "verify", "medium"},
		{"TC15: Weekday premium ≤10000", 8000, "premium", false, 0, "approve", "low"},
		{"TC16: Weekday vip >50000", 60000, "vip", false, 0, "verify", "medium"},
		{"TC17: Weekday vip ≤50000", 40000, "vip", false, 0, "approve", "low"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, risk := classifyTransaction(tt.amount, tt.userTier, tt.isWeekend, tt.loginAttempts)
			if status != tt.wantStatus || risk != tt.wantRisk {
				t.Errorf("classifyTransaction(%v, %q, %v, %v) = (%q, %q), want (%q, %q)",
					tt.amount, tt.userTier, tt.isWeekend, tt.loginAttempts,
					status, risk, tt.wantStatus, tt.wantRisk)
			}
		})
	}
}
