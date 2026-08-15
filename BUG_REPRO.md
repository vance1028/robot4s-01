# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

展厅终端翻目录时，有些机型莫名消失、主推机型又到处冒出来，帮我修一下。

终端一页一页翻目录，每页末尾挂一个本周主推位（这周是 P-UNITREE-01 宇树 Go2 陪伴机器狗）。现在的表现：

1. GET /api/products?category=dance 不分页时结果是对的：183 条齐舞机型，按机型号从小到大排好；
2. 但 GET /api/products/pages?category=dance&size=5 就不对了。第 1 页的 6 条（5 条正文 + 主推位）看着正常；
3. 第 2 页的第一条却是 P-UNITREE-01——那是主推机型，而且它是 companion 机型，压根不该出现在 dance 的筛选正文里；
4. 本该排在第 2 页第一条的那台齐舞机型直接不见了，整个分页遍历下来会漏掉一批机型；
5. 主推机型则会重复出现很多次，几乎每一页的开头和末尾都是它；
6. 单独取某一页（?page=2）和一次取全部页，第 2 页的内容不一样；
7. 只有一页的时候完全正常，比如 ?brand_id=B-UBTECH（8 条）一页装得下，内容和顺序都对；
8. 命令行也能看出来：robot4s catalog -category dance -size 5 -page 2 打印的第一条就是 P-UNITREE-01。

复现：GET /api/products/pages?category=dance&size=5，把每一页的正文（去掉末尾主推位）按顺序接起来，跟 GET /api/products?category=dance 的结果逐条对比。

期望行为：
- 把各页正文按顺序接起来，必须正好等于不分页的筛选结果，一条不漏、一条不重；
- 每页正文里只能出现符合筛选条件的机型；
- 主推位挂在每页末尾，页内条数是正文条数加一；若主推机型本身就在这一页正文里，这一页就不再重复挂它，此时 promo_id 为空、页内条数等于正文条数；
- 单独取第 N 页和一次取全部页，第 N 页的内容必须一致；
- 翻页不能改动目录本身：翻完页之后再查一次筛选结果，内容要和翻页前一样；
- 满页的正文条数等于 size，最后一页装剩下的；页数、页码、promo_id 这些既有口径不变。

仓库里已有覆盖这个行为的测试。修完请保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：vance1028/robot4s-01
- 仓库地址：https://github.com/vance1028/robot4s-01.git
- parent SHA：2241447e738b0c37992fdc11969aa6af60381021

## 复现步骤

