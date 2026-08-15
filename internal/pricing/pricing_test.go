package pricing_test

import (
	"errors"
	"testing"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/pricing"
)

// dog is the model the counter quotes most often: 199.00元 a day, 2000.00元
// deposit and 15.00元 damage cover a day.
func dog() model.Product {
	return model.Product{
		ID:                 "P-UNITREE-01",
		BrandID:            "B-UNITREE",
		Name:               "宇树 Go2 陪伴机器狗",
		Category:           model.CategoryCompanion,
		ListPriceFen:       998_000,
		DailyRentFen:       19_900,
		DepositFen:         200_000,
		InsurancePerDayFen: 1_500,
		WarrantyMonths:     12,
		Serviceable:        true,
	}
}

func TestTiersAreOrderedAndDistinct(t *testing.T) {
	tiers := pricing.Tiers()
	if len(tiers) != 5 {
		t.Fatalf("the price board has %d steps, want 5", len(tiers))
	}
	for i := 1; i < len(tiers); i++ {
		if tiers[i-1].MinDays <= tiers[i].MinDays {
			t.Fatalf("steps are not ordered: %d before %d", tiers[i-1].MinDays, tiers[i].MinDays)
		}
		if tiers[i-1].Percent < tiers[i].Percent {
			t.Fatalf("a shorter rental gets a bigger discount: %d%% then %d%%",
				tiers[i-1].Percent, tiers[i].Percent)
		}
	}
	for _, tier := range tiers {
		if tier.Label == "" {
			t.Fatalf("step %d carries no label", tier.MinDays)
		}
	}
}

func TestPriceRejectsAProductWithoutAnID(t *testing.T) {
	_, err := pricing.Price(model.Product{}, pricing.Request{From: "2026-04-20", To: "2026-04-21"})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Price returned %v, want ErrInvalid", err)
	}
}

func TestPriceRejectsAModelThatIsNotForRent(t *testing.T) {
	product := dog()
	product.DailyRentFen = 0
	_, err := pricing.Price(product, pricing.Request{From: "2026-04-20", To: "2026-04-21"})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Price returned %v, want ErrInvalid", err)
	}
}

func TestPriceRejectsBadDates(t *testing.T) {
	cases := []pricing.Request{
		{From: "", To: ""},
		{From: "nope", To: "2026-04-21"},
		{From: "2026-04-20", To: "nope"},
		{From: "2026-04-21", To: "2026-04-20"},
	}
	for _, req := range cases {
		if _, err := pricing.Price(dog(), req); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("Price(%+v) returned %v, want ErrInvalid", req, err)
		}
	}
}

func TestPriceCarriesTheRequestBack(t *testing.T) {
	quote, err := pricing.Price(dog(), pricing.Request{From: "2026-04-20", To: "2026-04-22"})
	if err != nil {
		t.Fatalf("Price returned %v", err)
	}
	if quote.ProductID != "P-UNITREE-01" {
		t.Errorf("ProductID = %q", quote.ProductID)
	}
	if quote.From != "2026-04-20" || quote.To != "2026-04-22" {
		t.Errorf("range = %s..%s", quote.From, quote.To)
	}
	if quote.DailyRentFen != 19_900 {
		t.Errorf("DailyRentFen = %d, want 19900", quote.DailyRentFen)
	}
	if quote.TotalLabel == "" {
		t.Error("TotalLabel is empty")
	}
}

func TestSettleWithoutARental(t *testing.T) {
	if _, err := pricing.Settle(nil, dog(), "2026-04-27", 0); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Settle(nil) returned %v, want ErrInvalid", err)
	}
}

func TestSettleRejectsNegativeDamage(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "2026-04-26", DepositFen: 200_000}
	if _, err := pricing.Settle(rental, dog(), "2026-04-26", -1); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Settle returned %v, want ErrInvalid", err)
	}
}

func TestSettleRejectsBadDates(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "nope", DepositFen: 200_000}
	if _, err := pricing.Settle(rental, dog(), "2026-04-26", 0); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Settle with a bad due date returned %v, want ErrInvalid", err)
	}
	rental.To = "2026-04-26"
	if _, err := pricing.Settle(rental, dog(), "nope", 0); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Settle with a bad return date returned %v, want ErrInvalid", err)
	}
}

func TestSettleOnTime(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "2026-04-26", DepositFen: 200_000}
	refund, err := pricing.Settle(rental, dog(), "2026-04-26", 0)
	if err != nil {
		t.Fatalf("Settle returned %v", err)
	}
	if refund.LateDays != 0 || refund.LateFeeFen != 0 {
		t.Errorf("late = %d days, fee = %d", refund.LateDays, refund.LateFeeFen)
	}
	if refund.RefundFen != 200_000 {
		t.Errorf("RefundFen = %d, want 200000", refund.RefundFen)
	}
	if refund.RefundLabel != "2000.00元" {
		t.Errorf("RefundLabel = %q, want 2000.00元", refund.RefundLabel)
	}
}

func TestSettleEarly(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "2026-04-26", DepositFen: 200_000}
	refund, err := pricing.Settle(rental, dog(), "2026-04-24", 0)
	if err != nil {
		t.Fatalf("Settle returned %v", err)
	}
	if refund.LateDays != 0 {
		t.Errorf("LateDays = %d, want 0", refund.LateDays)
	}
	if refund.RefundFen != 200_000 {
		t.Errorf("RefundFen = %d, want 200000", refund.RefundFen)
	}
}

func TestSettleLate(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "2026-04-26", DepositFen: 200_000}
	refund, err := pricing.Settle(rental, dog(), "2026-04-29", 0)
	if err != nil {
		t.Fatalf("Settle returned %v", err)
	}
	if refund.LateDays != 3 {
		t.Fatalf("LateDays = %d, want 3", refund.LateDays)
	}
	// 199.00元 a day plus half of it as a penalty, three days over.
	wantFee := 3 * (19_900 + 19_900*pricing.LatePenaltyPercent/100)
	if refund.LateFeeFen != wantFee {
		t.Fatalf("LateFeeFen = %d, want %d", refund.LateFeeFen, wantFee)
	}
	if refund.RefundFen != 200_000-wantFee {
		t.Fatalf("RefundFen = %d, want %d", refund.RefundFen, 200_000-wantFee)
	}
}

func TestSettleWithDamage(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "2026-04-26", DepositFen: 200_000}
	refund, err := pricing.Settle(rental, dog(), "2026-04-26", 50_000)
	if err != nil {
		t.Fatalf("Settle returned %v", err)
	}
	if refund.DamageFen != 50_000 {
		t.Errorf("DamageFen = %d, want 50000", refund.DamageFen)
	}
	if refund.RefundFen != 150_000 {
		t.Errorf("RefundFen = %d, want 150000", refund.RefundFen)
	}
}

func TestSettleNeverRefundsBelowZero(t *testing.T) {
	rental := &model.Rental{ID: "R-1", To: "2026-04-26", DepositFen: 20_000}
	refund, err := pricing.Settle(rental, dog(), "2026-05-26", 500_000)
	if err != nil {
		t.Fatalf("Settle returned %v", err)
	}
	if refund.RefundFen != 0 {
		t.Fatalf("RefundFen = %d, want 0", refund.RefundFen)
	}
	if refund.RefundLabel != "0.00元" {
		t.Fatalf("RefundLabel = %q, want 0.00元", refund.RefundLabel)
	}
}
