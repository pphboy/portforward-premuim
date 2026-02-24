# Portforward-premium-go Requirements

敏捷 -> VibeCoding

设计 -> VibeCoding, OpenCode， Trae

## 需求

实现一个 TCP 端口转发（Port Forwarding）系统，包含以下组件：

### 系统架构

```
[Browser] ---> [Proxy Server] <--TCP Tunnel--> [Proxy Client] ---> [Target Service]
             192.168.1.1                              0.0.0.0
```

### 核心功能

1. **Proxy Server (VPS)**
   - 监听指定端口，接受外部请求
   - 启动时打印连接信息
   - 将请求通过 TCP 隧道转发到 Proxy Client
   - 最简 TCP 连接，不加密（V1 版本）

2. **Proxy Client**
   - 添加/删除端口映射配置
   - 主动连接 Proxy Server 建立 TCP 隧道
   - 配置映射路径：`192.168.1.1:7701 -> 0.0.0.0:7701`
   - 将来自 Server 的流量转发到本地服务

3. **Browser/User**
   - 访问 `192.168.1.1:7071` 实际访问到内网服务

### 数据结构

```go
type HostConfig struct {
	PortMappingList []PortMapping
}

type PortMapping struct {
	HostPort   uint32  // 代理服务器端口 (如 7701)
	ExportPort uint32  // 目标端口 (如 80)
	Comment    string
	UpdatedAt  string
	CreatedAt  string
}

type RemoteHostServer struct {
	IP        string  // 代理服务器 IP
	Port      uint32  // 代理服务器端口
	Comment   string
	UpdatedAt string
	CreatedAt string
}
```

## 设计TODO

- [ ] CLI 控制界面（TUI）
- [ ] 端口映射管理列表 UI
- [ ] 远程主机配置弹窗
- [ ] 端口配置详情弹窗（创建/编辑）
- [ ] 端口连通性测试功能
- [ ] vps服务器的连接配置，最简的tcp，不加密
- [ ] tcp转发隧道的demo
- [x] hostconfig数据结构
- [x] vpsconfig数据结构

## UI/UX 设计

### 配色方案
- 灰阶主题：纯白背景，组件使用不同深浅的灰色
- 黑色边框线条，纤细（1px）

### 主界面：端口映射管理列表

#### 顶部操作栏
- **左侧按钮组**：
  - "创建" 按钮：新增端口映射
  - "远程主机配置" 按钮：设置目标服务器
- **右侧状态显示**：
  - 显示当前连接的远程服务器信息：`remote_server: 192.168.xxx.xx`

#### 数据表格
| 主机端口 | 暴露端口 | 备注 | 创建时间/修改时间 | 操作 |
|---------|---------|------|------------------|------|
| 9090    | 8080    | -    | -                | 删除/修改 |

#### 操作列
- 删除按钮
- 修改按钮

### 弹窗/模态框 A：端口配置详情

#### 输入字段
- **PortHost**：主机端口（数字输入）
- **ExportHost**：暴露端口（数字输入）
- **Comment**：备注（字符串输入）

#### 底部控制按钮
- **保存 (Save)**：确认保存
- **测试 (Test)**：测试端口连通性
- **取消 (Cancel)**：放弃并关闭

### 弹窗/模态框 B：远程主机配置

#### 输入字段
- **IP**：远程服务器 IP 地址
- **Port**：远程服务器端口

#### 底部控制按钮
- **保存 (Save)**：确认保存
- **测试 (Test)**：测试连接
- **取消 (Cancel)**：放弃并关闭

### 交互逻辑

1. 用户首先配置"远程主机"（IP + Port）
2. 配置成功后，点击"创建"添加端口映射规则
3. 规则显示在上方的表格中
4. 可对规则进行删除/修改操作

## 实现计划

### Phase 1: 基础 TCP 隧道

1. Proxy Server 监听端口，接受连接
2. Proxy Client 主动连接 Server
3. 建立双向 TCP 隧道
4. 实现端口映射转发

### Phase 2: 配置管理

1. 添加端口映射
2. 删除端口映射
3. 持久化配置

### Phase 3: UI/控制面

1. CLI 控制界面
2. Web UI（可选）