```bash
git clone -- https://github.com/vance1028/robot4s-01.git bug-repro
cd bug-repro
git checkout --detach 2241447e738b0c37992fdc11969aa6af60381021
go test ./internal/catalog/ -run TestPageIntegrity -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/catalog/ -run TestPageIntegrity -count=1 -v
=== RUN   TestPageIntegrityBodyHoldsTheMatchesInOrder
    page_behavior_test.go:37: page 2 position 0 holds P-UNITREE-01, want P-0010-14
    page_behavior_test.go:37: page 3 position 0 holds P-UNITREE-01, want P-0012-12
    page_behavior_test.go:37: page 4 position 0 holds P-UNITREE-01, want P-0014-16
    page_behavior_test.go:37: page 5 position 0 holds P-UNITREE-01, want P-0016-08
    page_behavior_test.go:37: page 6 position 0 holds P-UNITREE-01, want P-0018-06
    page_behavior_test.go:37: page 7 position 0 holds P-UNITREE-01, want P-0020-10
    page_behavior_test.go:37: page 8 position 0 holds P-UNITREE-01, want P-0022-02
    page_behavior_test.go:37: page 9 position 0 holds P-UNITREE-01, want P-0023-13
    page_behavior_test.go:37: page 10 position 0 holds P-UNITREE-01, want P-0026-04
    page_behavior_test.go:37: page 11 position 0 holds P-UNITREE-01, want P-0027-15
    page_behavior_test.go:37: page 12 position 0 holds P-UNITREE-01, want P-0029-07
    page_behavior_test.go:37: page 13 position 0 holds P-UNITREE-01, want P-0031-11
    page_behavior_test.go:37: page 14 position 0 holds P-UNITREE-01, want P-0033-09
    page_behavior_test.go:37: page 15 position 0 holds P-UNITREE-01, want P-0035-01
    page_behavior_test.go:37: page 16 position 0 holds P-UNITREE-01, want P-0037-05
    page_behavior_test.go:37: page 17 position 0 holds P-UNITREE-01, want P-0039-03
    page_behavior_test.go:37: page 18 position 0 holds P-UNITREE-01, want P-0040-14
    page_behavior_test.go:37: page 19 position 0 holds P-UNITREE-01, want P-0042-12
    page_behavior_test.go:37: page 20 position 0 holds P-UNITREE-01, want P-0044-16
    page_behavior_test.go:37: page 21 position 0 holds P-UNITREE-01, want P-0046-08
    page_behavior_test.go:37: page 22 position 0 holds P-UNITREE-01, want P-0048-06
    page_behavior_test.go:37: page 23 position 0 holds P-UNITREE-01, want P-0050-10
    page_behavior_test.go:37: page 24 position 0 holds P-UNITREE-01, want P-0052-02
    page_behavior_test.go:37: page 25 position 0 holds P-UNITREE-01, want P-0053-13
    page_behavior_test.go:37: page 26 position 0 holds P-UNITREE-01, want P-0056-04
    page_behavior_test.go:37: page 27 position 0 holds P-UNITREE-01, want P-0057-15
    page_behavior_test.go:37: page 28 position 0 holds P-UNITREE-01, want P-0059-07
    page_behavior_test.go:37: page 29 position 0 holds P-UNITREE-01, want P-0061-11
    page_behavior_test.go:37: page 30 position 0 holds P-UNITREE-01, want P-0063-09
    page_behavior_test.go:37: page 31 position 0 holds P-UNITREE-01, want P-0065-01
    page_behavior_test.go:37: page 32 position 0 holds P-UNITREE-01, want P-0067-05
    page_behavior_test.go:37: page 33 position 0 holds P-UNITREE-01, want P-0069-03
    page_behavior_test.go:37: page 34 position 0 holds P-UNITREE-01, want P-0070-14
    page_behavior_test.go:37: page 35 position 0 holds P-UNITREE-01, want P-0072-12
    page_behavior_test.go:37: page 36 position 0 holds P-UNITREE-01, want P-KEENON-05
    page_behavior_test.go:37: page 37 position 0 holds P-UNITREE-01, want P-UBTECH-03
--- FAIL: TestPageIntegrityBodyHoldsTheMatchesInOrder (0.00s)
=== RUN   TestPageIntegrityBodyOnlyHoldsMatchingProducts
    page_behavior_test.go:57: size 1: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 4 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 5 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 6 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 7 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 8 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 9 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 10 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 11 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 12 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 13 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 14 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 15 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 16 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 17 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 18 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 19 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 20 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 21 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 22 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 23 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 24 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 25 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 26 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 27 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 28 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 29 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 30 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 31 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 32 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 33 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 34 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 35 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 36 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 37 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 38 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 39 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 40 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 41 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 42 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 43 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 44 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 45 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 46 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 47 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 48 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 49 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 50 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 51 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 52 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 53 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 54 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 55 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 56 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 57 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 58 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 59 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 60 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 61 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 62 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 63 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 64 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 65 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 66 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 67 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 68 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 69 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 70 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 71 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 72 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 73 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 74 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 75 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 76 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 77 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 78 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 79 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 80 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 81 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 82 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 83 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 84 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 85 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 86 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 87 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 88 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 89 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 90 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 91 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 92 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 93 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 94 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 95 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 96 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 97 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 98 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 99 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 100 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 101 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 102 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 103 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 104 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 105 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 106 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 107 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 108 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 109 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 110 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 111 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 112 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 113 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 114 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 115 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 116 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 117 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 118 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 119 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 120 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 121 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 122 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 123 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 124 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 125 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 126 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 127 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 128 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 129 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 130 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 131 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 132 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 133 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 134 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 135 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 136 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 137 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 138 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 139 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 140 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 141 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 142 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 143 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 144 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 145 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 146 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 147 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 148 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 149 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 150 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 151 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 152 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 153 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 154 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 155 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 156 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 157 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 158 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 159 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 160 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 161 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 162 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 163 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 164 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 165 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 166 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 167 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 168 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 169 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 170 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 171 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 172 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 173 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 174 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 175 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 176 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 177 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 178 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 179 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 180 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 181 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 182 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 183 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 4 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 5 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 6 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 7 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 8 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 9 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 10 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 11 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 12 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 13 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 14 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 15 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 16 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 17 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 18 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 19 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 20 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 21 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 22 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 23 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 24 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 25 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 26 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 27 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 28 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 29 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 30 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 31 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 32 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 33 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 34 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 35 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 36 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 37 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 4 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 5 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 6 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 7 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 8 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 9 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 10 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 50: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 50: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 50: page 4 position 0 holds P-UNITREE-01, which is a companion model
--- FAIL: TestPageIntegrityBodyOnlyHoldsMatchingProducts (0.01s)
=== RUN   TestPageIntegrityNoProductIsLostOrRepeated
    page_behavior_test.go:90: size 1: P-0073-11 is on no page
    page_behavior_test.go:90: size 1: P-0032-04 is on no page
    page_behavior_test.go:90: size 1: P-0032-10 is on no page
    page_behavior_test.go:90: size 1: P-0045-03 is on no page
    page_behavior_test.go:90: size 1: P-0048-06 is on no page
    page_behavior_test.go:90: size 1: P-0052-14 is on no page
    page_behavior_test.go:90: size 1: P-0057-03 is on no page
    page_behavior_test.go:90: size 1: P-ESTUN-06 is on no page
    page_behavior_test.go:90: size 1: P-UNITREE-03 is on no page
    page_behavior_test.go:90: size 1: P-0016-08 is on no page
    page_behavior_test.go:90: size 1: P-0026-16 is on no page
    page_behavior_test.go:90: size 1: P-0045-15 is on no page
    page_behavior_test.go:90: size 1: P-0056-10 is on no page
    page_behavior_test.go:90: size 1: P-0062-04 is on no page
    page_behavior_test.go:90: size 1: P-0063-09 is on no page
    page_behavior_test.go:90: size 1: P-0064-08 is on no page
    page_behavior_test.go:90: size 1: P-0072-12 is on no page
    page_behavior_test.go:90: size 1: P-0014-04 is on no page
    page_behavior_test.go:90: size 1: P-0021-03 is on no page
    page_behavior_test.go:90: size 1: P-0043-05 is on no page
    page_behavior_test.go:90: size 1: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 1: P-0038-04 is on no page
    page_behavior_test.go:90: size 1: P-0047-13 is on no page
    page_behavior_test.go:90: size 1: P-0062-10 is on no page
    page_behavior_test.go:90: size 1: P-0069-03 is on no page
    page_behavior_test.go:90: size 1: P-0017-01 is on no page
    page_behavior_test.go:90: size 1: P-0022-02 is on no page
    page_behavior_test.go:90: size 1: P-0027-15 is on no page
    page_behavior_test.go:90: size 1: P-0033-15 is on no page
    page_behavior_test.go:90: size 1: P-0035-07 is on no page
    page_behavior_test.go:90: size 1: P-0036-12 is on no page
    page_behavior_test.go:90: size 1: P-0041-07 is on no page
    page_behavior_test.go:90: size 1: P-0050-16 is on no page
    page_behavior_test.go:90: size 1: P-0018-12 is on no page
    page_behavior_test.go:90: size 1: P-0022-14 is on no page
    page_behavior_test.go:90: size 1: P-0032-16 is on no page
    page_behavior_test.go:90: size 1: P-0063-03 is on no page
    page_behavior_test.go:90: size 1: P-0068-10 is on no page
    page_behavior_test.go:90: size 1: P-0072-06 is on no page
    page_behavior_test.go:90: size 1: P-0024-06 is on no page
    page_behavior_test.go:90: size 1: P-0027-09 is on no page
    page_behavior_test.go:90: size 1: P-0047-01 is on no page
    page_behavior_test.go:90: size 1: P-0020-04 is on no page
    page_behavior_test.go:90: size 1: P-0026-10 is on no page
    page_behavior_test.go:90: size 1: P-0035-01 is on no page
    page_behavior_test.go:90: size 1: P-0055-11 is on no page
    page_behavior_test.go:90: size 1: P-ORION-06 is on no page
    page_behavior_test.go:90: size 1: P-0025-05 is on no page
    page_behavior_test.go:90: size 1: P-0044-04 is on no page
    page_behavior_test.go:90: size 1: P-0044-10 is on no page
    page_behavior_test.go:90: size 1: P-0035-13 is on no page
    page_behavior_test.go:90: size 1: P-0042-06 is on no page
    page_behavior_test.go:90: size 1: P-0052-08 is on no page
    page_behavior_test.go:90: size 1: P-0052-02 is on no page
    page_behavior_test.go:90: size 1: P-0070-14 is on no page
    page_behavior_test.go:90: size 1: P-0016-14 is on no page
    page_behavior_test.go:90: size 1: P-0027-03 is on no page
    page_behavior_test.go:90: size 1: P-0048-12 is on no page
    page_behavior_test.go:90: size 1: P-0041-01 is on no page
    page_behavior_test.go:90: size 1: P-0015-15 is on no page
    page_behavior_test.go:90: size 1: P-0021-09 is on no page
    page_behavior_test.go:90: size 1: P-0026-04 is on no page
    page_behavior_test.go:90: size 1: P-0039-09 is on no page
    page_behavior_test.go:90: size 1: P-0050-10 is on no page
    page_behavior_test.go:90: size 1: P-0056-16 is on no page
    page_behavior_test.go:90: size 1: P-0058-02 is on no page
    page_behavior_test.go:90: size 1: P-0059-01 is on no page
    page_behavior_test.go:90: size 1: P-0015-03 is on no page
    page_behavior_test.go:90: size 1: P-0019-11 is on no page
    page_behavior_test.go:90: size 1: P-0022-08 is on no page
    page_behavior_test.go:90: size 1: P-0066-06 is on no page
    page_behavior_test.go:90: size 1: P-0066-12 is on no page
    page_behavior_test.go:90: size 1: P-0060-06 is on no page
    page_behavior_test.go:90: size 1: P-0061-05 is on no page
    page_behavior_test.go:90: size 1: P-0064-02 is on no page
    page_behavior_test.go:90: size 1: P-0059-07 is on no page
    page_behavior_test.go:90: size 1: P-0045-09 is on no page
    page_behavior_test.go:90: size 1: P-0051-09 is on no page
    page_behavior_test.go:90: size 1: P-0051-15 is on no page
    page_behavior_test.go:90: size 1: P-0029-07 is on no page
    page_behavior_test.go:90: size 1: P-0040-14 is on no page
    page_behavior_test.go:90: size 1: P-0054-12 is on no page
    page_behavior_test.go:90: size 1: P-0065-07 is on no page
    page_behavior_test.go:90: size 1: P-0068-16 is on no page
    page_behavior_test.go:90: size 1: P-0011-13 is on no page
    page_behavior_test.go:90: size 1: P-0030-06 is on no page
    page_behavior_test.go:90: size 1: P-0044-16 is on no page
    page_behavior_test.go:90: size 1: P-0049-11 is on no page
    page_behavior_test.go:90: size 1: P-0059-13 is on no page
    page_behavior_test.go:90: size 1: P-0060-12 is on no page
    page_behavior_test.go:90: size 1: P-0065-13 is on no page
    page_behavior_test.go:90: size 1: P-SIASUN-06 is on no page
    page_behavior_test.go:90: size 1: P-0017-13 is on no page
    page_behavior_test.go:90: size 1: P-0033-09 is on no page
    page_behavior_test.go:90: size 1: P-0043-11 is on no page
    page_behavior_test.go:90: size 1: P-0037-11 is on no page
    page_behavior_test.go:90: size 1: P-0057-15 is on no page
    page_behavior_test.go:90: size 1: P-0068-04 is on no page
    page_behavior_test.go:90: size 1: P-0011-07 is on no page
    page_behavior_test.go:90: size 1: P-0031-11 is on no page
    page_behavior_test.go:90: size 1: P-0036-06 is on no page
    page_behavior_test.go:90: size 1: P-0046-02 is on no page
    page_behavior_test.go:90: size 1: P-0058-08 is on no page
    page_behavior_test.go:90: size 1: P-0058-14 is on no page
    page_behavior_test.go:90: size 1: P-0069-09 is on no page
    page_behavior_test.go:90: size 1: P-0073-05 is on no page
    page_behavior_test.go:90: size 1: P-0012-06 is on no page
    page_behavior_test.go:90: size 1: P-0013-11 is on no page
    page_behavior_test.go:90: size 1: P-0028-02 is on no page
    page_behavior_test.go:90: size 1: P-0070-08 is on no page
    page_behavior_test.go:90: size 1: P-0014-10 is on no page
    page_behavior_test.go:90: size 1: P-0029-01 is on no page
    page_behavior_test.go:90: size 1: P-0031-05 is on no page
    page_behavior_test.go:90: size 1: P-0051-03 is on no page
    page_behavior_test.go:90: size 1: P-0056-04 is on no page
    page_behavior_test.go:90: size 1: P-KEENON-05 is on no page
    page_behavior_test.go:90: size 1: P-UNITREE-04 is on no page
    page_behavior_test.go:90: size 1: P-0009-09 is on no page
    page_behavior_test.go:90: size 1: P-0024-12 is on no page
    page_behavior_test.go:90: size 1: P-0029-13 is on no page
    page_behavior_test.go:90: size 1: P-0034-14 is on no page
    page_behavior_test.go:90: size 1: P-0028-08 is on no page
    page_behavior_test.go:90: size 1: P-0053-13 is on no page
    page_behavior_test.go:90: size 1: P-0057-09 is on no page
    page_behavior_test.go:90: size 1: P-0010-08 is on no page
    page_behavior_test.go:90: size 1: P-0023-01 is on no page
    page_behavior_test.go:90: size 1: P-0023-07 is on no page
    page_behavior_test.go:90: size 1: P-0037-05 is on no page
    page_behavior_test.go:90: size 1: P-JAKA-05 is on no page
    page_behavior_test.go:90: size 1: P-UBTECH-01 is on no page
    page_behavior_test.go:90: size 1: P-0009-15 is on no page
    page_behavior_test.go:90: size 1: P-0030-12 is on no page
    page_behavior_test.go:90: size 1: P-0053-01 is on no page
    page_behavior_test.go:90: size 1: P-0061-11 is on no page
    page_behavior_test.go:90: size 1: P-0067-11 is on no page
    page_behavior_test.go:90: size 1: P-0019-05 is on no page
    page_behavior_test.go:90: size 1: P-0028-14 is on no page
    page_behavior_test.go:90: size 1: P-0034-02 is on no page
    page_behavior_test.go:90: size 1: P-0016-02 is on no page
    page_behavior_test.go:90: size 1: P-0063-15 is on no page
    page_behavior_test.go:90: size 1: P-0071-01 is on no page
    page_behavior_test.go:90: size 1: P-0039-15 is on no page
    page_behavior_test.go:90: size 1: P-0047-07 is on no page
    page_behavior_test.go:90: size 1: P-0053-07 is on no page
    page_behavior_test.go:90: size 1: P-0055-05 is on no page
    page_behavior_test.go:90: size 1: P-0071-13 is on no page
    page_behavior_test.go:90: size 1: P-0014-16 is on no page
    page_behavior_test.go:90: size 1: P-0015-09 is on no page
    page_behavior_test.go:90: size 1: P-0039-03 is on no page
    page_behavior_test.go:90: size 1: P-0025-11 is on no page
    page_behavior_test.go:90: size 1: P-0033-03 is on no page
    page_behavior_test.go:90: size 1: P-0040-08 is on no page
    page_behavior_test.go:90: size 1: P-0054-06 is on no page
    page_behavior_test.go:90: size 1: P-0067-05 is on no page
    page_behavior_test.go:90: size 1: P-0011-01 is on no page
    page_behavior_test.go:90: size 1: P-0012-12 is on no page
    page_behavior_test.go:90: size 1: P-0013-05 is on no page
    page_behavior_test.go:90: size 1: P-0069-15 is on no page
    page_behavior_test.go:90: size 1: P-0041-13 is on no page
    page_behavior_test.go:90: size 1: P-0042-12 is on no page
    page_behavior_test.go:90: size 1: P-0065-01 is on no page
    page_behavior_test.go:90: size 1: P-0070-02 is on no page
    page_behavior_test.go:90: size 1: P-0021-15 is on no page
    page_behavior_test.go:90: size 1: P-0023-13 is on no page
    page_behavior_test.go:90: size 1: P-0034-08 is on no page
    page_behavior_test.go:90: size 1: P-0038-10 is on no page
    page_behavior_test.go:90: size 1: P-0064-14 is on no page
    page_behavior_test.go:90: size 1: P-0020-16 is on no page
    page_behavior_test.go:90: size 1: P-0038-16 is on no page
    page_behavior_test.go:90: size 1: P-0049-05 is on no page
    page_behavior_test.go:90: size 1: P-0062-16 is on no page
    page_behavior_test.go:90: size 1: P-0071-07 is on no page
    page_behavior_test.go:90: size 1: P-0010-02 is on no page
    page_behavior_test.go:90: size 1: P-0017-07 is on no page
    page_behavior_test.go:90: size 1: P-0018-06 is on no page
    page_behavior_test.go:90: size 1: P-ROKAE-06 is on no page
    page_behavior_test.go:90: size 1: P-0046-08 is on no page
    page_behavior_test.go:90: size 1: P-0046-14 is on no page
    page_behavior_test.go:90: size 1: P-0050-04 is on no page
    page_behavior_test.go:90: size 1: P-0010-14 is on no page
    page_behavior_test.go:90: size 1: P-0020-10 is on no page
    page_behavior_test.go:90: size 1: P-0040-02 is on no page
    page_behavior_test.go:97: size 1: P-UNITREE-01 is on a page but does not match the filter
    page_behavior_test.go:90: size 3: P-0029-01 is on no page
    page_behavior_test.go:90: size 3: P-0024-12 is on no page
    page_behavior_test.go:90: size 3: P-0034-14 is on no page
    page_behavior_test.go:90: size 3: P-0023-07 is on no page
    page_behavior_test.go:90: size 3: P-0053-13 is on no page
    page_behavior_test.go:90: size 3: P-0057-09 is on no page
    page_behavior_test.go:90: size 3: P-0037-05 is on no page
    page_behavior_test.go:90: size 3: P-JAKA-05 is on no page
    page_behavior_test.go:90: size 3: P-0019-05 is on no page
    page_behavior_test.go:90: size 3: P-0067-11 is on no page
    page_behavior_test.go:90: size 3: P-0014-16 is on no page
    page_behavior_test.go:90: size 3: P-0055-05 is on no page
    page_behavior_test.go:90: size 3: P-0071-13 is on no page
    page_behavior_test.go:90: size 3: P-0011-01 is on no page
    page_behavior_test.go:90: size 3: P-0040-08 is on no page
    page_behavior_test.go:90: size 3: P-0069-15 is on no page
    page_behavior_test.go:90: size 3: P-0042-12 is on no page
    page_behavior_test.go:90: size 3: P-0065-01 is on no page
    page_behavior_test.go:90: size 3: P-0038-10 is on no page
    page_behavior_test.go:90: size 3: P-0010-02 is on no page
    page_behavior_test.go:90: size 3: P-ROKAE-06 is on no page
    page_behavior_test.go:90: size 3: P-0020-10 is on no page
    page_behavior_test.go:90: size 3: P-0045-03 is on no page
    page_behavior_test.go:90: size 3: P-0048-06 is on no page
    page_behavior_test.go:90: size 3: P-0052-14 is on no page
    page_behavior_test.go:90: size 3: P-0056-10 is on no page
    page_behavior_test.go:90: size 3: P-0062-04 is on no page
    page_behavior_test.go:90: size 3: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 3: P-0032-16 is on no page
    page_behavior_test.go:90: size 3: P-0033-15 is on no page
    page_behavior_test.go:90: size 3: P-0041-07 is on no page
    page_behavior_test.go:90: size 3: P-0050-16 is on no page
    page_behavior_test.go:90: size 3: P-0063-03 is on no page
    page_behavior_test.go:90: size 3: P-0047-01 is on no page
    page_behavior_test.go:90: size 3: P-0044-04 is on no page
    page_behavior_test.go:90: size 3: P-0035-13 is on no page
    page_behavior_test.go:90: size 3: P-0016-14 is on no page
    page_behavior_test.go:90: size 3: P-0027-03 is on no page
    page_behavior_test.go:90: size 3: P-0070-14 is on no page
    page_behavior_test.go:90: size 3: P-0015-15 is on no page
    page_behavior_test.go:90: size 3: P-0021-09 is on no page
    page_behavior_test.go:90: size 3: P-0026-04 is on no page
    page_behavior_test.go:90: size 3: P-0022-08 is on no page
    page_behavior_test.go:90: size 3: P-0039-09 is on no page
    page_behavior_test.go:90: size 3: P-0064-02 is on no page
    page_behavior_test.go:90: size 3: P-0066-06 is on no page
    page_behavior_test.go:90: size 3: P-0051-15 is on no page
    page_behavior_test.go:90: size 3: P-0059-07 is on no page
    page_behavior_test.go:90: size 3: P-0030-06 is on no page
    page_behavior_test.go:90: size 3: P-0068-16 is on no page
    page_behavior_test.go:90: size 3: P-0049-11 is on no page
    page_behavior_test.go:90: size 3: P-0017-13 is on no page
    page_behavior_test.go:90: size 3: P-0060-12 is on no page
    page_behavior_test.go:90: size 3: P-0031-11 is on no page
    page_behavior_test.go:90: size 3: P-0012-06 is on no page
    page_behavior_test.go:90: size 3: P-0013-11 is on no page
    page_behavior_test.go:90: size 3: P-0028-02 is on no page
    page_behavior_test.go:90: size 3: P-0046-02 is on no page
    page_behavior_test.go:90: size 3: P-0058-08 is on no page
    page_behavior_test.go:90: size 3: P-0073-05 is on no page
    page_behavior_test.go:97: size 3: P-UNITREE-01 is on a page but does not match the filter
    page_behavior_test.go:90: size 5: P-0053-13 is on no page
    page_behavior_test.go:90: size 5: P-0037-05 is on no page
    page_behavior_test.go:90: size 5: P-0061-11 is on no page
    page_behavior_test.go:90: size 5: P-0039-03 is on no page
    page_behavior_test.go:90: size 5: P-0014-16 is on no page
    page_behavior_test.go:90: size 5: P-0067-05 is on no page
    page_behavior_test.go:90: size 5: P-0012-12 is on no page
    page_behavior_test.go:90: size 5: P-0042-12 is on no page
    page_behavior_test.go:90: size 5: P-0065-01 is on no page
    page_behavior_test.go:90: size 5: P-0023-13 is on no page
    page_behavior_test.go:90: size 5: P-0018-06 is on no page
    page_behavior_test.go:90: size 5: P-0046-08 is on no page
    page_behavior_test.go:90: size 5: P-0010-14 is on no page
    page_behavior_test.go:90: size 5: P-0020-10 is on no page
    page_behavior_test.go:90: size 5: P-0048-06 is on no page
    page_behavior_test.go:90: size 5: P-0016-08 is on no page
    page_behavior_test.go:90: size 5: P-0063-09 is on no page
    page_behavior_test.go:90: size 5: P-0072-12 is on no page
    page_behavior_test.go:90: size 5: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 5: P-0027-15 is on no page
    page_behavior_test.go:90: size 5: P-0069-03 is on no page
    page_behavior_test.go:90: size 5: P-0022-02 is on no page
    page_behavior_test.go:90: size 5: P-0035-01 is on no page
    page_behavior_test.go:90: size 5: P-0052-02 is on no page
    page_behavior_test.go:90: size 5: P-0070-14 is on no page
    page_behavior_test.go:90: size 5: P-0026-04 is on no page
    page_behavior_test.go:90: size 5: P-0050-10 is on no page
    page_behavior_test.go:90: size 5: P-0059-07 is on no page
    page_behavior_test.go:90: size 5: P-0029-07 is on no page
    page_behavior_test.go:90: size 5: P-0040-14 is on no page
    page_behavior_test.go:90: size 5: P-0044-16 is on no page
    page_behavior_test.go:90: size 5: P-0033-09 is on no page
    page_behavior_test.go:90: size 5: P-0057-15 is on no page
    page_behavior_test.go:90: size 5: P-0031-11 is on no page
    page_behavior_test.go:90: size 5: P-0056-04 is on no page
    page_behavior_test.go:90: size 5: P-KEENON-05 is on no page
    page_behavior_test.go:97: size 5: P-UNITREE-01 is on a page but does not match the filter
    page_behavior_test.go:90: size 20: P-0031-11 is on no page
    page_behavior_test.go:90: size 20: P-0053-13 is on no page
    page_behavior_test.go:90: size 20: P-0061-11 is on no page
    page_behavior_test.go:90: size 20: P-0039-03 is on no page
    page_behavior_test.go:90: size 20: P-0023-13 is on no page
    page_behavior_test.go:90: size 20: P-0046-08 is on no page
    page_behavior_test.go:90: size 20: P-0016-08 is on no page
    page_behavior_test.go:90: size 20: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 20: P-0069-03 is on no page
    page_behavior_test.go:97: size 20: P-UNITREE-01 is on a page but does not match the filter
--- FAIL: TestPageIntegrityNoProductIsLostOrRepeated (0.00s)
=== RUN   TestPageIntegrityPromoSlotSitsAtTheEnd
--- PASS: TestPageIntegrityPromoSlotSitsAtTheEnd (0.00s)
=== RUN   TestPageIntegrityFullPagesCarryTheirSize
--- PASS: TestPageIntegrityFullPagesCarryTheirSize (0.00s)
=== RUN   TestPageIntegrityPagingDoesNotDisturbTheCatalogue
--- PASS: TestPageIntegrityPagingDoesNotDisturbTheCatalogue (0.00s)
=== RUN   TestPageIntegrityOnePageIsNotDisturbedByTheNext
--- PASS: TestPageIntegrityOnePageIsNotDisturbedByTheNext (0.00s)
=== RUN   TestPageIntegrityWithoutAPromoModel
--- PASS: TestPageIntegrityWithoutAPromoModel (0.00s)
=== RUN   TestPageIntegrityWhenThePromoModelIsInTheBody
    page_behavior_test.go:236: PromoID = "P-UNITREE-01", want empty: the promo model is already in the body
    page_behavior_test.go:239: the page holds 9 products, want 8
--- FAIL: TestPageIntegrityWhenThePromoModelIsInTheBody (0.00s)
=== RUN   TestPageIntegrityOfASinglePageResult
--- PASS: TestPageIntegrityOfASinglePageResult (0.00s)
=== RUN   TestPageIntegrityAcrossTheWholeCatalogue
    page_behavior_test.go:288: page 2 position 0 holds P-UNITREE-01, want P-0010-05
--- FAIL: TestPageIntegrityAcrossTheWholeCatalogue (0.00s)
FAIL
FAIL	robot4s/internal/catalog	0.024s
FAIL

```

