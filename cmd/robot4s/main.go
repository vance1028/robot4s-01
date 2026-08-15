// Command robot4s is the back office of a robot 4S store.
//
// 江苏建湖的这家机器人 4S 店开在当地机器人产业园门口：1600 平方米展厅、73 个机器人
// 品牌、1100 余件产品。机器人齐舞、陪伴机器狗互动、炒菜与护理机器人上岗演示各占一个
// 展区，现场能看、能买、能租、也能修，这个服务就负责把这四件事管起来。
//
// It ships an HTTP API and a set of subcommands on top of an in-memory store
// that is preloaded with a demo data set.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"robot4s/internal/api"
	"robot4s/internal/catalog"
	"robot4s/internal/demo"
	"robot4s/internal/errs"
	"robot4s/internal/inventory"
	"robot4s/internal/model"
	"robot4s/internal/rehearsal"
	"robot4s/internal/rental"
	"robot4s/internal/repair"
	"robot4s/internal/report"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

// version is the build identity reported by the version subcommand.
const version = "robot4s 0.4.0"

const usage = `robot4s - 机器人 4S 店运营后台

usage: robot4s <command> [flags]

commands:
  serve      run the HTTP API
  overview   print the store overview
  brands     print the brand wall
  catalog    print one page of the catalogue
  scenes     print the six demo scenes
  zones      print the showroom zones and what stands in them
  board      print the demo timetable of one day
  quote      print the rental quote of one robot
  workshop   print the workshop board
  stock      print the robot counts by state
  version    print the build identity
`

// app bundles everything a subcommand needs.
type app struct {
	store     *store.Store
	catalog   *catalog.Service
	inventory *inventory.Service
	demo      *demo.Service
	rental    *rental.Service
	repair    *repair.Service
	report    *report.Service
	rehearsal *rehearsal.Runner
	now       func() time.Time
	out       io.Writer
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "robot4s:", err)
		os.Exit(exitCode(err))
	}
}

// exitCode maps an error onto a process exit code.
func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errs.ErrUpstream), errors.Is(err, errs.ErrBusy):
		return 4
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return 3
	case errors.Is(err, errs.ErrInvalid):
		return 2
	default:
		return 1
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}

	command, rest := args[0], args[1:]
	switch command {
	case "version":
		fmt.Fprintln(out, version)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	}

	application, err := newApp(out)
	if err != nil {
		return err
	}

	switch command {
	case "serve":
		return application.serve(rest)
	case "overview":
		return application.overviewCmd(rest)
	case "brands":
		return application.brandsCmd(rest)
	case "catalog":
		return application.catalogCmd(rest)
	case "scenes":
		return application.scenesCmd(rest)
	case "zones":
		return application.zonesCmd(rest)
	case "board":
		return application.boardCmd(rest)
	case "quote":
		return application.quoteCmd(rest)
	case "workshop":
		return application.workshopCmd(rest)
	case "stock":
		return application.stockCmd(rest)
	default:
		fmt.Fprint(out, usage)
		return fmt.Errorf("unknown command %q: %w", command, errs.ErrInvalid)
	}
}

// newApp builds the service graph and loads the demo data set.
func newApp(out io.Writer) (*app, error) {
	st := store.New()
	now := time.Now
	if err := seed.Load(st); err != nil {
		return nil, err
	}
	cat := catalog.New(st, seed.PromoProductID)
	inv := inventory.New(st)
	dem := demo.New(st)
	ren := rental.New(st)
	rep := repair.New(st, now)
	run := rehearsal.New(rehearsal.Config{Budget: 2 * time.Second, Workers: 2},
		func(context.Context, string) error { return nil })
	return &app{
		store:     st,
		catalog:   cat,
		inventory: inv,
		demo:      dem,
		rental:    ren,
		repair:    rep,
		report:    report.New(st, cat, inv, dem, ren, rep),
		rehearsal: run,
		now:       now,
		out:       out,
	}, nil
}

