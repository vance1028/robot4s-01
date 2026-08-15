// Package seed loads the demo data set so the HTTP API and the CLI are usable
// without an external database.
//
// The data set is the store itself: 73 brands, 1104 products across the six demo
// scenes, a 1600 square metre showroom split into seven zones, the robots that
// stand in them, and the spare parts shelf of the workshop.
package seed

import (
	"fmt"

	"robot4s/internal/model"
	"robot4s/internal/store"
)

// Store facts the whole service reports.
const (
	// Brands is how many robot makers the store carries.
	Brands = 73
	// Products is how many models are in the catalogue.
	Products = 1104
	// ShowroomSqm is the floor area of the showroom in square metres.
	ShowroomSqm = 1600
	// PromoProductID is the model the store pushes this week.
	PromoProductID = "P-UNITREE-01"
)

// namedBrand is one of the front row brands of the store.
type namedBrand struct {
	id      string
	name    string
	country string
	note    string
}

// namedBrands returns the front row brands, the ones with their own wall.
func namedBrands() []namedBrand {
	return []namedBrand{
		{"B-UNITREE", "宇树科技", "中国", "机器狗齐舞的常客"},
		{"B-UBTECH", "优必选", "中国", "人形机器人与教育套件"},
		{"B-ESTUN", "埃斯顿", "中国", "产业园里的协作臂"},
		{"B-SIASUN", "新松", "中国", "工业机器人老牌"},
		{"B-JAKA", "节卡", "中国", "轻量协作臂"},
		{"B-ROKAE", "珞石", "中国", "柔性装配"},
		{"B-ORION", "猎户星空", "中国", "炒菜与讲解机器人"},
		{"B-KEENON", "擎朗智能", "中国", "配送与护理"},
	}
}

// namedProduct is one of the models the showroom demonstrates by name.
type namedProduct struct {
	id           string
	brandID      string
	name         string
	category     model.Category
	listFen      int
	dailyRentFen int
	depositFen   int
	insuranceFen int
	warranty     int
	serviceable  bool
}

