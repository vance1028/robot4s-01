package pricing_test

import (
	"fmt"
	"testing"

	"robot4s/internal/pricing"
)

func quoteOf(t *testing.T, from, to string) pricing.Quote {
	t.Helper()
	quote, err := pricing.Price(dog(), pricing.Request{From: from, To: to})
	if err != nil {
		t.Fatalf("Price(%s..%s) returned %v", from, to, err)
	}
	return quote
}

func TestQuoteRulesCountBothEndsOfTheRange(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want int
	}{
		{"2026-04-20", "2026-04-20", 1},
		{"2026-04-20", "2026-04-21", 2},
		{"2026-04-20", "2026-04-22", 3},
		{"2026-04-20", "2026-04-26", 7},
		{"2026-04-20", "2026-05-03", 14},
		{"2026-04-20", "2026-05-19", 30},
		{"2026-02-27", "2026-03-01", 3},
		{"2026-12-30", "2027-01-02", 4},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s..%s", tc.from, tc.to), func(t *testing.T) {
			quote := quoteOf(t, tc.from, tc.to)
			if quote.Days != tc.want {
				t.Fatalf("Days = %d, want %d", quote.Days, tc.want)
			}
			if quote.BaseRentFen != tc.want*19_900 {
				t.Fatalf("BaseRentFen = %d, want %d", quote.BaseRentFen, tc.want*19_900)
			}
			if quote.InsuranceFen != tc.want*1_500 {
				t.Fatalf("InsuranceFen = %d, want %d", quote.InsuranceFen, tc.want*1_500)
			}
		})
	}
}

func TestQuoteRulesTierThresholdCountsAsReached(t *testing.T) {
	cases := []struct {
		days    int
		percent int
		label   string
	}{
		{1, 0, "日租"},
		{2, 0, "日租"},
		{3, 5, "短租"},
		{4, 5, "短租"},
		{6, 5, "短租"},
		{7, 10, "周租"},
		{8, 10, "周租"},
		{13, 10, "周租"},
		{14, 15, "双周租"},
		{15, 15, "双周租"},
		{29, 15, "双周租"},
		{30, 25, "月租"},
		{31, 25, "月租"},
		{60, 25, "月租"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d-days", tc.days), func(t *testing.T) {
			if got := pricing.TierFor(tc.days); got.Percent != tc.percent || got.Label != tc.label {
				t.Fatalf("TierFor(%d) = %d%% %q, want %d%% %q",
					tc.days, got.Percent, got.Label, tc.percent, tc.label)
			}
		})
	}
}

func TestQuoteRulesApplyTheTierOfTheRange(t *testing.T) {
	cases := []struct {
		from    string
		to      string
		days    int
		percent int
		label   string
	}{
		{"2026-04-20", "2026-04-20", 1, 0, "日租"},
		{"2026-04-20", "2026-04-21", 2, 0, "日租"},
		{"2026-04-20", "2026-04-22", 3, 5, "短租"},
		{"2026-04-20", "2026-04-25", 6, 5, "短租"},
		{"2026-04-20", "2026-04-26", 7, 10, "周租"},
		{"2026-05-01", "2026-05-13", 13, 10, "周租"},
		{"2026-05-01", "2026-05-14", 14, 15, "双周租"},
		{"2026-05-01", "2026-05-29", 29, 15, "双周租"},
		{"2026-04-20", "2026-05-19", 30, 25, "月租"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d-days", tc.days), func(t *testing.T) {
			quote := quoteOf(t, tc.from, tc.to)
			if quote.Days != tc.days {
				t.Fatalf("Days = %d, want %d", quote.Days, tc.days)
			}
			if quote.TierPercent != tc.percent {
				t.Errorf("TierPercent = %d, want %d", quote.TierPercent, tc.percent)
			}
			if quote.TierLabel != tc.label {
				t.Errorf("TierLabel = %q, want %q", quote.TierLabel, tc.label)
			}
		})
	}
}

