// Package pricing prices a rental of the store.
//
// A visitor can take a robot home for a few days or keep it for a month, so the
// counter needs one place that turns a date range into a quote: rent, damage
// cover, deposit and the total the customer pays.
package pricing

import (
	"fmt"

	"robot4s/internal/errs"
	"robot4s/internal/model"
)

// Tier is one step of the length discount.
type Tier struct {
	// MinDays is the shortest rental that reaches this step. The threshold
	// counts as reached, so a rental of exactly MinDays days gets the discount.
	MinDays int `json:"min_days"`
	// Percent is how much comes off the base rent.
	Percent int `json:"percent"`
	// Label names the step on the receipt.
	Label string `json:"label"`
}

// Tiers returns the length discount steps, the longest rental first.
//
// The steps are the ones printed on the price board of the counter:
//
//	30 days or more   25% off
//	14 days or more   15% off
//	 7 days or more   10% off
//	 3 days or more    5% off
//	 shorter           no discount
func Tiers() []Tier {
	return []Tier{
		{MinDays: 30, Percent: 25, Label: "月租"},
		{MinDays: 14, Percent: 15, Label: "双周租"},
		{MinDays: 7, Percent: 10, Label: "周租"},
		{MinDays: 3, Percent: 5, Label: "短租"},
		{MinDays: 1, Percent: 0, Label: "日租"},
	}
}

// TierFor returns the discount step a rental of days days reaches.
//
// A rental of exactly the threshold length reaches the step, which is why the
// comparison is "days >= MinDays" and not "days > MinDays".
func TierFor(days int) Tier {
	for _, tier := range Tiers() {
		if days >= tier.MinDays {
			return tier
		}
	}
	return Tier{MinDays: 1, Percent: 0, Label: "日租"}
}

// DepositWaiverMinDays is the rental length from which the store only asks for
// half the deposit. A rental of exactly this many days already gets the waiver.
const DepositWaiverMinDays = 30

// Quote is what the counter prints for a rental.
type Quote struct {
	ProductID string `json:"product_id"`
	From      string `json:"from"`
	To        string `json:"to"`
	// Days is the number of calendar days the rental covers, both ends included.
	Days int `json:"days"`
	// DailyRentFen is the daily rent of the model, in fen.
	DailyRentFen int `json:"daily_rent_fen"`
	// BaseRentFen is Days times DailyRentFen, before any discount.
	BaseRentFen int `json:"base_rent_fen"`
	// TierPercent is the length discount that applies, in percent.
	TierPercent int `json:"tier_percent"`
	// TierLabel names the discount step on the receipt.
	TierLabel string `json:"tier_label"`
	// DiscountFen is what the length discount takes off the base rent.
	DiscountFen int `json:"discount_fen"`
	// RentFen is the rent the customer pays, the discount already applied.
	RentFen int `json:"rent_fen"`
	// InsuranceFen is the damage cover of the whole rental, in fen.
	InsuranceFen int `json:"insurance_fen"`
	// DepositFen is the deposit the customer leaves, in fen.
	DepositFen int `json:"deposit_fen"`
	// DepositWaived reports whether the long rental waiver halved the deposit.
	DepositWaived bool `json:"deposit_waived"`
	// TotalFen is rent plus damage cover plus deposit, in fen.
	TotalFen int `json:"total_fen"`
	// TotalLabel renders TotalFen as yuan.
	TotalLabel string `json:"total_label"`
}

// Request is the payload accepted by Price.
type Request struct {
	ProductID string `json:"product_id"`
	From      string `json:"from"`
	To        string `json:"to"`
}