// namedProducts returns the models the demo scenes are built around.
//
// Eight of them per front row brand, sixty four in total; the rest of the
// catalogue is generated so the whole thing adds up to 1104 models.
func namedProducts() []namedProduct {
	return []namedProduct{
		{"P-UNITREE-01", "B-UNITREE", "宇树 Go2 陪伴机器狗", model.CategoryCompanion, 998_000, 19_900, 200_000, 1_500, 12, true},
		{"P-UNITREE-02", "B-UNITREE", "宇树 B2 巡检机器狗", model.CategoryCompanion, 4_980_000, 68_000, 800_000, 4_000, 12, true},
		{"P-UNITREE-03", "B-UNITREE", "宇树 H1 齐舞人形", model.CategoryDance, 9_980_000, 128_000, 1_500_000, 8_000, 24, true},
		{"P-UNITREE-04", "B-UNITREE", "宇树 G1 舞台版", model.CategoryDance, 5_980_000, 88_000, 900_000, 5_000, 24, true},
		{"P-UNITREE-05", "B-UNITREE", "宇树 A2 教学机器狗", model.CategoryEducation, 458_000, 9_900, 90_000, 800, 12, true},
		{"P-UNITREE-06", "B-UNITREE", "宇树 Z1 桌面机械臂", model.CategoryIndustrial, 688_000, 0, 0, 0, 12, true},
		{"P-UNITREE-07", "B-UNITREE", "宇树护理辅助支架", model.CategoryCare, 328_000, 6_900, 60_000, 600, 12, true},
		{"P-UNITREE-08", "B-UNITREE", "宇树炒锅联动模组", model.CategoryCooking, 268_000, 5_900, 50_000, 500, 6, false},

		{"P-UBTECH-01", "B-UBTECH", "优必选 Walker 讲解人形", model.CategoryDance, 12_800_000, 168_000, 2_000_000, 10_000, 24, true},
		{"P-UBTECH-02", "B-UBTECH", "优必选 Yanshee 编程人形", model.CategoryEducation, 158_000, 3_900, 30_000, 300, 12, true},
		{"P-UBTECH-03", "B-UBTECH", "优必选 Alpha 齐舞机", model.CategoryDance, 98_000, 2_900, 20_000, 200, 12, true},
		{"P-UBTECH-04", "B-UBTECH", "优必选陪伴机器猫", model.CategoryCompanion, 68_000, 1_900, 15_000, 150, 12, true},
		{"P-UBTECH-05", "B-UBTECH", "优必选护理转移机", model.CategoryCare, 1_580_000, 29_900, 300_000, 2_000, 24, true},
		{"P-UBTECH-06", "B-UBTECH", "优必选课堂机械臂", model.CategoryEducation, 88_000, 2_400, 18_000, 180, 12, true},
		{"P-UBTECH-07", "B-UBTECH", "优必选中式炒菜臂", model.CategoryCooking, 998_000, 19_900, 200_000, 1_500, 12, true},
		{"P-UBTECH-08", "B-UBTECH", "优必选装配协作臂", model.CategoryIndustrial, 1_980_000, 0, 0, 0, 24, true},

		{"P-ESTUN-01", "B-ESTUN", "埃斯顿 ER6 协作臂", model.CategoryIndustrial, 2_480_000, 39_900, 400_000, 2_500, 24, true},
		{"P-ESTUN-02", "B-ESTUN", "埃斯顿 ER3 桌面臂", model.CategoryIndustrial, 1_280_000, 22_900, 220_000, 1_600, 24, true},
		{"P-ESTUN-03", "B-ESTUN", "埃斯顿教学工作站", model.CategoryEducation, 398_000, 8_900, 80_000, 700, 12, true},
		{"P-ESTUN-04", "B-ESTUN", "埃斯顿炒菜工位", model.CategoryCooking, 888_000, 17_900, 180_000, 1_300, 12, true},
		{"P-ESTUN-05", "B-ESTUN", "埃斯顿护理送餐臂", model.CategoryCare, 768_000, 15_900, 160_000, 1_200, 12, true},
		{"P-ESTUN-06", "B-ESTUN", "埃斯顿舞台联动臂", model.CategoryDance, 1_680_000, 28_900, 280_000, 2_000, 24, true},
		{"P-ESTUN-07", "B-ESTUN", "埃斯顿陪伴导览车", model.CategoryCompanion, 288_000, 6_400, 55_000, 500, 12, true},
		{"P-ESTUN-08", "B-ESTUN", "埃斯顿重载搬运臂", model.CategoryIndustrial, 4_680_000, 0, 0, 0, 24, true},

		{"P-SIASUN-01", "B-SIASUN", "新松 SCR5 协作臂", model.CategoryIndustrial, 2_180_000, 35_900, 360_000, 2_300, 24, true},
		{"P-SIASUN-02", "B-SIASUN", "新松移动复合机器人", model.CategoryIndustrial, 5_880_000, 0, 0, 0, 24, true},
		{"P-SIASUN-03", "B-SIASUN", "新松护理机器人", model.CategoryCare, 1_880_000, 32_900, 330_000, 2_200, 24, true},
		{"P-SIASUN-04", "B-SIASUN", "新松炒菜机器人", model.CategoryCooking, 1_180_000, 21_900, 210_000, 1_500, 12, true},
		{"P-SIASUN-05", "B-SIASUN", "新松教学套件", model.CategoryEducation, 268_000, 5_900, 50_000, 500, 12, true},
		{"P-SIASUN-06", "B-SIASUN", "新松舞台机械组", model.CategoryDance, 2_680_000, 42_900, 430_000, 2_800, 24, true},
		{"P-SIASUN-07", "B-SIASUN", "新松陪伴导诊机", model.CategoryCompanion, 398_000, 8_400, 75_000, 700, 12, true},
		{"P-SIASUN-08", "B-SIASUN", "新松洁净搬运臂", model.CategoryIndustrial, 3_880_000, 0, 0, 0, 24, false},

		{"P-JAKA-01", "B-JAKA", "节卡 Zu7 协作臂", model.CategoryIndustrial, 1_880_000, 31_900, 320_000, 2_100, 24, true},
		{"P-JAKA-02", "B-JAKA", "节卡 MiniCobo 桌面臂", model.CategoryEducation, 198_000, 4_900, 40_000, 400, 12, true},
		{"P-JAKA-03", "B-JAKA", "节卡炒菜工作站", model.CategoryCooking, 798_000, 16_900, 170_000, 1_200, 12, true},
		{"P-JAKA-04", "B-JAKA", "节卡护理助行臂", model.CategoryCare, 698_000, 14_900, 150_000, 1_100, 12, true},
		{"P-JAKA-05", "B-JAKA", "节卡舞台打光臂", model.CategoryDance, 1_180_000, 21_900, 210_000, 1_500, 24, true},
		{"P-JAKA-06", "B-JAKA", "节卡陪伴讲解机", model.CategoryCompanion, 258_000, 5_400, 48_000, 450, 12, true},
		{"P-JAKA-07", "B-JAKA", "节卡装配协作单元", model.CategoryIndustrial, 2_880_000, 0, 0, 0, 24, true},
		{"P-JAKA-08", "B-JAKA", "节卡编程教具", model.CategoryEducation, 128_000, 3_400, 26_000, 260, 12, true},

		{"P-ROKAE-01", "B-ROKAE", "珞石 xMate 柔性臂", model.CategoryIndustrial, 2_580_000, 41_900, 420_000, 2_700, 24, true},
		{"P-ROKAE-02", "B-ROKAE", "珞石装配工作站", model.CategoryIndustrial, 3_280_000, 0, 0, 0, 24, true},
		{"P-ROKAE-03", "B-ROKAE", "珞石护理按摩臂", model.CategoryCare, 888_000, 17_900, 180_000, 1_300, 12, true},
		{"P-ROKAE-04", "B-ROKAE", "珞石炒菜柔性臂", model.CategoryCooking, 968_000, 19_400, 195_000, 1_400, 12, true},
		{"P-ROKAE-05", "B-ROKAE", "珞石教学柔性臂", model.CategoryEducation, 328_000, 7_400, 65_000, 600, 12, true},
		{"P-ROKAE-06", "B-ROKAE", "珞石舞台随动臂", model.CategoryDance, 1_480_000, 25_900, 260_000, 1_800, 24, true},
		{"P-ROKAE-07", "B-ROKAE", "珞石陪伴互动臂", model.CategoryCompanion, 368_000, 7_900, 70_000, 650, 12, true},
		{"P-ROKAE-08", "B-ROKAE", "珞石打磨协作臂", model.CategoryIndustrial, 2_180_000, 0, 0, 0, 24, false},

		{"P-ORION-01", "B-ORION", "猎户星空智炒大师", model.CategoryCooking, 1_680_000, 28_900, 290_000, 2_000, 24, true},
		{"P-ORION-02", "B-ORION", "猎户星空讲解机器人", model.CategoryCompanion, 598_000, 12_900, 130_000, 1_000, 12, true},
		{"P-ORION-03", "B-ORION", "猎户星空豹小秘", model.CategoryCompanion, 498_000, 10_900, 110_000, 900, 12, true},
		{"P-ORION-04", "B-ORION", "猎户星空炒菜副手", model.CategoryCooking, 888_000, 17_900, 180_000, 1_300, 12, true},
		{"P-ORION-05", "B-ORION", "猎户星空护理陪聊机", model.CategoryCare, 568_000, 12_400, 125_000, 950, 12, true},
		{"P-ORION-06", "B-ORION", "猎户星空舞台主持机", model.CategoryDance, 768_000, 15_900, 160_000, 1_200, 12, true},
		{"P-ORION-07", "B-ORION", "猎户星空编程课堂机", model.CategoryEducation, 218_000, 5_400, 45_000, 450, 12, true},
		{"P-ORION-08", "B-ORION", "猎户星空后厨联动柜", model.CategoryCooking, 428_000, 0, 0, 0, 12, false},

		{"P-KEENON-01", "B-KEENON", "擎朗护理配送机", model.CategoryCare, 758_000, 15_400, 155_000, 1_150, 12, true},
		{"P-KEENON-02", "B-KEENON", "擎朗餐厅送餐机", model.CategoryCooking, 458_000, 9_900, 95_000, 800, 12, true},
		{"P-KEENON-03", "B-KEENON", "擎朗陪伴迎宾机", model.CategoryCompanion, 358_000, 7_900, 72_000, 650, 12, true},
		{"P-KEENON-04", "B-KEENON", "擎朗病房巡视机", model.CategoryCare, 968_000, 19_400, 195_000, 1_400, 24, true},
		{"P-KEENON-05", "B-KEENON", "擎朗舞台引导机", model.CategoryDance, 528_000, 11_400, 115_000, 900, 12, true},
		{"P-KEENON-06", "B-KEENON", "擎朗教学导览机", model.CategoryEducation, 248_000, 5_900, 50_000, 500, 12, true},
		{"P-KEENON-07", "B-KEENON", "擎朗车间物流机", model.CategoryIndustrial, 1_280_000, 22_900, 225_000, 1_600, 24, true},
		{"P-KEENON-08", "B-KEENON", "擎朗清洁协作机", model.CategoryIndustrial, 688_000, 0, 0, 0, 12, false},
	}
}