func TestQuoteRulesDiscountOnlyTouchesTheRent(t *testing.T) {
	cases := []struct {
		from string
		to   string
		days int
	}{
		{"2026-04-20", "2026-04-20", 1},
		{"2026-04-20", "2026-04-22", 3},
		{"2026-04-20", "2026-04-26", 7},
		{"2026-05-01", "2026-05-14", 14},
		{"2026-04-20", "2026-05-19", 30},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d-days", tc.days), func(t *testing.T) {
			quote := quoteOf(t, tc.from, tc.to)
			base := tc.days * 19_900
			discount := base * quote.TierPercent / 100
			if quote.BaseRentFen != base {
				t.Errorf("BaseRentFen = %d, want %d", quote.BaseRentFen, base)
			}
			if quote.DiscountFen != discount {
				t.Errorf("DiscountFen = %d, want %d", quote.DiscountFen, discount)
			}
			if quote.RentFen != base-discount {
				t.Errorf("RentFen = %d, want %d", quote.RentFen, base-discount)
			}
			if quote.InsuranceFen != tc.days*1_500 {
				t.Errorf("InsuranceFen = %d, want %d: the cover is never discounted",
					quote.InsuranceFen, tc.days*1_500)
			}
		})
	}
}

func TestQuoteRulesHalveTheDepositFromThirtyDays(t *testing.T) {
	cases := []struct {
		from    string
		to      string
		days    int
		deposit int
		waived  bool
	}{
		{"2026-04-20", "2026-04-20", 1, 200_000, false},
		{"2026-05-01", "2026-05-29", 29, 200_000, false},
		{"2026-04-20", "2026-05-19", 30, 100_000, true},
		{"2026-04-20", "2026-05-20", 31, 100_000, true},
		{"2026-04-20", "2026-06-18", 60, 100_000, true},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d-days", tc.days), func(t *testing.T) {
			quote := quoteOf(t, tc.from, tc.to)
			if quote.Days != tc.days {
				t.Fatalf("Days = %d, want %d", quote.Days, tc.days)
			}
			if quote.DepositWaived != tc.waived {
				t.Errorf("DepositWaived = %v, want %v", quote.DepositWaived, tc.waived)
			}
			if quote.DepositFen != tc.deposit {
				t.Errorf("DepositFen = %d, want %d", quote.DepositFen, tc.deposit)
			}
		})
	}
}

func TestQuoteRulesExactTotals(t *testing.T) {
	cases := []struct {
		name         string
		from         string
		to           string
		days         int
		tierPercent  int
		baseRentFen  int
		discountFen  int
		rentFen      int
		insuranceFen int
		depositFen   int
		totalFen     int
		totalLabel   string
	}{
		{
			name: "one day", from: "2026-04-20", to: "2026-04-20", days: 1, tierPercent: 0,
			baseRentFen: 19_900, discountFen: 0, rentFen: 19_900,
			insuranceFen: 1_500, depositFen: 200_000, totalFen: 221_400, totalLabel: "2214.00元",
		},
		{
			name: "three days", from: "2026-04-20", to: "2026-04-22", days: 3, tierPercent: 5,
			baseRentFen: 59_700, discountFen: 2_985, rentFen: 56_715,
			insuranceFen: 4_500, depositFen: 200_000, totalFen: 261_215, totalLabel: "2612.15元",
		},
		{
			name: "a week", from: "2026-04-20", to: "2026-04-26", days: 7, tierPercent: 10,
			baseRentFen: 139_300, discountFen: 13_930, rentFen: 125_370,
			insuranceFen: 10_500, depositFen: 200_000, totalFen: 335_870, totalLabel: "3358.70元",
		},
		{
			name: "two weeks", from: "2026-05-01", to: "2026-05-14", days: 14, tierPercent: 15,
			baseRentFen: 278_600, discountFen: 41_790, rentFen: 236_810,
			insuranceFen: 21_000, depositFen: 200_000, totalFen: 457_810, totalLabel: "4578.10元",
		},
		{
			name: "a month", from: "2026-04-20", to: "2026-05-19", days: 30, tierPercent: 25,
			baseRentFen: 597_000, discountFen: 149_250, rentFen: 447_750,
			insuranceFen: 45_000, depositFen: 100_000, totalFen: 592_750, totalLabel: "5927.50元",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			quote := quoteOf(t, tc.from, tc.to)
			if quote.Days != tc.days {
				t.Errorf("Days = %d, want %d", quote.Days, tc.days)
			}
			if quote.TierPercent != tc.tierPercent {
				t.Errorf("TierPercent = %d, want %d", quote.TierPercent, tc.tierPercent)
			}
			if quote.BaseRentFen != tc.baseRentFen {
				t.Errorf("BaseRentFen = %d, want %d", quote.BaseRentFen, tc.baseRentFen)
			}
			if quote.DiscountFen != tc.discountFen {
				t.Errorf("DiscountFen = %d, want %d", quote.DiscountFen, tc.discountFen)
			}
			if quote.RentFen != tc.rentFen {
				t.Errorf("RentFen = %d, want %d", quote.RentFen, tc.rentFen)
			}
			if quote.InsuranceFen != tc.insuranceFen {
				t.Errorf("InsuranceFen = %d, want %d", quote.InsuranceFen, tc.insuranceFen)
			}
			if quote.DepositFen != tc.depositFen {
				t.Errorf("DepositFen = %d, want %d", quote.DepositFen, tc.depositFen)
			}
			if quote.TotalFen != tc.totalFen {
				t.Errorf("TotalFen = %d, want %d", quote.TotalFen, tc.totalFen)
			}
			if quote.TotalLabel != tc.totalLabel {
				t.Errorf("TotalLabel = %q, want %q", quote.TotalLabel, tc.totalLabel)
			}
		})
	}
}

