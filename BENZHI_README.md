本项目为 Go 库/组件（含配套管理页）：分段日志存储与 WAL 追加、压缩合并、索引读取，配套 segmentd。

# go-segment

分段日志存储组件，提供 Segment Log Pipeline、WAL Append、Compactor 与 Index Reader API。

## 构建

```bash
go build -o segmentd ./cmd/segmentd
```