// Zones returns the seven zones the 1600 square metre showroom is split into.
//
// The wok station is being rebuilt this week, so it takes no new demos even
// though the demonstrations that were put on the timetable earlier are still
// there.
func Zones() []model.Zone {
	return []model.Zone{
		{
			ID: "Z-DANCE", Name: "齐舞舞台区", AreaSqm: 320, Category: model.CategoryDance,
			Status: model.ZoneOpen, OpenHour: 9, ShutHour: 18, Seats: 80,
		},
		{
			ID: "Z-DOG", Name: "陪伴机器狗互动区", AreaSqm: 260, Category: model.CategoryCompanion,
			Status: model.ZoneOpen, OpenHour: 9, ShutHour: 18, Seats: 40,
		},
		{
			ID: "Z-COOK", Name: "炒菜机器人体验区", AreaSqm: 180, Category: model.CategoryCooking,
			Status: model.ZoneRenovating, OpenHour: 10, ShutHour: 17, Seats: 24,
		},
		{
			ID: "Z-CARE", Name: "护理机器人演示区", AreaSqm: 240, Category: model.CategoryCare,
			Status: model.ZoneOpen, OpenHour: 10, ShutHour: 17, Seats: 30,
		},
		{
			ID: "Z-ARM", Name: "工业协作臂区", AreaSqm: 300, Category: model.CategoryIndustrial,
			Status: model.ZoneOpen, OpenHour: 9, ShutHour: 17, Seats: 20,
		},
		{
			ID: "Z-EDU", Name: "教育编程区", AreaSqm: 160, Category: model.CategoryEducation,
			Status: model.ZoneOpen, OpenHour: 10, ShutHour: 18, Seats: 36,
		},
		{
			ID: "Z-FIX", Name: "维修服务区", AreaSqm: 140, Category: model.CategoryIndustrial,
			Status: model.ZoneRenovating, OpenHour: 9, ShutHour: 18, Seats: 12,
		},
	}
}

