# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

订舱取消不生效，请帮我修复。

一个只有一个冷藏舱位的航次上：第一家客户超时未付款，舱位释放给候补客户，候补客户被提升为冻结并正常付款。之后这家客户申请取消订舱，接口返回 200，但返回体里的 status 又变成了 frozen 而不是 cancelled，查询该订舱也一直是 frozen；这个舱位再也放不出来，新客户下单只能进候补。第一家客户（本来就没进候补队列）的取消不受影响。

期望：取消已提升过的订舱后，订舱状态就是 cancelled 并保持不变，占用的舱位真正回到空闲池，可以被新的订舱冻结；同一个候补请求不能被反复提升。修复后请保证 go test -timeout=120s -count=1 ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/goZZ-01
- 仓库地址：https://github.com/11DingKing/goZZ-01.git
- parent SHA：a891879f77b12621b7c55783fa6f3e8602461841

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/goZZ-01.git bug-repro
cd bug-repro
git checkout --detach a891879f77b12621b7c55783fa6f3e8602461841
go test ./internal/booking -run "^TestCancelAfterWaitlistPromotionKeepsBookingCancelled$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/booking -run "^TestCancelAfterWaitlistPromotionKeepsBookingCancelled$" -count=1 -v
=== RUN   TestCancelAfterWaitlistPromotionKeepsBookingCancelled
    waitlist_release_test.go:60: cancel returned status frozen, want cancelled
--- FAIL: TestCancelAfterWaitlistPromotionKeepsBookingCancelled (0.00s)
FAIL
FAIL	arcticdispatch/internal/booking	0.040s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/booking -run "^TestCancelAfterWaitlistPromotionKeepsBookingCancelled$" -count=1 -v
=== RUN   TestCancelAfterWaitlistPromotionKeepsBookingCancelled
    waitlist_release_test.go:60: cancel returned status frozen, want cancelled
--- FAIL: TestCancelAfterWaitlistPromotionKeepsBookingCancelled (0.00s)
FAIL
FAIL	arcticdispatch/internal/booking	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./internal/booking -run '^TestCancelAfterWaitlistPromotionKeepsBookingCancelled$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./... 与 go vet ./... 通过
覆盖“超时释放 → 候补提升 → 付款 → 取消 → 新订舱可占用该舱位”整链；不得修改或跳过既有测试
