# AGENTS.md - Portforward-premium-go

## Project Overview

Go-based port forwarding application with VPS server support and TCP tunnel functionality.

## commit

每次修改内容都需要提交一个commit，并详细本次修改

## Build Commands

```bash
# Initialize Go module
go mod init github.com/portforward-premium-go

# Build
go build -o bin/portforward ./cmd

# Run
go run ./cmd

# Run tests
go test ./...

# Run single test
go test -v -run TestFunctionName ./package/path

# Test with coverage
go test -cover ./...

# Lint
go vet ./...

# Format
go fmt ./...

# Tidy dependencies
go mod tidy

# Check race conditions
go test -race ./...
```

## Development Commands

```bash
# Install linter
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run ./...

# Format check
gofmt -l -w .
```

## Code Style Guidelines

### General Principles

- **Simplicity**: Prefer simple, readable code over clever solutions
- **Idiomatic Go**: Follow Go conventions
- **Minimalism**: Keep functions small and focused
- **Error handling**: Always handle errors explicitly, never ignore them

### Formatting

- Use `go fmt` or `gofmt`
- Tab indentation
- Group imports with blank lines between groups
- No trailing whitespace

### Naming Conventions

**Variables/Functions**: camelCase - `remoteHost`, `connectionTimeout`

**Constants**: PascalCase exported - `MaxConnections`, camelCase unexported - `defaultTimeout`

**Types**: PascalCase - `HostConfig`, `PortMapping`

**Packages**: lowercase, short - `config`, `proxy`, `transport`

### Types

- `uint16` for ports
- `time.Duration` for timeouts
- `int` for general integers
- `string` for text
- `bool` for flags

### Error Handling

```go
if err != nil {
    return fmt.Errorf("failed to connect to %s: %w", host, err)
}

var ErrNotFound = errors.New("not found")

// Never ignore errors with _
_, err := DoSomething()
```

### Concurrency

- Use `context.Context` for cancellation/timeouts
- Use `sync.WaitGroup` for goroutines
- Use `sync.Mutex` or `sync.RWMutex` for shared state
- Use channels for communication

### Testing

- **TDD First**: 所有代码必须先写测试，再进行开发（测试驱动开发）
- 所有代码对接前必须先通过测试
- Use table-driven tests
- Test edge cases and errors
- Descriptive names: `TestDialTimeout`
- Keep tests in `*_test.go` in same package
- Use subtests

```go
func TestPortMapping(t *testing.T) {
    tests := []struct {
        name     string
        local    uint16
        remote   uint16
        wantErr bool
    }{
        {"valid", 8080, 80, false},
        {"invalid_port", 0, 80, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test logic
        })
    }
}
```

## Project Structure

```
portforward-premium-go/
├── cmd/              # Entry points
├── internal/         # Private code
│   ├── config/       # Configuration
│   ├── proxy/        # Port forwarding
│   ├── server/       # Server implementations
│   └── transport/    # Transport layer
├── pkg/              # Reusable packages
├── go.mod
└── go.sum
```

## 技术栈

### 前端技术

- **框架**: Vite + Vue3 + Vue-Router
- **状态管理**: Pinia
- **UI格式**: TSX（必须使用 TSX 格式的 Vue 代码）
- **UI风格**: 简洁风格，参考苹果公司设计，使用 Tailwind CSS
- **设计原则**: 极简主义、大量留白、圆角、细腻的阴影、灰阶配色

### 后端技术

- **语言**: Go
- **Web框架**: Gin
- **RPC框架**: gRPC
- **数据库**: SQLite

## Common Patterns

### Graceful Shutdown

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

go func() {
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, os.Interrupt)
    <-sigCh
    cancel()
}()
```

### Logging

- Use structured logger (`zap`, `zerolog`, `slog`)
- Don't log passwords, tokens, or secrets

## TODO 执行清单

项目使用 `TODOLIST.md` 作为 opencode 的执行清单。每个任务项都必须在 `TODOLIST.md` 中标记为 `in_progress` 后才能开始开发。

### 执行流程

1. **查看清单**: 读取 `TODOLIST.md` 了解待办任务
2. **标记进行中**: 将选中的任务标记为 `- [ ]` → `- [x]` (实际是标记为进行中状态)
3. **执行开发**: 按照任务要求进行开发
4. **完成标记**: 任务完成后更新清单状态
5. **提交代码**: 每次修改都必须提交 commit

### Phase 优先级

按照以下顺序执行：
1. Phase 1: 基础 TCP 隧道
2. Phase 2: 配置管理
3. Phase 3: UI/控制面

> **注意**: UI 只实现 Web UI，不需要 TUI/CUI

## Skills

### Project-specific skills

- **portforward**: 端口转发相关开发
- **tcp-tunnel**: TCP 隧道开发
- **vue-tsx**: Vue TSX 组件开发
- **tailwind**: Tailwind CSS 样式开发
