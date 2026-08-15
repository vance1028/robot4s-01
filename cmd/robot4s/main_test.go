package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"robot4s/internal/errs"
)

// runCLI runs one subcommand and returns its output and error.
func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(args, &out)
	return out.String(), err
}

func TestUsageWithoutArguments(t *testing.T) {
	out, err := runCLI(t)
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "robot4s <command>") {
		t.Fatalf("the usage text is missing from %q", out)
	}
	for _, command := range []string{
		"serve", "overview", "brands", "catalog", "scenes", "zones", "board", "quote", "workshop", "stock",
	} {
		if !strings.Contains(out, command) {
			t.Errorf("the usage text does not mention %q", command)
		}
	}
}

func TestHelpFlags(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		out, err := runCLI(t, arg)
		if err != nil {
			t.Fatalf("run(%q) returned %v", arg, err)
		}
		if !strings.Contains(out, "usage: robot4s") {
			t.Fatalf("run(%q) printed %q", arg, out)
		}
	}
}

func TestVersion(t *testing.T) {
	out, err := runCLI(t, "version")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if strings.TrimSpace(out) != version {
		t.Fatalf("version = %q, want %q", strings.TrimSpace(out), version)
	}
}

func TestUnknownCommand(t *testing.T) {
	out, err := runCLI(t, "nope")
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("run returned %v, want ErrInvalid", err)
	}
	if !strings.Contains(out, "usage: robot4s") {
		t.Fatalf("an unknown command printed %q", out)
	}
}

