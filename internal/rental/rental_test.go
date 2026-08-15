package rental_test

import (
	"errors"
	"testing"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/rental"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

func newService(t *testing.T) (*rental.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return rental.New(st), st
}

// bookDog takes the spare companion dog home for a week.
func bookDog(t *testing.T, service *rental.Service) *model.Rental {
	t.Helper()
	order, err := service.Book(rental.Request{
		UnitID: "U-0005", Customer: "建湖客户", From: "2026-04-20", To: "2026-04-26",
	})
	if err != nil {
		t.Fatalf("Book returned %v", err)
	}
	return order
}

func TestQuoteOfARobot(t *testing.T) {
	service, _ := newService(t)
	quote, err := service.Quote("U-0005", "2026-04-20", "2026-04-26")
	if err != nil {
		t.Fatalf("Quote returned %v", err)
	}
	if quote.Days != 7 {
		t.Errorf("Days = %d, want 7", quote.Days)
	}
	if quote.TotalFen != 335_870 {
		t.Errorf("TotalFen = %d, want 335870", quote.TotalFen)
	}
}

func TestQuoteValidates(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Quote("U-NOPE", "2026-04-20", "2026-04-26"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Quote of an unknown robot returned %v, want ErrNotFound", err)
	}
	if _, err := service.Quote("U-0005", "nope", "2026-04-26"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Quote with a bad date returned %v, want ErrInvalid", err)
	}
}

func TestQuoteOfAModelThatIsNotForRent(t *testing.T) {
	service, st := newService(t)
	// P-UNITREE-06 is not for rent.
	if err := st.PutUnit(&model.Unit{
		ID: "U-9001", ProductID: "P-UNITREE-06", Serial: "SN-X", State: model.UnitInStock,
	}); err != nil {
		t.Fatalf("PutUnit returned %v", err)
	}
	if _, err := service.Quote("U-9001", "2026-04-20", "2026-04-26"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Quote returned %v, want ErrInvalid", err)
	}
}

func TestBookTakesTheRobotOut(t *testing.T) {
	service, st := newService(t)
	order := bookDog(t, service)

	if order.ID != "R-000001" {
		t.Errorf("ID = %q, want R-000001", order.ID)
	}
	if order.State != model.RentalOut {
		t.Errorf("State = %s, want out", order.State)
	}
	if order.Days != 7 {
		t.Errorf("Days = %d, want 7", order.Days)
	}
	if order.RentFen != 125_370 {
		t.Errorf("RentFen = %d, want 125370", order.RentFen)
	}
	if order.InsuranceFen != 10_500 {
		t.Errorf("InsuranceFen = %d, want 10500", order.InsuranceFen)
	}
	if order.DepositFen != 200_000 {
		t.Errorf("DepositFen = %d, want 200000", order.DepositFen)
	}
	if order.TotalFen != 335_870 {
		t.Errorf("TotalFen = %d, want 335870", order.TotalFen)
	}

	unit, err := st.Unit("U-0005")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitRentedOut {
		t.Fatalf("the robot is %s, want rented_out", unit.State)
	}
}

func TestBookValidates(t *testing.T) {
	cases := []struct {
		name string
		req  rental.Request
		want error
	}{
		{"no customer", rental.Request{UnitID: "U-0005", From: "2026-04-20", To: "2026-04-26"}, errs.ErrInvalid},
		{"unknown robot", rental.Request{UnitID: "U-NOPE", Customer: "wang", From: "2026-04-20", To: "2026-04-26"}, errs.ErrNotFound},
		{"robot on display", rental.Request{UnitID: "U-0001", Customer: "wang", From: "2026-04-20", To: "2026-04-26"}, errs.ErrUnavailable},
		{"robot already out", rental.Request{UnitID: "U-0017", Customer: "wang", From: "2026-04-20", To: "2026-04-26"}, errs.ErrUnavailable},
		{"robot on the bench", rental.Request{UnitID: "U-0010", Customer: "wang", From: "2026-04-20", To: "2026-04-26"}, errs.ErrUnavailable},
		{"bad range", rental.Request{UnitID: "U-0005", Customer: "wang", From: "2026-04-26", To: "2026-04-20"}, errs.ErrInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newService(t)
			if _, err := service.Book(tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("Book returned %v, want %v", err, tc.want)
			}
		})
	}
}

func TestBookTheSameRobotTwice(t *testing.T) {
	service, _ := newService(t)
	bookDog(t, service)
	_, err := service.Book(rental.Request{
		UnitID: "U-0005", Customer: "另一位客户", From: "2026-05-01", To: "2026-05-03",
	})
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("the second Book returned %v, want ErrUnavailable", err)
	}
}

func TestReturnOnTime(t *testing.T) {
	service, st := newService(t)
	order := bookDog(t, service)

	refund, err := service.Return(order.ID, "2026-04-26", 0)
	if err != nil {
		t.Fatalf("Return returned %v", err)
	}
	if refund.RefundFen != 200_000 {
		t.Errorf("RefundFen = %d, want 200000", refund.RefundFen)
	}

	stored, err := st.Rental(order.ID)
	if err != nil {
		t.Fatalf("Rental returned %v", err)
	}
	if stored.State != model.RentalReturned {
		t.Errorf("State = %s, want returned", stored.State)
	}
	unit, err := st.Unit("U-0005")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitInStock {
		t.Errorf("the robot is %s, want in_stock", unit.State)
	}
}