func (a *app) serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(a.out)
	addr := fs.String("addr", "127.0.0.1:8730", "listen address")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("serve: %w", errs.ErrInvalid)
	}

	logger := log.New(os.Stderr, "robot4s ", log.LstdFlags)
	handler := api.NewServer(api.Deps{
		Store:     a.store,
		Catalog:   a.catalog,
		Inventory: a.inventory,
		Demo:      a.demo,
		Rental:    a.rental,
		Repair:    a.repair,
		Report:    a.report,
		Rehearsal: a.rehearsal,
		Now:       a.now,
		Logger:    logger,
	})
	server := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Printf("listening on %s", *addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func (a *app) overviewCmd(args []string) error {
	fs := flag.NewFlagSet("overview", flag.ContinueOnError)
	fs.SetOutput(a.out)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("overview: %w", errs.ErrInvalid)
	}
	overview := a.report.Overview()
	fmt.Fprintf(a.out, "展厅 %d 平方米，展区 %d 个（开放 %d），品牌 %d 个，产品 %d 件\n",
		overview.ShowroomSqm, overview.Zones, overview.OpenZones, overview.Brands, overview.Products)
	fmt.Fprintf(a.out, "可租 %d 件，可维修 %d 件，在册机器人 %d 台（在展 %d 台）\n",
		overview.RentableProducts, overview.ServiceableProducts, overview.Units, overview.OnDisplay)
	fmt.Fprintf(a.out, "备件库存 %d 件，在修工单 %d 单，在租机器人 %d 台\n",
		overview.Parts, overview.OpenTickets, overview.OpenRentals)
	return nil
}

func (a *app) brandsCmd(args []string) error {
	fs := flag.NewFlagSet("brands", flag.ContinueOnError)
	fs.SetOutput(a.out)
	limit := fs.Int("limit", 8, "how many brands to print")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("brands: %w", errs.ErrInvalid)
	}
	rows := a.catalog.ByBrand()
	for i, row := range rows {
		if *limit > 0 && i >= *limit {
			break
		}
		fmt.Fprintf(a.out, "%s\t%s\t展位 %d\t产品 %-4d\t可租 %-4d\t起价 %s\n",
			row.BrandID, row.Name, row.Tier, row.Products, row.RentableProducts,
			model.FormatYuan(row.CheapestFen))
	}
	fmt.Fprintf(a.out, "共 %d 个品牌\n", len(rows))
	return nil
}

func (a *app) catalogCmd(args []string) error {
	fs := flag.NewFlagSet("catalog", flag.ContinueOnError)
	fs.SetOutput(a.out)
	brand := fs.String("brand", "", "narrow to one brand")
	category := fs.String("category", "", "narrow to one demo scene")
	size := fs.Int("size", catalog.DefaultPageSize, "page size")
	index := fs.Int("page", 1, "page number")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("catalog: %w", errs.ErrInvalid)
	}
	filter := catalog.Filter{BrandID: *brand, Category: model.Category(*category)}
	page, err := a.catalog.Page(filter, *size, *index)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "第 %d 页，共 %d 条，本周主推 %s\n",
		page.Index, len(page.Products), a.catalog.PromoID())
	for _, product := range page.Products {
		rent := "不可租"
		if product.Rentable() {
			rent = model.FormatYuan(product.DailyRentFen) + "/天"
		}
		fmt.Fprintf(a.out, "  %s\t%-24s\t%-10s\t%s\t%s\n",
			product.ID, product.Name, product.Category, model.FormatYuan(product.ListPriceFen), rent)
	}
	return nil
}

func (a *app) scenesCmd(args []string) error {
	fs := flag.NewFlagSet("scenes", flag.ContinueOnError)
	fs.SetOutput(a.out)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("scenes: %w", errs.ErrInvalid)
	}
	for _, row := range a.report.Scenes() {
		state := "开放"
		if !row.ZoneOpen {
			state = "改造中"
		}
		fmt.Fprintf(a.out, "%-11s\t%s(%s)\t产品 %-4d\t品牌 %-3d\t可租 %-4d\t可修 %-4d\t在展 %-2d\t起价 %s\n",
			row.Category, row.Zone, state, row.Products, row.Brands,
			row.Rentable, row.Serviceable, row.UnitsOnDisplay, row.CheapestLabel)
	}
	return nil
}