// Parts returns the spare parts shelf of the workshop.
func Parts() []model.Part {
	return []model.Part{
		{ID: "SP-JOINT", Name: "关节模组", PriceFen: 128_000, OnShelf: 6},
		{ID: "SP-BATTERY", Name: "动力电池", PriceFen: 68_000, OnShelf: 8},
		{ID: "SP-LIDAR", Name: "激光雷达", PriceFen: 98_000, OnShelf: 4},
		{ID: "SP-BELT", Name: "同步带", PriceFen: 12_000, OnShelf: 12},
		{ID: "SP-GRIPPER", Name: "夹爪总成", PriceFen: 45_000, OnShelf: 5},
		{ID: "SP-BOARD", Name: "主控板", PriceFen: 158_000, OnShelf: 3},
		{ID: "SP-WOK", Name: "炒锅内胆", PriceFen: 22_000, OnShelf: 2},
	}
}

// Brands returns every brand the store carries: the front row ones plus the
// generated rest, 73 in total.
func BrandList() []model.Brand {
	named := namedBrands()
	out := make([]model.Brand, 0, Brands)
	for i, brand := range named {
		out = append(out, model.Brand{
			ID: brand.id, Name: brand.name, Country: brand.country, Tier: 1 + i/4, Note: brand.note,
		})
	}
	for i := len(named) + 1; i <= Brands; i++ {
		out = append(out, model.Brand{
			ID:      fmt.Sprintf("B-%04d", i),
			Name:    fmt.Sprintf("产业园品牌 %02d 号", i),
			Country: "中国",
			Tier:    3 + i%3,
		})
	}
	return out
}

