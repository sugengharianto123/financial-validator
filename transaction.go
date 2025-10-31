package main

// classifyTransaction mengevaluasi transaksi berdasarkan:
// amount: jumlah uang (0 < amount ≤ 100000)
// userTier: "basic", "premium", atau "vip"
// isWeekend: apakah hari ini akhir pekan
// loginAttempts: jumlah percobaan login terakhir (0–10)
// Mengembalikan (status, riskLevel)
func classifyTransaction(amount float64, userTier string, isWeekend bool, loginAttempts int) (status string, risk string) {
	if amount <= 0 || amount > 100000 { //[1]
		return "blocked", "invalid_amount" //[2]
	}
	if userTier != "basic" && userTier != "premium" && userTier != "vip" { //[3]
		return "blocked", "invalid_tier" //[4]
	}
	if loginAttempts < 0 || loginAttempts > 10 { //[5]
		return "blocked", "suspicious_activity" //[6]
	}
	if loginAttempts > 3 { //[7]
		if amount > 5000 { //[8]
			return "blocked", "high_risk" //[9]
		}
		return "verify", "medium" //[10]
	}
	if isWeekend { //[11]
		if userTier == "basic" { //[12]
			if amount > 1000 { //[13]
				return "verify", "medium" //[14
			}
			return "approve", "low" //[15]
		} else if userTier == "premium" { //[16]
			if amount > 5000 { //[17]
				return "verify", "medium" //[18]
			}
			return "approve", "low" //[19]
		} else { // vip //[20]
			if amount > 20000 { //[21]
				return "verify", "medium" //[22]
			}
			return "approve", "low" //[23]
		}
	} else { // weekday //[24]
		if userTier == "basic" { //[25]
			if amount > 2000 { //[26]
				return "verify", "medium" //[27]
			}
			return "approve", "low" //[28]
		} else if userTier == "premium" { //[29]
			if amount > 10000 { //[30]
				return "verify", "medium" //[31]
			}
			return "approve", "low" //[32]
		} else { // vip //[33]
			if amount > 50000 { //[34]
				return "verify", "medium" //[35]
			}
			return "approve", "low" //[36]
		}
	}
}
