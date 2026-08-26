基于 Go 实现的发版管控 Web 项目，一款提供发布状态流转、策略门禁、证据审批和审计追踪能力的控制平面服务。

# ReleaseGate 评测环境

## 构建

```bash
GOTOOLCHAIN=local go build ./...
```

## 运行

```bash
GOTOOLCHAIN=local go run ./cmd/releasegate
```

服务默认监听 `:8080`，默认使用 SQLite，也可设置 `RELEASEGATE_STORE=memory` 使用内存存储。

## 测试

```bash
GOTOOLCHAIN=local go test ./... -count=1
```

## Docker

```bash
./build_benzhi_docker.sh releasegate-benzhi linux/amd64
docker run --rm -it releasegate-benzhi
```