// ProductList returns the whole catalogue: the named models plus the generated
// rest, 1104 in total.
func ProductList() []model.Product {
	named := namedProducts()
	out := make([]model.Product, 0, Products)
	for _, product := range named {
		out = append(out, model.Product{
			ID:                 product.id,
			BrandID:            product.brandID,
			Name:               product.name,
			Category:           product.category,
			ListPriceFen:       product.listFen,
			DailyRentFen:       product.dailyRentFen,
			DepositFen:         product.depositFen,
			InsurancePerDayFen: product.insuranceFen,
			WarrantyMonths:     product.warranty,
			Serviceable:        product.serviceable,
		})
	}

	categories := model.Categories()
	generatedBrands := Brands - len(namedBrands())
	perBrand := (Products - len(named)) / generatedBrands
	for i := len(namedBrands()) + 1; i <= Brands; i++ {
		brandID := fmt.Sprintf("B-%04d", i)
		for j := 1; j <= perBrand; j++ {
			category := categories[(i+j)%len(categories)]
			list := 80_000 + (i*7+j*13)%400*1_000
			rent := 0
			deposit := 0
			insurance := 0
			if j%4 != 0 {
				rent = list / 50
				deposit = list / 5
				insurance = list / 500
			}
			out = append(out, model.Product{
				ID:                 fmt.Sprintf("P-%04d-%02d", i, j),
				BrandID:            brandID,
				Name:               fmt.Sprintf("产业园机型 %04d-%02d", i, j),
				Category:           category,
				ListPriceFen:       list,
				DailyRentFen:       rent,
				DepositFen:         deposit,
				InsurancePerDayFen: insurance,
				WarrantyMonths:     12,
				Serviceable:        j%5 != 0,
			})
		}
	}
	return out
}

// unitRow is one seeded physical robot.
type unitRow struct {
	id        string
	productID string
	serial    string
	state     model.UnitState
	zoneID    string
}

// unitRows returns the robots that are on the books.
func unitRows() []unitRow {
	return []unitRow{
		{"U-0001", "P-UNITREE-03", "SN-DANCE-001", model.UnitOnDisplay, "Z-DANCE"},
		{"U-0002", "P-UNITREE-04", "SN-DANCE-002", model.UnitOnDisplay, "Z-DANCE"},
		{"U-0003", "P-UBTECH-03", "SN-DANCE-003", model.UnitOnDisplay, "Z-DANCE"},
		{"U-0004", "P-UNITREE-01", "SN-DOG-001", model.UnitOnDisplay, "Z-DOG"},
		{"U-0005", "P-UNITREE-01", "SN-DOG-002", model.UnitInStock, ""},
		{"U-0006", "P-UNITREE-02", "SN-DOG-003", model.UnitOnDisplay, "Z-DOG"},
		{"U-0007", "P-UBTECH-04", "SN-DOG-004", model.UnitInStock, ""},
		{"U-0008", "P-ORION-01", "SN-COOK-001", model.UnitInStock, ""},
		{"U-0009", "P-SIASUN-04", "SN-COOK-002", model.UnitInStock, ""},
		{"U-0010", "P-UBTECH-07", "SN-COOK-003", model.UnitInRepair, ""},
		{"U-0011", "P-SIASUN-03", "SN-CARE-001", model.UnitOnDisplay, "Z-CARE"},
		{"U-0012", "P-UBTECH-05", "SN-CARE-002", model.UnitOnDisplay, "Z-CARE"},
		{"U-0013", "P-KEENON-01", "SN-CARE-003", model.UnitInStock, ""},
		{"U-0014", "P-ESTUN-01", "SN-ARM-001", model.UnitOnDisplay, "Z-ARM"},
		{"U-0015", "P-JAKA-01", "SN-ARM-002", model.UnitOnDisplay, "Z-ARM"},
		{"U-0016", "P-ROKAE-01", "SN-ARM-003", model.UnitInStock, ""},
		{"U-0017", "P-SIASUN-01", "SN-ARM-004", model.UnitRentedOut, ""},
		{"U-0018", "P-UBTECH-02", "SN-EDU-001", model.UnitOnDisplay, "Z-EDU"},
		{"U-0019", "P-JAKA-02", "SN-EDU-002", model.UnitOnDisplay, "Z-EDU"},
		{"U-0020", "P-ORION-07", "SN-EDU-003", model.UnitInStock, ""},
		{"U-0021", "P-UNITREE-05", "SN-EDU-004", model.UnitInStock, ""},
		{"U-0022", "P-ESTUN-08", "SN-ARM-005", model.UnitRetired, ""},
	}
}

