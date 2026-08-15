# robot4s

`robot4s` 是一家机器人 4S 店的运营后台。

这家店开在江苏建湖机器人产业园门口：1600 平方米展厅、73 个机器人品牌、1100 余件产品。
机器人齐舞、陪伴机器狗互动、炒菜机器人体验、护理机器人演示各占一个展区，
抽象的技术原理在这里变成能看、能摸的现场体验。现场不仅能看、能买，还能租、能修——
这个服务就负责把这四件事管起来。

服务只依赖 Go 标准库，数据放在进程内存里，启动时会载入一份演示数据集，
clone 下来就能直接跑。

## 四件事

| 场景 | 对应包 | 说明 |
| --- | --- | --- |
| 能看 | `internal/demo`、`internal/rehearsal` | 展厅演示排期、观众报名、开门前的彩排 |
| 能买 | `internal/catalog`、`internal/inventory` | 品牌墙与产品目录分页、在册机器人的位置与状态 |
| 能租 | `internal/rental`、`internal/pricing` | 租期计价、押金与保障、归还结算 |
| 能修 | `internal/repair` | 维修工单状态流转、备件预留与消耗、结算 |

## 演示数据

- 展厅 1600 平方米，切成 7 个展区（齐舞舞台区 320、陪伴机器狗互动区 260、
  炒菜机器人体验区 180、护理机器人演示区 240、工业协作臂区 300、教育编程区 160、
  维修服务区 140）；其中炒菜体验区与维修服务区正在改造，暂不接新演示。
- 73 个品牌、1104 件产品，覆盖六个演示场景。
- 22 台在册机器人：11 台在展、8 台在库、1 台在租、1 台在修、1 台已退役。
- 备件货架 7 种共 40 件。
- 2026-04-18 的演示时刻表 14 场、报名 380 人；改造中的炒菜体验区还挂着 3 场
  改造前排下的演示，需要前台挪期。

## 目录结构

```
cmd/robot4s              命令行入口与 HTTP 服务
internal/api             HTTP 接口
internal/catalog         品牌墙与产品目录分页
internal/demo            展厅演示排期与当日看板
internal/errs            全局哨兵错误
internal/inventory       在册机器人的位置与状态
internal/model           领域模型
internal/pricing         租期计价与归还结算
internal/rehearsal       开门前的分阶段彩排
internal/rental          租赁台账
internal/repair          维修工单与备件
internal/report          经营看板
internal/seed            演示数据集
internal/store           内存存储
```

## 构建与测试

```
go build ./...
go vet ./...
go test ./... -count=1
```

## Docker

仓库自带多阶段 `Dockerfile`：官方 Go 镜像编译，`scratch` 镜像承载静态二进制。

```
docker build -t robot4s .
docker run --rm -p 8730:8730 robot4s
docker run --rm robot4s overview
```

`verify` 阶段在编译镜像里跑 `go vet` 与 `go test`：

```
docker build --target verify -t robot4s-verify .
```

## 命令行

```
go run ./cmd/robot4s <command> [flags]
```

| 命令 | 作用 |
| --- | --- |
| `serve` | 启动 HTTP 服务，默认监听 `127.0.0.1:8730` |
| `overview` | 打印门店总览 |
| `brands` | 打印品牌墙 |
| `catalog` | 打印目录的一页 |
| `scenes` | 打印六个演示场景 |
| `zones` | 打印展区与在展机器人 |
| `board` | 打印某一天的演示时刻表 |
| `quote` | 打印一台机器人的租赁报价 |
| `workshop` | 打印维修看板与备件货架 |
| `stock` | 按状态打印在册机器人 |
| `version` | 打印版本 |

常用参数：

```
go run ./cmd/robot4s catalog -category dance -size 5 -page 1
go run ./cmd/robot4s catalog -brand B-UNITREE
go run ./cmd/robot4s board -date 2026-04-18
go run ./cmd/robot4s quote -unit U-0005 -from 2026-04-20 -to 2026-05-19
```

退出码：`0` 成功，`2` 请求非法，`3` 上下文取消或超时，`4` 上游不可用或服务繁忙，`1` 其他错误。

## HTTP 接口

```
GET    /healthz
GET    /api/brands
GET    /api/brands/rows
GET    /api/products?brand_id=&category=&q=&rentable=1&max_price_fen=
GET    /api/products/pages?size=20&page=1
GET    /api/products/{id}
GET    /api/products/{id}/availability
GET    /api/zones
GET    /api/units?state=&zone_id=&product_id=
POST   /api/units/{id}/display
POST   /api/units/{id}/stock
GET    /api/demo/board?date=2026-04-18
GET    /api/demo/slots?date=&zone_id=&product_id=
POST   /api/demo/slots
POST   /api/demo/slots/{id}/signup
DELETE /api/demo/slots/{id}
POST   /api/demo/rehearse
POST   /api/rentals/quote
POST   /api/rentals
GET    /api/rentals?unit_id=
POST   /api/rentals/{id}/return
GET    /api/parts
GET    /api/tickets?unit_id=
POST   /api/tickets
POST   /api/tickets/{id}/move
POST   /api/tickets/{id}/finish
GET    /api/tickets/{id}/bill
GET    /api/report/overview
GET    /api/report/scenes
GET    /api/report/day?date=2026-04-18
GET    /api/report/money
GET    /api/report/workshop
```

示例：

```
go run ./cmd/robot4s serve &
curl -s localhost:8730/api/report/overview
curl -s 'localhost:8730/api/demo/board?date=2026-04-18'
curl -s -X POST localhost:8730/api/rentals/quote \
  -H 'content-type: application/json' \
  -d '{"unit_id":"U-0005","from":"2026-04-20","to":"2026-05-19"}'
```

## 目录分页里的主推位

展厅终端一页一页翻目录，每页末尾都挂着本周主推的那台机器人，
这样不管翻到哪一页，客人都能看到主推。若主推机型本身就在这一页的正文里，
这一页就不再重复挂它。每页各自持有自己的清单：翻页既不会改动目录本身，
也不会改动别的页。

## 租期计价

租期按整天算，首尾两天都算在内：4 月 20 日到 4 月 20 日是 1 天，到 4 月 22 日是 3 天。

| 租期 | 折扣 |
| --- | --- |
| 30 天及以上 | 25% |
| 14 天及以上 | 15% |
| 7 天及以上 | 10% |
| 3 天及以上 | 5% |
| 更短 | 无 |

档位阈值算达到（`>=`）。折扣只作用在租金上，损坏保障按天全额收取。
租期满 30 天押金减半。合计 = 应付租金 + 保障 + 押金。