func (a *app) zonesCmd(args []string) error {
	fs := flag.NewFlagSet("zones", flag.ContinueOnError)
	fs.SetOutput(a.out)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("zones: %w", errs.ErrInvalid)
	}
	rows := a.inventory.ByZone()
	byZone := map[string]int{}
	for _, row := range rows {
		byZone[row.ZoneID] = row.Units
	}
	for _, zone := range a.store.ListZones() {
		fmt.Fprintf(a.out, "%s\t%-18s\t%4d 平方米\t%-11s\t%-10s\t%02d:00-%02d:00\t座位 %-3d\t在展 %d 台\n",
			zone.ID, zone.Name, zone.AreaSqm, zone.Category, zone.Status,
			zone.OpenHour, zone.ShutHour, zone.Seats, byZone[zone.ID])
	}
	return nil
}

func (a *app) boardCmd(args []string) error {
	fs := flag.NewFlagSet("board", flag.ContinueOnError)
	fs.SetOutput(a.out)
	date := fs.String("date", seed.DemoDate, "date, YYYY-MM-DD")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("board: %w", errs.ErrInvalid)
	}
	board, err := a.report.Day(*date)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s 演示 %d 场，报名 %d 人，空闲档期 %d 个，改造中展区 %d 个（其中挂着 %d 场）\n",
		board.Date, board.Slots, board.Booked, board.FreeHours, board.ClosedZones, board.SlotsInClosedZones)
	for _, row := range board.Rows {
		fmt.Fprintf(a.out, "  %s\t%-18s\t%-10s\t%d 场\t报名 %-4d\t空闲 %-2d\t%s\n",
			row.ZoneID, row.Name, row.Status, row.Slots, row.Booked, row.FreeHours,
			strings.Join(row.Titles, " / "))
	}
	return nil
}

func (a *app) quoteCmd(args []string) error {
	fs := flag.NewFlagSet("quote", flag.ContinueOnError)
	fs.SetOutput(a.out)
	unit := fs.String("unit", "U-0005", "unit id")
	from := fs.String("from", "2026-04-20", "first day, YYYY-MM-DD")
	to := fs.String("to", "2026-04-26", "last day, YYYY-MM-DD")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("quote: %w", errs.ErrInvalid)
	}
	quote, err := a.rental.Quote(*unit, *from, *to)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s %s 至 %s 共 %d 天（%s，折 %d%%）\n",
		quote.ProductID, quote.From, quote.To, quote.Days, quote.TierLabel, quote.TierPercent)
	fmt.Fprintf(a.out, "  日租 %s\t原租金 %s\t折扣 %s\t应付租金 %s\n",
		model.FormatYuan(quote.DailyRentFen), model.FormatYuan(quote.BaseRentFen),
		model.FormatYuan(quote.DiscountFen), model.FormatYuan(quote.RentFen))
	waived := "全额"
	if quote.DepositWaived {
		waived = "长租减半"
	}
	fmt.Fprintf(a.out, "  保障 %s\t押金 %s(%s)\t合计 %s\n",
		model.FormatYuan(quote.InsuranceFen), model.FormatYuan(quote.DepositFen), waived, quote.TotalLabel)
	return nil
}

func (a *app) workshopCmd(args []string) error {
	fs := flag.NewFlagSet("workshop", flag.ContinueOnError)
	fs.SetOutput(a.out)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("workshop: %w", errs.ErrInvalid)
	}
	board := a.repair.Board()
	fmt.Fprintf(a.out, "工单 %d 单：接车 %d，已诊断 %d，维修中 %d，已完成 %d，已报废 %d，在修 %d\n",
		board.Total, board.Received, board.Diagnosed, board.Repairing, board.Done, board.Scrapped, board.Open)
	for _, part := range a.store.ListParts() {
		fmt.Fprintf(a.out, "  %s\t%-10s\t在架 %-3d\t预留 %-3d\t可用 %-3d\t%s\n",
			part.ID, part.Name, part.OnShelf, part.Reserved, part.Available(),
			model.FormatYuan(part.PriceFen))
	}
	return nil
}

func (a *app) stockCmd(args []string) error {
	fs := flag.NewFlagSet("stock", flag.ContinueOnError)
	fs.SetOutput(a.out)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("stock: %w", errs.ErrInvalid)
	}
	for _, row := range a.inventory.Counts() {
		fmt.Fprintf(a.out, "%-11s\t%d 台\n", row.State, row.Units)
	}
	return nil
}