// DemoDate is the day the seeded timetable covers.
const DemoDate = "2026-04-18"

// slotRow is one seeded demonstration.
type slotRow struct {
	zoneID    string
	productID string
	hour      int
	title     string
	booked    int
}

// slotRows returns the seeded timetable of DemoDate.
//
// The wok station carries three demonstrations that were put on the timetable
// before it went into renovation; they are still on the board so the desk can
// move them.
func slotRows() []slotRow {
	return []slotRow{
		{"Z-DANCE", "P-UNITREE-03", 10, "机器人齐舞", 64},
		{"Z-DANCE", "P-UNITREE-04", 14, "齐舞返场", 48},
		{"Z-DANCE", "P-UBTECH-01", 16, "人形讲解", 30},
		{"Z-DOG", "P-UNITREE-01", 10, "陪伴机器狗互动", 36},
		{"Z-DOG", "P-UNITREE-02", 15, "巡检机器狗演示", 22},
		{"Z-CARE", "P-SIASUN-03", 11, "护理机器人上岗", 28},
		{"Z-CARE", "P-KEENON-04", 15, "病房巡视演示", 18},
		{"Z-ARM", "P-ESTUN-01", 9, "协作臂装配", 16},
		{"Z-ARM", "P-JAKA-01", 13, "柔性抓取", 12},
		{"Z-EDU", "P-UBTECH-02", 10, "编程课堂", 30},
		{"Z-EDU", "P-JAKA-02", 16, "桌面臂体验", 24},
		{"Z-COOK", "P-ORION-01", 11, "智炒大师演示", 20},
		{"Z-COOK", "P-SIASUN-04", 13, "炒菜机器人上岗", 18},
		{"Z-COOK", "P-UBTECH-07", 15, "中式炒菜臂", 14},
	}
}

// Load writes the demo data set into the store.
func Load(st *store.Store) error {
	for _, brand := range BrandList() {
		if err := st.PutBrand(brand); err != nil {
			return fmt.Errorf("seed brand %s: %w", brand.ID, err)
		}
	}
	for _, product := range ProductList() {
		if err := st.PutProduct(product); err != nil {
			return fmt.Errorf("seed product %s: %w", product.ID, err)
		}
	}
	for _, zone := range Zones() {
		if err := st.PutZone(zone); err != nil {
			return fmt.Errorf("seed zone %s: %w", zone.ID, err)
		}
	}
	for _, row := range unitRows() {
		if err := st.PutUnit(&model.Unit{
			ID:        row.id,
			ProductID: row.productID,
			Serial:    row.serial,
			State:     row.state,
			ZoneID:    row.zoneID,
		}); err != nil {
			return fmt.Errorf("seed unit %s: %w", row.id, err)
		}
	}
	for _, part := range Parts() {
		if err := st.PutPart(part); err != nil {
			return fmt.Errorf("seed part %s: %w", part.ID, err)
		}
	}
	for _, row := range slotRows() {
		if err := st.PutSlot(&model.DemoSlot{
			ID:        fmt.Sprintf("%s-%s-%02d", row.zoneID, DemoDate, row.hour),
			ZoneID:    row.zoneID,
			ProductID: row.productID,
			Date:      DemoDate,
			StartHour: row.hour,
			Title:     row.title,
			Booked:    row.booked,
		}); err != nil {
			return fmt.Errorf("seed demo slot %s %02d: %w", row.zoneID, row.hour, err)
		}
	}
	return nil
}