func TestReturnWithDamageSendsTheRobotToTheWorkshop(t *testing.T) {
	service, st := newService(t)
	order := bookDog(t, service)

	refund, err := service.Return(order.ID, "2026-04-26", 40_000)
	if err != nil {
		t.Fatalf("Return returned %v", err)
	}
	if refund.RefundFen != 160_000 {
		t.Errorf("RefundFen = %d, want 160000", refund.RefundFen)
	}
	unit, err := st.Unit("U-0005")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitInRepair {
		t.Errorf("the robot is %s, want in_repair", unit.State)
	}
}

func TestReturnLate(t *testing.T) {
	service, _ := newService(t)
	order := bookDog(t, service)

	refund, err := service.Return(order.ID, "2026-04-28", 0)
	if err != nil {
		t.Fatalf("Return returned %v", err)
	}
	if refund.LateDays != 2 {
		t.Fatalf("LateDays = %d, want 2", refund.LateDays)
	}
	if refund.LateFeeFen != 2*(19_900+9_950) {
		t.Fatalf("LateFeeFen = %d, want %d", refund.LateFeeFen, 2*(19_900+9_950))
	}
}

func TestReturnValidates(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Return("R-NOPE", "2026-04-26", 0); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Return of an unknown order returned %v, want ErrNotFound", err)
	}
	order := bookDog(t, service)
	if _, err := service.Return(order.ID, "2026-04-26", 0); err != nil {
		t.Fatalf("Return returned %v", err)
	}
	if _, err := service.Return(order.ID, "2026-04-26", 0); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("the second Return returned %v, want ErrConflict", err)
	}
}

func TestRentalsAndOpen(t *testing.T) {
	service, _ := newService(t)
	if got := len(service.Rentals("")); got != 0 {
		t.Fatalf("a fresh book holds %d orders", got)
	}
	order := bookDog(t, service)
	if got := len(service.Rentals("")); got != 1 {
		t.Fatalf("the book holds %d orders, want 1", got)
	}
	if got := len(service.Rentals("U-0005")); got != 1 {
		t.Fatalf("U-0005 has %d orders, want 1", got)
	}
	if got := len(service.Open()); got != 1 {
		t.Fatalf("%d orders are out, want 1", got)
	}
	if _, err := service.Return(order.ID, "2026-04-26", 0); err != nil {
		t.Fatalf("Return returned %v", err)
	}
	if got := len(service.Open()); got != 0 {
		t.Fatalf("%d orders are out, want 0", got)
	}
}

func TestTotals(t *testing.T) {
	service, _ := newService(t)
	if totals := service.Totals(); totals.Orders != 0 || totals.RentFen != 0 {
		t.Fatalf("a fresh book reported %+v", totals)
	}

	order := bookDog(t, service)
	totals := service.Totals()
	if totals.Orders != 1 || totals.Out != 1 {
		t.Errorf("orders = %d, out = %d, want 1 and 1", totals.Orders, totals.Out)
	}
	if totals.Days != 7 {
		t.Errorf("Days = %d, want 7", totals.Days)
	}
	if totals.RentFen != 125_370 {
		t.Errorf("RentFen = %d, want 125370", totals.RentFen)
	}
	if totals.DepositFen != 200_000 {
		t.Errorf("DepositFen = %d, want 200000", totals.DepositFen)
	}
	if totals.RentLabel != "1253.70元" {
		t.Errorf("RentLabel = %q, want 1253.70元", totals.RentLabel)
	}

	if _, err := service.Return(order.ID, "2026-04-26", 0); err != nil {
		t.Fatalf("Return returned %v", err)
	}
	totals = service.Totals()
	if totals.Out != 0 || totals.DepositFen != 0 {
		t.Errorf("after the return: out = %d, deposit = %d, want 0 and 0", totals.Out, totals.DepositFen)
	}
	if totals.RentFen != 125_370 {
		t.Errorf("RentFen = %d, want the rent to stay on the books", totals.RentFen)
	}
}

func TestBookAMonthHalvesTheDeposit(t *testing.T) {
	service, _ := newService(t)
	order, err := service.Book(rental.Request{
		UnitID: "U-0005", Customer: "长租客户", From: "2026-04-20", To: "2026-05-19",
	})
	if err != nil {
		t.Fatalf("Book returned %v", err)
	}
	if order.Days != 30 {
		t.Fatalf("Days = %d, want 30", order.Days)
	}
	if order.DepositFen != 100_000 {
		t.Fatalf("DepositFen = %d, want 100000", order.DepositFen)
	}
	if order.TotalFen != 592_750 {
		t.Fatalf("TotalFen = %d, want 592750", order.TotalFen)
	}
	_ = seed.PromoProductID
}