func TestOverviewCommand(t *testing.T) {
	out, err := runCLI(t, "overview")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	for _, fragment := range []string{
		"展厅 1600 平方米", "展区 7 个（开放 5）", "品牌 73 个", "产品 1104 件",
		"在册机器人 22 台", "在展 11 台", "备件库存 40 件", "在修工单 0 单", "在租机器人 0 台",
	} {
		if !strings.Contains(out, fragment) {
			t.Errorf("the overview does not report %q: %s", fragment, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 3 {
		t.Errorf("the overview printed %d lines, want 3", lines)
	}
}

func TestBrandsCommand(t *testing.T) {
	out, err := runCLI(t, "brands")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "共 73 个品牌") {
		t.Errorf("the brand wall does not report 73 brands: %s", out)
	}
	for _, brand := range []string{"B-UNITREE", "B-UBTECH", "B-ESTUN", "B-SIASUN"} {
		if !strings.Contains(out, brand) {
			t.Errorf("the brand wall does not mention %s: %s", brand, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 9 {
		t.Errorf("the brand wall printed %d lines, want 9", lines)
	}
}

func TestBrandsCommandWithoutALimit(t *testing.T) {
	out, err := runCLI(t, "brands", "-limit", "0")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if lines := strings.Count(out, "\n"); lines != 74 {
		t.Errorf("the brand wall printed %d lines, want 74", lines)
	}
}

func TestScenesCommand(t *testing.T) {
	out, err := runCLI(t, "scenes")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	for _, fragment := range []string{
		"dance", "companion", "cooking", "care", "industrial", "education",
		"齐舞舞台区(开放)", "炒菜机器人体验区(改造中)",
	} {
		if !strings.Contains(out, fragment) {
			t.Errorf("the scene table does not report %q: %s", fragment, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 6 {
		t.Errorf("the scene table printed %d lines, want 6", lines)
	}
}

func TestZonesCommand(t *testing.T) {
	out, err := runCLI(t, "zones")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	cases := []string{
		"Z-DANCE", "齐舞舞台区", " 320 平方米",
		"Z-COOK", "炒菜机器人体验区", "renovating",
		"Z-FIX", "维修服务区",
	}
	for _, fragment := range cases {
		if !strings.Contains(out, fragment) {
			t.Errorf("the zone table does not report %q: %s", fragment, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 7 {
		t.Errorf("the zone table printed %d lines, want 7", lines)
	}
}

func TestBoardCommand(t *testing.T) {
	out, err := runCLI(t, "board")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "2026-04-18 演示 14 场，报名 380 人，空闲档期 30 个，改造中展区 2 个（其中挂着 3 场）") {
		t.Errorf("the board header is wrong: %s", out)
	}
	for _, fragment := range []string{
		"机器人齐舞", "陪伴机器狗互动", "炒菜机器人上岗", "护理机器人上岗", "编程课堂",
	} {
		if !strings.Contains(out, fragment) {
			t.Errorf("the board does not show %q: %s", fragment, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 8 {
		t.Errorf("the board printed %d lines, want 8", lines)
	}
}

func TestBoardCommandOfAQuietDay(t *testing.T) {
	out, err := runCLI(t, "board", "-date", "2026-04-19")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "演示 0 场，报名 0 人，空闲档期 41 个") {
		t.Errorf("the board header is wrong: %s", out)
	}
}

func TestBoardCommandRejectsABadDate(t *testing.T) {
	if _, err := runCLI(t, "board", "-date", "nope"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("run returned %v, want ErrInvalid", err)
	}
}

func TestCatalogCommand(t *testing.T) {
	out, err := runCLI(t, "catalog", "-brand", "B-UNITREE")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "第 1 页，共 8 条，本周主推 P-UNITREE-01") {
		t.Errorf("the catalogue header is wrong: %s", out)
	}
	for i := 1; i <= 8; i++ {
		if !strings.Contains(out, "P-UNITREE-0") {
			t.Errorf("the page does not list the brand's models: %s", out)
			break
		}
	}
	if !strings.Contains(out, "不可租") {
		t.Errorf("the page does not mark the model that cannot be rented: %s", out)
	}
	if lines := strings.Count(out, "\n"); lines != 9 {
		t.Errorf("the page printed %d lines, want 9", lines)
	}
}

func TestCatalogCommandAppendsThePromoSlot(t *testing.T) {
	out, err := runCLI(t, "catalog", "-category", "dance", "-size", "5", "-page", "1")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "第 1 页，共 6 条") {
		t.Errorf("the page should hold five dance models plus the promo slot: %s", out)
	}
	if !strings.Contains(out, "P-UNITREE-01") {
		t.Errorf("the page does not carry the promo model: %s", out)
	}
}

func TestCatalogCommandOfAPageThatDoesNotExist(t *testing.T) {
	if _, err := runCLI(t, "catalog", "-brand", "B-UNITREE", "-page", "99"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("run returned %v, want ErrNotFound", err)
	}
}

func TestQuoteCommand(t *testing.T) {
	out, err := runCLI(t, "quote")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	for _, fragment := range []string{
		"P-UNITREE-01 2026-04-20 至 2026-04-26 共 7 天（周租，折 10%）",
		"日租 199.00元", "原租金 1393.00元", "折扣 139.30元", "应付租金 1253.70元",
		"保障 105.00元", "押金 2000.00元(全额)", "合计 3358.70元",
	} {
		if !strings.Contains(out, fragment) {
			t.Errorf("the quote does not report %q: %s", fragment, out)
		}
	}
}

func TestQuoteCommandOfOneDay(t *testing.T) {
	out, err := runCLI(t, "quote", "-from", "2026-04-20", "-to", "2026-04-20")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "共 1 天（日租，折 0%）") {
		t.Errorf("the quote header is wrong: %s", out)
	}
	if !strings.Contains(out, "合计 2214.00元") {
		t.Errorf("the total is wrong: %s", out)
	}
}

func TestQuoteCommandOfAMonth(t *testing.T) {
	out, err := runCLI(t, "quote", "-from", "2026-04-20", "-to", "2026-05-19")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "共 30 天（月租，折 25%）") {
		t.Errorf("the quote header is wrong: %s", out)
	}
	if !strings.Contains(out, "押金 1000.00元(长租减半)") {
		t.Errorf("the deposit waiver is missing: %s", out)
	}
	if !strings.Contains(out, "合计 5927.50元") {
		t.Errorf("the total is wrong: %s", out)
	}
}

func TestQuoteCommandOfAnUnknownRobot(t *testing.T) {
	if _, err := runCLI(t, "quote", "-unit", "U-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("run returned %v, want ErrNotFound", err)
	}
}

func TestWorkshopCommand(t *testing.T) {
	out, err := runCLI(t, "workshop")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	if !strings.Contains(out, "工单 0 单：接车 0，已诊断 0，维修中 0，已完成 0，已报废 0，在修 0") {
		t.Errorf("the workshop header is wrong: %s", out)
	}
	for _, part := range []string{"SP-JOINT", "SP-BATTERY", "SP-LIDAR", "SP-WOK"} {
		if !strings.Contains(out, part) {
			t.Errorf("the shelf does not list %s: %s", part, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 8 {
		t.Errorf("the workshop printed %d lines, want 8", lines)
	}
}

func TestStockCommand(t *testing.T) {
	out, err := runCLI(t, "stock")
	if err != nil {
		t.Fatalf("run returned %v", err)
	}
	for _, fragment := range []string{
		"on_display \t11 台", "in_stock   \t8 台", "rented_out \t1 台",
		"in_repair  \t1 台", "retired    \t1 台",
	} {
		if !strings.Contains(out, fragment) {
			t.Errorf("the stock table does not report %q: %s", fragment, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 5 {
		t.Errorf("the stock table printed %d lines, want 5", lines)
	}
}

func TestBadFlag(t *testing.T) {
	for _, command := range []string{
		"overview", "brands", "catalog", "scenes", "zones", "board", "quote", "workshop", "stock",
	} {
		if _, err := runCLI(t, command, "-nope"); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s with an unknown flag returned %v, want ErrInvalid", command, err)
		}
	}
}

func TestExitCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, 0},
		{"invalid", errs.ErrInvalid, 2},
		{"not found", errs.ErrNotFound, 1},
		{"canceled", context.Canceled, 3},
		{"deadline", context.DeadlineExceeded, 3},
		{"upstream", errs.ErrUpstream, 4},
		{"busy", errs.ErrBusy, 4},
		{"unknown", errors.New("boom"), 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := exitCode(tc.err); got != tc.want {
				t.Fatalf("exitCode(%v) = %d, want %d", tc.err, got, tc.want)
			}
		})
	}
}

func TestNewAppLoadsTheDemoData(t *testing.T) {
	var out bytes.Buffer
	application, err := newApp(&out)
	if err != nil {
		t.Fatalf("newApp returned %v", err)
	}
	if application.store == nil || application.catalog == nil || application.report == nil {
		t.Fatal("the application graph is incomplete")
	}
	if got := len(application.store.ListBrands()); got != 73 {
		t.Fatalf("the store carries %d brands, want 73", got)
	}
	if got := application.report.Overview().ShowroomSqm; got != 1600 {
		t.Fatalf("the showroom is %d square metres, want 1600", got)
	}
}

func TestServeRejectsABadFlag(t *testing.T) {
	var out bytes.Buffer
	application, err := newApp(&out)
	if err != nil {
		t.Fatalf("newApp returned %v", err)
	}
	if err := application.serve([]string{"-nope"}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("serve returned %v, want ErrInvalid", err)
	}
}