stderr：

```text
warning: internal/catalog/page_behavior_test.go has type 100755, expected 100644
warning: internal/catalog/page_behavior_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/catalog/ -run TestPageIntegrity -count=1 -v
=== RUN   TestPageIntegrityBodyHoldsTheMatchesInOrder
    page_behavior_test.go:37: page 2 position 0 holds P-UNITREE-01, want P-0010-14
    page_behavior_test.go:37: page 3 position 0 holds P-UNITREE-01, want P-0012-12
    page_behavior_test.go:37: page 4 position 0 holds P-UNITREE-01, want P-0014-16
    page_behavior_test.go:37: page 5 position 0 holds P-UNITREE-01, want P-0016-08
    page_behavior_test.go:37: page 6 position 0 holds P-UNITREE-01, want P-0018-06
    page_behavior_test.go:37: page 7 position 0 holds P-UNITREE-01, want P-0020-10
    page_behavior_test.go:37: page 8 position 0 holds P-UNITREE-01, want P-0022-02
    page_behavior_test.go:37: page 9 position 0 holds P-UNITREE-01, want P-0023-13
    page_behavior_test.go:37: page 10 position 0 holds P-UNITREE-01, want P-0026-04
    page_behavior_test.go:37: page 11 position 0 holds P-UNITREE-01, want P-0027-15
    page_behavior_test.go:37: page 12 position 0 holds P-UNITREE-01, want P-0029-07
    page_behavior_test.go:37: page 13 position 0 holds P-UNITREE-01, want P-0031-11
    page_behavior_test.go:37: page 14 position 0 holds P-UNITREE-01, want P-0033-09
    page_behavior_test.go:37: page 15 position 0 holds P-UNITREE-01, want P-0035-01
    page_behavior_test.go:37: page 16 position 0 holds P-UNITREE-01, want P-0037-05
    page_behavior_test.go:37: page 17 position 0 holds P-UNITREE-01, want P-0039-03
    page_behavior_test.go:37: page 18 position 0 holds P-UNITREE-01, want P-0040-14
    page_behavior_test.go:37: page 19 position 0 holds P-UNITREE-01, want P-0042-12
    page_behavior_test.go:37: page 20 position 0 holds P-UNITREE-01, want P-0044-16
    page_behavior_test.go:37: page 21 position 0 holds P-UNITREE-01, want P-0046-08
    page_behavior_test.go:37: page 22 position 0 holds P-UNITREE-01, want P-0048-06
    page_behavior_test.go:37: page 23 position 0 holds P-UNITREE-01, want P-0050-10
    page_behavior_test.go:37: page 24 position 0 holds P-UNITREE-01, want P-0052-02
    page_behavior_test.go:37: page 25 position 0 holds P-UNITREE-01, want P-0053-13
    page_behavior_test.go:37: page 26 position 0 holds P-UNITREE-01, want P-0056-04
    page_behavior_test.go:37: page 27 position 0 holds P-UNITREE-01, want P-0057-15
    page_behavior_test.go:37: page 28 position 0 holds P-UNITREE-01, want P-0059-07
    page_behavior_test.go:37: page 29 position 0 holds P-UNITREE-01, want P-0061-11
    page_behavior_test.go:37: page 30 position 0 holds P-UNITREE-01, want P-0063-09
    page_behavior_test.go:37: page 31 position 0 holds P-UNITREE-01, want P-0065-01
    page_behavior_test.go:37: page 32 position 0 holds P-UNITREE-01, want P-0067-05
    page_behavior_test.go:37: page 33 position 0 holds P-UNITREE-01, want P-0069-03
    page_behavior_test.go:37: page 34 position 0 holds P-UNITREE-01, want P-0070-14
    page_behavior_test.go:37: page 35 position 0 holds P-UNITREE-01, want P-0072-12
    page_behavior_test.go:37: page 36 position 0 holds P-UNITREE-01, want P-KEENON-05
    page_behavior_test.go:37: page 37 position 0 holds P-UNITREE-01, want P-UBTECH-03
--- FAIL: TestPageIntegrityBodyHoldsTheMatchesInOrder (0.02s)
=== RUN   TestPageIntegrityBodyOnlyHoldsMatchingProducts
    page_behavior_test.go:57: size 1: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 4 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 5 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 6 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 7 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 8 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 9 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 10 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 11 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 12 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 13 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 14 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 15 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 16 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 17 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 18 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 19 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 20 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 21 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 22 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 23 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 24 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 25 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 26 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 27 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 28 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 29 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 30 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 31 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 32 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 33 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 34 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 35 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 36 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 37 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 38 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 39 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 40 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 41 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 42 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 43 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 44 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 45 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 46 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 47 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 48 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 49 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 50 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 51 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 52 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 53 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 54 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 55 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 56 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 57 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 58 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 59 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 60 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 61 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 62 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 63 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 64 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 65 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 66 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 67 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 68 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 69 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 70 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 71 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 72 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 73 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 74 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 75 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 76 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 77 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 78 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 79 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 80 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 81 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 82 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 83 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 84 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 85 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 86 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 87 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 88 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 89 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 90 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 91 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 92 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 93 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 94 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 95 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 96 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 97 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 98 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 99 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 100 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 101 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 102 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 103 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 104 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 105 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 106 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 107 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 108 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 109 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 110 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 111 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 112 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 113 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 114 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 115 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 116 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 117 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 118 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 119 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 120 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 121 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 122 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 123 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 124 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 125 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 126 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 127 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 128 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 129 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 130 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 131 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 132 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 133 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 134 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 135 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 136 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 137 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 138 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 139 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 140 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 141 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 142 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 143 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 144 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 145 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 146 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 147 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 148 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 149 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 150 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 151 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 152 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 153 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 154 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 155 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 156 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 157 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 158 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 159 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 160 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 161 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 162 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 163 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 164 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 165 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 166 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 167 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 168 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 169 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 170 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 171 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 172 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 173 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 174 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 175 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 176 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 177 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 178 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 179 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 180 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 181 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 182 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 1: page 183 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 4 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 5 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 6 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 7 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 8 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 9 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 10 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 11 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 12 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 13 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 14 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 15 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 16 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 17 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 18 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 19 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 20 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 21 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 22 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 23 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 24 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 25 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 26 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 27 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 28 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 29 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 30 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 31 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 32 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 33 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 34 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 35 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 36 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 5: page 37 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 4 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 5 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 6 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 7 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 8 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 9 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 20: page 10 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 50: page 2 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 50: page 3 position 0 holds P-UNITREE-01, which is a companion model
    page_behavior_test.go:57: size 50: page 4 position 0 holds P-UNITREE-01, which is a companion model
--- FAIL: TestPageIntegrityBodyOnlyHoldsMatchingProducts (0.05s)
=== RUN   TestPageIntegrityNoProductIsLostOrRepeated
    page_behavior_test.go:90: size 1: P-0042-12 is on no page
    page_behavior_test.go:90: size 1: P-0063-09 is on no page
    page_behavior_test.go:90: size 1: P-0027-09 is on no page
    page_behavior_test.go:90: size 1: P-0035-13 is on no page
    page_behavior_test.go:90: size 1: P-0037-11 is on no page
    page_behavior_test.go:90: size 1: P-0041-13 is on no page
    page_behavior_test.go:90: size 1: P-0056-10 is on no page
    page_behavior_test.go:90: size 1: P-UNITREE-03 is on no page
    page_behavior_test.go:90: size 1: P-0030-12 is on no page
    page_behavior_test.go:90: size 1: P-0031-11 is on no page
    page_behavior_test.go:90: size 1: P-0032-10 is on no page
    page_behavior_test.go:90: size 1: P-0055-11 is on no page
    page_behavior_test.go:90: size 1: P-0067-05 is on no page
    page_behavior_test.go:90: size 1: P-0073-11 is on no page
    page_behavior_test.go:90: size 1: P-0016-02 is on no page
    page_behavior_test.go:90: size 1: P-0028-08 is on no page
    page_behavior_test.go:90: size 1: P-0029-13 is on no page
    page_behavior_test.go:90: size 1: P-0033-03 is on no page
    page_behavior_test.go:90: size 1: P-0045-03 is on no page
    page_behavior_test.go:90: size 1: P-0035-07 is on no page
    page_behavior_test.go:90: size 1: P-0041-01 is on no page
    page_behavior_test.go:90: size 1: P-0065-01 is on no page
    page_behavior_test.go:90: size 1: P-0010-14 is on no page
    page_behavior_test.go:90: size 1: P-0017-13 is on no page
    page_behavior_test.go:90: size 1: P-0021-03 is on no page
    page_behavior_test.go:90: size 1: P-0039-09 is on no page
    page_behavior_test.go:90: size 1: P-0049-11 is on no page
    page_behavior_test.go:90: size 1: P-0053-01 is on no page
    page_behavior_test.go:90: size 1: P-0059-13 is on no page
    page_behavior_test.go:90: size 1: P-0069-09 is on no page
    page_behavior_test.go:90: size 1: P-0025-11 is on no page
    page_behavior_test.go:90: size 1: P-0011-07 is on no page
    page_behavior_test.go:90: size 1: P-0020-04 is on no page
    page_behavior_test.go:90: size 1: P-0024-12 is on no page
    page_behavior_test.go:90: size 1: P-0038-16 is on no page
    page_behavior_test.go:90: size 1: P-0043-05 is on no page
    page_behavior_test.go:90: size 1: P-0056-04 is on no page
    page_behavior_test.go:90: size 1: P-0058-02 is on no page
    page_behavior_test.go:90: size 1: P-0058-08 is on no page
    page_behavior_test.go:90: size 1: P-KEENON-05 is on no page
    page_behavior_test.go:90: size 1: P-0022-14 is on no page
    page_behavior_test.go:90: size 1: P-0047-01 is on no page
    page_behavior_test.go:90: size 1: P-0053-07 is on no page
    page_behavior_test.go:90: size 1: P-0070-08 is on no page
    page_behavior_test.go:90: size 1: P-ESTUN-06 is on no page
    page_behavior_test.go:90: size 1: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 1: P-0034-14 is on no page
    page_behavior_test.go:90: size 1: P-0057-03 is on no page
    page_behavior_test.go:90: size 1: P-0065-07 is on no page
    page_behavior_test.go:90: size 1: P-0071-01 is on no page
    page_behavior_test.go:90: size 1: P-UBTECH-01 is on no page
    page_behavior_test.go:90: size 1: P-0010-02 is on no page
    page_behavior_test.go:90: size 1: P-0012-06 is on no page
    page_behavior_test.go:90: size 1: P-0026-10 is on no page
    page_behavior_test.go:90: size 1: P-0033-15 is on no page
    page_behavior_test.go:90: size 1: P-0034-08 is on no page
    page_behavior_test.go:90: size 1: P-0039-03 is on no page
    page_behavior_test.go:90: size 1: P-0047-07 is on no page
    page_behavior_test.go:90: size 1: P-0051-15 is on no page
    page_behavior_test.go:90: size 1: P-0062-10 is on no page
    page_behavior_test.go:90: size 1: P-0064-02 is on no page
    page_behavior_test.go:90: size 1: P-ROKAE-06 is on no page
    page_behavior_test.go:90: size 1: P-0013-05 is on no page
    page_behavior_test.go:90: size 1: P-0022-08 is on no page
    page_behavior_test.go:90: size 1: P-0045-09 is on no page
    page_behavior_test.go:90: size 1: P-0046-14 is on no page
    page_behavior_test.go:90: size 1: P-0057-09 is on no page
    page_behavior_test.go:90: size 1: P-0057-15 is on no page
    page_behavior_test.go:90: size 1: P-0058-14 is on no page
    page_behavior_test.go:90: size 1: P-0068-16 is on no page
    page_behavior_test.go:90: size 1: P-0070-02 is on no page
    page_behavior_test.go:90: size 1: P-0014-10 is on no page
    page_behavior_test.go:90: size 1: P-0017-01 is on no page
    page_behavior_test.go:90: size 1: P-0009-15 is on no page
    page_behavior_test.go:90: size 1: P-0019-05 is on no page
    page_behavior_test.go:90: size 1: P-0027-03 is on no page
    page_behavior_test.go:90: size 1: P-0040-02 is on no page
    page_behavior_test.go:90: size 1: P-0044-04 is on no page
    page_behavior_test.go:90: size 1: P-0052-02 is on no page
    page_behavior_test.go:90: size 1: P-0015-15 is on no page
    page_behavior_test.go:90: size 1: P-0020-16 is on no page
    page_behavior_test.go:90: size 1: P-0049-05 is on no page
    page_behavior_test.go:90: size 1: P-0051-09 is on no page
    page_behavior_test.go:90: size 1: P-0061-11 is on no page
    page_behavior_test.go:90: size 1: P-0070-14 is on no page
    page_behavior_test.go:90: size 1: P-ORION-06 is on no page
    page_behavior_test.go:90: size 1: P-0012-12 is on no page
    page_behavior_test.go:90: size 1: P-0014-16 is on no page
    page_behavior_test.go:90: size 1: P-0024-06 is on no page
    page_behavior_test.go:90: size 1: P-0028-02 is on no page
    page_behavior_test.go:90: size 1: P-0034-02 is on no page
    page_behavior_test.go:90: size 1: P-0046-08 is on no page
    page_behavior_test.go:90: size 1: P-0050-04 is on no page
    page_behavior_test.go:90: size 1: P-0052-14 is on no page
    page_behavior_test.go:90: size 1: P-0053-13 is on no page
    page_behavior_test.go:90: size 1: P-0063-15 is on no page
    page_behavior_test.go:90: size 1: P-0066-12 is on no page
    page_behavior_test.go:90: size 1: P-0068-04 is on no page
    page_behavior_test.go:90: size 1: P-0071-13 is on no page
    page_behavior_test.go:90: size 1: P-0015-03 is on no page
    page_behavior_test.go:90: size 1: P-0028-14 is on no page
    page_behavior_test.go:90: size 1: P-0044-10 is on no page
    page_behavior_test.go:90: size 1: P-0048-12 is on no page
    page_behavior_test.go:90: size 1: P-0068-10 is on no page
    page_behavior_test.go:90: size 1: P-0069-15 is on no page
    page_behavior_test.go:90: size 1: P-0026-04 is on no page
    page_behavior_test.go:90: size 1: P-0026-16 is on no page
    page_behavior_test.go:90: size 1: P-0041-07 is on no page
    page_behavior_test.go:90: size 1: P-0056-16 is on no page
    page_behavior_test.go:90: size 1: P-0064-14 is on no page
    page_behavior_test.go:90: size 1: P-0029-07 is on no page
    page_behavior_test.go:90: size 1: P-0043-11 is on no page
    page_behavior_test.go:90: size 1: P-0015-09 is on no page
    page_behavior_test.go:90: size 1: P-0072-12 is on no page
    page_behavior_test.go:90: size 1: P-UNITREE-04 is on no page
    page_behavior_test.go:90: size 1: P-0014-04 is on no page
    page_behavior_test.go:90: size 1: P-0018-06 is on no page
    page_behavior_test.go:90: size 1: P-0048-06 is on no page
    page_behavior_test.go:90: size 1: P-0059-01 is on no page
    page_behavior_test.go:90: size 1: P-0064-08 is on no page
    page_behavior_test.go:90: size 1: P-0071-07 is on no page
    page_behavior_test.go:90: size 1: P-0016-08 is on no page
    page_behavior_test.go:90: size 1: P-0022-02 is on no page
    page_behavior_test.go:90: size 1: P-0029-01 is on no page
    page_behavior_test.go:90: size 1: P-0051-03 is on no page
    page_behavior_test.go:90: size 1: P-0019-11 is on no page
    page_behavior_test.go:90: size 1: P-0020-10 is on no page
    page_behavior_test.go:90: size 1: P-0039-15 is on no page
    page_behavior_test.go:90: size 1: P-0042-06 is on no page
    page_behavior_test.go:90: size 1: P-0055-05 is on no page
    page_behavior_test.go:90: size 1: P-0067-11 is on no page
    page_behavior_test.go:90: size 1: P-0073-05 is on no page
    page_behavior_test.go:90: size 1: P-JAKA-05 is on no page
    page_behavior_test.go:90: size 1: P-0021-09 is on no page
    page_behavior_test.go:90: size 1: P-0027-15 is on no page
    page_behavior_test.go:90: size 1: P-0032-04 is on no page
    page_behavior_test.go:90: size 1: P-0032-16 is on no page
    page_behavior_test.go:90: size 1: P-0033-09 is on no page
    page_behavior_test.go:90: size 1: P-0011-01 is on no page
    page_behavior_test.go:90: size 1: P-0017-07 is on no page
    page_behavior_test.go:90: size 1: P-0018-12 is on no page
    page_behavior_test.go:90: size 1: P-0030-06 is on no page
    page_behavior_test.go:90: size 1: P-0069-03 is on no page
    page_behavior_test.go:90: size 1: P-0016-14 is on no page
    page_behavior_test.go:90: size 1: P-0023-07 is on no page
    page_behavior_test.go:90: size 1: P-0035-01 is on no page
    page_behavior_test.go:90: size 1: P-0036-06 is on no page
    page_behavior_test.go:90: size 1: P-0040-14 is on no page
    page_behavior_test.go:90: size 1: P-0062-16 is on no page
    page_behavior_test.go:90: size 1: P-0009-09 is on no page
    page_behavior_test.go:90: size 1: P-0010-08 is on no page
    page_behavior_test.go:90: size 1: P-0013-11 is on no page
    page_behavior_test.go:90: size 1: P-0021-15 is on no page
    page_behavior_test.go:90: size 1: P-0038-04 is on no page
    page_behavior_test.go:90: size 1: P-0038-10 is on no page
    page_behavior_test.go:90: size 1: P-0047-13 is on no page
    page_behavior_test.go:90: size 1: P-0061-05 is on no page
    page_behavior_test.go:90: size 1: P-0023-01 is on no page
    page_behavior_test.go:90: size 1: P-0044-16 is on no page
    page_behavior_test.go:90: size 1: P-0046-02 is on no page
    page_behavior_test.go:90: size 1: P-0050-16 is on no page
    page_behavior_test.go:90: size 1: P-0052-08 is on no page
    page_behavior_test.go:90: size 1: P-0054-12 is on no page
    page_behavior_test.go:90: size 1: P-0037-05 is on no page
    page_behavior_test.go:90: size 1: P-0031-05 is on no page
    page_behavior_test.go:90: size 1: P-0036-12 is on no page
    page_behavior_test.go:90: size 1: P-0040-08 is on no page
    page_behavior_test.go:90: size 1: P-0045-15 is on no page
    page_behavior_test.go:90: size 1: P-0060-06 is on no page
    page_behavior_test.go:90: size 1: P-0062-04 is on no page
    page_behavior_test.go:90: size 1: P-0063-03 is on no page
    page_behavior_test.go:90: size 1: P-SIASUN-06 is on no page
    page_behavior_test.go:90: size 1: P-0011-13 is on no page
    page_behavior_test.go:90: size 1: P-0023-13 is on no page
    page_behavior_test.go:90: size 1: P-0025-05 is on no page
    page_behavior_test.go:90: size 1: P-0050-10 is on no page
    page_behavior_test.go:90: size 1: P-0054-06 is on no page
    page_behavior_test.go:90: size 1: P-0059-07 is on no page
    page_behavior_test.go:90: size 1: P-0060-12 is on no page
    page_behavior_test.go:90: size 1: P-0065-13 is on no page
    page_behavior_test.go:90: size 1: P-0066-06 is on no page
    page_behavior_test.go:90: size 1: P-0072-06 is on no page
    page_behavior_test.go:97: size 1: P-UNITREE-01 is on a page but does not match the filter
    page_behavior_test.go:90: size 3: P-0010-02 is on no page
    page_behavior_test.go:90: size 3: P-0012-06 is on no page
    page_behavior_test.go:90: size 3: P-0033-15 is on no page
    page_behavior_test.go:90: size 3: P-0051-15 is on no page
    page_behavior_test.go:90: size 3: P-0064-02 is on no page
    page_behavior_test.go:90: size 3: P-ROKAE-06 is on no page
    page_behavior_test.go:90: size 3: P-0022-08 is on no page
    page_behavior_test.go:90: size 3: P-0057-09 is on no page
    page_behavior_test.go:90: size 3: P-0068-16 is on no page
    page_behavior_test.go:90: size 3: P-0019-05 is on no page
    page_behavior_test.go:90: size 3: P-0027-03 is on no page
    page_behavior_test.go:90: size 3: P-0044-04 is on no page
    page_behavior_test.go:90: size 3: P-0015-15 is on no page
    page_behavior_test.go:90: size 3: P-0070-14 is on no page
    page_behavior_test.go:90: size 3: P-0014-16 is on no page
    page_behavior_test.go:90: size 3: P-0028-02 is on no page
    page_behavior_test.go:90: size 3: P-0052-14 is on no page
    page_behavior_test.go:90: size 3: P-0053-13 is on no page
    page_behavior_test.go:90: size 3: P-0071-13 is on no page
    page_behavior_test.go:90: size 3: P-0069-15 is on no page
    page_behavior_test.go:90: size 3: P-0026-04 is on no page
    page_behavior_test.go:90: size 3: P-0041-07 is on no page
    page_behavior_test.go:90: size 3: P-0048-06 is on no page
    page_behavior_test.go:90: size 3: P-0029-01 is on no page
    page_behavior_test.go:90: size 3: P-0020-10 is on no page
    page_behavior_test.go:90: size 3: P-0055-05 is on no page
    page_behavior_test.go:90: size 3: P-0067-11 is on no page
    page_behavior_test.go:90: size 3: P-0073-05 is on no page
    page_behavior_test.go:90: size 3: P-JAKA-05 is on no page
    page_behavior_test.go:90: size 3: P-0021-09 is on no page
    page_behavior_test.go:90: size 3: P-0032-16 is on no page
    page_behavior_test.go:90: size 3: P-0011-01 is on no page
    page_behavior_test.go:90: size 3: P-0030-06 is on no page
    page_behavior_test.go:90: size 3: P-0016-14 is on no page
    page_behavior_test.go:90: size 3: P-0023-07 is on no page
    page_behavior_test.go:90: size 3: P-0013-11 is on no page
    page_behavior_test.go:90: size 3: P-0038-10 is on no page
    page_behavior_test.go:90: size 3: P-0046-02 is on no page
    page_behavior_test.go:90: size 3: P-0050-16 is on no page
    page_behavior_test.go:90: size 3: P-0037-05 is on no page
    page_behavior_test.go:90: size 3: P-0040-08 is on no page
    page_behavior_test.go:90: size 3: P-0062-04 is on no page
    page_behavior_test.go:90: size 3: P-0063-03 is on no page
    page_behavior_test.go:90: size 3: P-0059-07 is on no page
    page_behavior_test.go:90: size 3: P-0060-12 is on no page
    page_behavior_test.go:90: size 3: P-0066-06 is on no page
    page_behavior_test.go:90: size 3: P-0042-12 is on no page
    page_behavior_test.go:90: size 3: P-0035-13 is on no page
    page_behavior_test.go:90: size 3: P-0056-10 is on no page
    page_behavior_test.go:90: size 3: P-0031-11 is on no page
    page_behavior_test.go:90: size 3: P-0045-03 is on no page
    page_behavior_test.go:90: size 3: P-0065-01 is on no page
    page_behavior_test.go:90: size 3: P-0017-13 is on no page
    page_behavior_test.go:90: size 3: P-0039-09 is on no page
    page_behavior_test.go:90: size 3: P-0049-11 is on no page
    page_behavior_test.go:90: size 3: P-0024-12 is on no page
    page_behavior_test.go:90: size 3: P-0058-08 is on no page
    page_behavior_test.go:90: size 3: P-0047-01 is on no page
    page_behavior_test.go:90: size 3: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 3: P-0034-14 is on no page
    page_behavior_test.go:97: size 3: P-UNITREE-01 is on a page but does not match the filter
    page_behavior_test.go:90: size 5: P-0057-15 is on no page
    page_behavior_test.go:90: size 5: P-0052-02 is on no page
    page_behavior_test.go:90: size 5: P-0061-11 is on no page
    page_behavior_test.go:90: size 5: P-0070-14 is on no page
    page_behavior_test.go:90: size 5: P-0012-12 is on no page
    page_behavior_test.go:90: size 5: P-0014-16 is on no page
    page_behavior_test.go:90: size 5: P-0046-08 is on no page
    page_behavior_test.go:90: size 5: P-0053-13 is on no page
    page_behavior_test.go:90: size 5: P-0026-04 is on no page
    page_behavior_test.go:90: size 5: P-0029-07 is on no page
    page_behavior_test.go:90: size 5: P-0072-12 is on no page
    page_behavior_test.go:90: size 5: P-0018-06 is on no page
    page_behavior_test.go:90: size 5: P-0048-06 is on no page
    page_behavior_test.go:90: size 5: P-0016-08 is on no page
    page_behavior_test.go:90: size 5: P-0022-02 is on no page
    page_behavior_test.go:90: size 5: P-0020-10 is on no page
    page_behavior_test.go:90: size 5: P-0027-15 is on no page
    page_behavior_test.go:90: size 5: P-0033-09 is on no page
    page_behavior_test.go:90: size 5: P-0069-03 is on no page
    page_behavior_test.go:90: size 5: P-0035-01 is on no page
    page_behavior_test.go:90: size 5: P-0040-14 is on no page
    page_behavior_test.go:90: size 5: P-0044-16 is on no page
    page_behavior_test.go:90: size 5: P-0037-05 is on no page
    page_behavior_test.go:90: size 5: P-0023-13 is on no page
    page_behavior_test.go:90: size 5: P-0050-10 is on no page
    page_behavior_test.go:90: size 5: P-0059-07 is on no page
    page_behavior_test.go:90: size 5: P-0042-12 is on no page
    page_behavior_test.go:90: size 5: P-0063-09 is on no page
    page_behavior_test.go:90: size 5: P-0031-11 is on no page
    page_behavior_test.go:90: size 5: P-0067-05 is on no page
    page_behavior_test.go:90: size 5: P-0065-01 is on no page
    page_behavior_test.go:90: size 5: P-0010-14 is on no page
    page_behavior_test.go:90: size 5: P-0056-04 is on no page
    page_behavior_test.go:90: size 5: P-KEENON-05 is on no page
    page_behavior_test.go:90: size 5: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 5: P-0039-03 is on no page
    page_behavior_test.go:97: size 5: P-UNITREE-01 is on a page but does not match the filter
    page_behavior_test.go:90: size 20: P-0061-11 is on no page
    page_behavior_test.go:90: size 20: P-0046-08 is on no page
    page_behavior_test.go:90: size 20: P-0053-13 is on no page
    page_behavior_test.go:90: size 20: P-0016-08 is on no page
    page_behavior_test.go:90: size 20: P-0069-03 is on no page
    page_behavior_test.go:90: size 20: P-0023-13 is on no page
    page_behavior_test.go:90: size 20: P-0031-11 is on no page
    page_behavior_test.go:90: size 20: P-UBTECH-03 is on no page
    page_behavior_test.go:90: size 20: P-0039-03 is on no page
    page_behavior_test.go:97: size 20: P-UNITREE-01 is on a page but does not match the filter
--- FAIL: TestPageIntegrityNoProductIsLostOrRepeated (0.02s)
=== RUN   TestPageIntegrityPromoSlotSitsAtTheEnd
--- PASS: TestPageIntegrityPromoSlotSitsAtTheEnd (0.01s)
=== RUN   TestPageIntegrityFullPagesCarryTheirSize
--- PASS: TestPageIntegrityFullPagesCarryTheirSize (0.01s)
=== RUN   TestPageIntegrityPagingDoesNotDisturbTheCatalogue
--- PASS: TestPageIntegrityPagingDoesNotDisturbTheCatalogue (0.01s)
=== RUN   TestPageIntegrityOnePageIsNotDisturbedByTheNext
--- PASS: TestPageIntegrityOnePageIsNotDisturbedByTheNext (0.02s)
=== RUN   TestPageIntegrityWithoutAPromoModel
--- PASS: TestPageIntegrityWithoutAPromoModel (0.01s)
=== RUN   TestPageIntegrityWhenThePromoModelIsInTheBody
    page_behavior_test.go:236: PromoID = "P-UNITREE-01", want empty: the promo model is already in the body
    page_behavior_test.go:239: the page holds 9 products, want 8
--- FAIL: TestPageIntegrityWhenThePromoModelIsInTheBody (0.01s)
=== RUN   TestPageIntegrityOfASinglePageResult
--- PASS: TestPageIntegrityOfASinglePageResult (0.01s)
=== RUN   TestPageIntegrityAcrossTheWholeCatalogue
    page_behavior_test.go:288: page 2 position 0 holds P-UNITREE-01, want P-0010-05
--- FAIL: TestPageIntegrityAcrossTheWholeCatalogue (0.01s)
FAIL
FAIL	robot4s/internal/catalog	0.246s
FAIL

```

stderr：

```text
warning: internal/catalog/page_behavior_test.go has type 100755, expected 100644
warning: internal/catalog/page_behavior_test.go has type 100755, expected 100644

```

## 通过条件

通过标准：
1. 定向复现命令在修复后全部通过：go test ./internal/catalog/ -run TestPageIntegrity -count=1 -v
2. 全量回归通过：go test ./... -count=1（本仓库全量可跑，未做范围收敛）
3. linux/amd64 下 go build ./...、go vet ./... 与 go test ./... 均通过
4. 仓库自带的 Dockerfile 仍可 docker build --target runtime 成功并 docker run 起来
5. 断言的是公开行为：Pages 各页正文按顺序拼接等于 Find 的结果、页内只含匹配机型、无遗漏无重复、主推位在页末且不与正文重复、单页读取与批量读取一致、翻页不改动目录、满页条数等于 size，以及无主推机型、主推机型在正文内、只有一页、整册目录等边界
6. 不得通过修改或跳过测试、放宽断言使结果变绿
