基于 Go 实现的水泥窑尾废气处理系统项目，一款工业环保控制服务，完成窑尾除尘/脱硫脱硝、风机联动、排放监测与超标联锁管理。

# KilnOffgasTreatment

水泥窑尾废气处理系统，面向水泥生产线的窑尾废气治理场景，覆盖除尘、脱硫、脱硝三个处理单元，负责风机联动、排放浓度实时监测与超标联锁管理。

## 功能

- 废气处理流程状态机：idle -> treating -> monitoring -> bypass -> idle
- 风机联动：normal -> ramping -> stable -> fault
- 排放联锁：free -> locked -> released
- 运行记录：连续记录设备工况与联锁事件

## 构建与运行

```bash
go build -mod=vendor -o kiln ./cmd/kiln
./kiln -addr 0.0.0.0:8090 -dir ./data
```

打开浏览器访问 `http://localhost:8090` 查看控制台页面。