func TestQuoteRulesTotalAddsUp(t *testing.T) {
	ranges := [][2]string{
		{"2026-04-20", "2026-04-20"},
		{"2026-04-20", "2026-04-22"},
		{"2026-04-20", "2026-04-26"},
		{"2026-05-01", "2026-05-14"},
		{"2026-04-20", "2026-05-19"},
		{"2026-04-20", "2026-06-18"},
	}
	for _, r := range ranges {
		quote := quoteOf(t, r[0], r[1])
		want := quote.RentFen + quote.InsuranceFen + quote.DepositFen
		if quote.TotalFen != want {
			t.Errorf("%s..%s: TotalFen = %d, want %d", r[0], r[1], quote.TotalFen, want)
		}
		if quote.RentFen+quote.DiscountFen != quote.BaseRentFen {
			t.Errorf("%s..%s: rent %d plus discount %d does not add up to the base %d",
				r[0], r[1], quote.RentFen, quote.DiscountFen, quote.BaseRentFen)
		}
	}
}

func TestQuoteRulesGrowWithTheRange(t *testing.T) {
	previousBase := 0
	previousDays := 0
	previousPercent := 0
	for days := 1; days <= 40; days++ {
		to := fmt.Sprintf("2026-04-%02d", 19+days)
		if days > 11 {
			// Roll into May once April runs out.
			to = fmt.Sprintf("2026-05-%02d", days-11)
		}
		quote := quoteOf(t, "2026-04-20", to)
		if quote.Days != days {
			t.Fatalf("range 2026-04-20..%s covers %d days, want %d", to, quote.Days, days)
		}
		if quote.Days <= previousDays {
			t.Errorf("%d days did not grow past %d", quote.Days, previousDays)
		}
		if quote.BaseRentFen <= previousBase {
			t.Errorf("%d days have a base rent of %d, not above the %d of %d days",
				days, quote.BaseRentFen, previousBase, days-1)
		}
		if quote.TierPercent < previousPercent {
			t.Errorf("%d days get %d%% off, less than the %d%% of %d days",
				days, quote.TierPercent, previousPercent, days-1)
		}
		if quote.RentFen > quote.BaseRentFen {
			t.Errorf("%d days: rent %d is above the base rent %d", days, quote.RentFen, quote.BaseRentFen)
		}
		previousBase = quote.BaseRentFen
		previousDays = quote.Days
		previousPercent = quote.TierPercent
	}
}

func TestQuoteRulesAreDeterministic(t *testing.T) {
	first := quoteOf(t, "2026-04-20", "2026-04-26")
	for i := 0; i < 20; i++ {
		again := quoteOf(t, "2026-04-20", "2026-04-26")
		if again != first {
			t.Fatalf("round %d gave %+v, first run gave %+v", i, again, first)
		}
	}
}