// Price turns a date range into a quote.
//
// The rules, in order:
//
//  1. The rental covers whole calendar days and both ends are included, so
//     from 2026-03-10 to 2026-03-10 is one day and to 2026-03-12 is three.
//  2. The base rent is the number of days times the daily rent of the model.
//  3. The length discount of the step the rental reaches comes off the base
//     rent, rounded down; the threshold of a step counts as reached.
//  4. The damage cover is the number of days times the daily cover of the model
//     and is never discounted.
//  5. The deposit is the deposit of the model, halved for a rental of thirty
//     days or more, rounded down.
//  6. The total is rent plus damage cover plus deposit.
func Price(product model.Product, req Request) (Quote, error) {
	if product.ID == "" {
		return Quote{}, fmt.Errorf("price: product is required: %w", errs.ErrInvalid)
	}
	if !product.Rentable() {
		return Quote{}, fmt.Errorf("price %s: the model is not for rent: %w", product.ID, errs.ErrInvalid)
	}

	days, err := model.DaysInclusive(req.From, req.To)
	if err != nil {
		return Quote{}, fmt.Errorf("price %s: %v: %w", product.ID, err, errs.ErrInvalid)
	}
	if days <= 0 {
		return Quote{}, fmt.Errorf("price %s: a rental covers at least one day: %w", product.ID, errs.ErrInvalid)
	}

	tier := TierFor(days)
	base := days * product.DailyRentFen
	discount := base * tier.Percent / 100
	insurance := days * product.InsurancePerDayFen

	deposit := product.DepositFen
	waived := days >= DepositWaiverMinDays
	if waived {
		deposit /= 2
	}

	quote := Quote{
		ProductID:     product.ID,
		From:          req.From,
		To:            req.To,
		Days:          days,
		DailyRentFen:  product.DailyRentFen,
		BaseRentFen:   base,
		TierPercent:   tier.Percent,
		TierLabel:     tier.Label,
		DiscountFen:   discount,
		RentFen:       base - discount,
		InsuranceFen:  insurance,
		DepositFen:    deposit,
		DepositWaived: waived,
	}
	quote.TotalFen = quote.RentFen + quote.InsuranceFen + quote.DepositFen
	quote.TotalLabel = model.FormatYuan(quote.TotalFen)
	return quote, nil
}

// Refund is what the counter gives back when a rental comes home.
type Refund struct {
	RentalID string `json:"rental_id"`
	// DepositFen is the deposit that was left at the counter.
	DepositFen int `json:"deposit_fen"`
	// LateDays counts the days the robot came back late.
	LateDays int `json:"late_days"`
	// LateFeeFen is the penalty for the late days, in fen.
	LateFeeFen int `json:"late_fee_fen"`
	// DamageFen is what the workshop charges for damage, in fen.
	DamageFen int `json:"damage_fen"`
	// RefundFen is what the customer gets back, never below zero.
	RefundFen int `json:"refund_fen"`
	// RefundLabel renders RefundFen as yuan.
	RefundLabel string `json:"refund_label"`
}

// LatePenaltyPercent is the surcharge on the daily rent of a late day.
const LatePenaltyPercent = 50

// Settle works out what comes back to the customer.
//
// A day late costs the daily rent plus a surcharge; the damage the workshop
// found is deducted as well. The refund never goes below zero.
func Settle(rental *model.Rental, product model.Product, returnedOn string, damageFen int) (Refund, error) {
	if rental == nil {
		return Refund{}, fmt.Errorf("settle: rental is required: %w", errs.ErrInvalid)
	}
	if damageFen < 0 {
		return Refund{}, fmt.Errorf("settle %s: damage must not be negative: %w", rental.ID, errs.ErrInvalid)
	}

	due, err := model.ParseDate(rental.To)
	if err != nil {
		return Refund{}, fmt.Errorf("settle %s: due date %q: %w", rental.ID, rental.To, errs.ErrInvalid)
	}
	back, err := model.ParseDate(returnedOn)
	if err != nil {
		return Refund{}, fmt.Errorf("settle %s: return date %q: %w", rental.ID, returnedOn, errs.ErrInvalid)
	}

	late := 0
	if back.After(due) {
		late = int(back.Sub(due).Hours() / 24)
	}

	daily := product.DailyRentFen
	lateFee := late * (daily + daily*LatePenaltyPercent/100)

	refund := rental.DepositFen - lateFee - damageFen
	if refund < 0 {
		refund = 0
	}

	out := Refund{
		RentalID:   rental.ID,
		DepositFen: rental.DepositFen,
		LateDays:   late,
		LateFeeFen: lateFee,
		DamageFen:  damageFen,
		RefundFen:  refund,
	}
	out.RefundLabel = model.FormatYuan(refund)
	return out, nil
}
