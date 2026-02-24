# TODO - Portforward-premium-go

## Phase 1: 基础 TCP 隧道

- [ ] Proxy Server 监听端口，接受连接
- [ ] Proxy Client 主动连接 Server
- [ ] 建立双向 TCP 隧道
- [ ] 实现端口映射转发
- [ ] vps服务器的连接配置，最简的tcp，不加密
- [ ] tcp转发隧道的demo

## Phase 2: 配置管理

- [ ] 添加端口映射
- [ ] 删除端口映射
- [ ] 持久化配置

## Phase 3: UI/控制面

- [ ] CLI 控制界面（TUI）
- [ ] 端口映射管理列表 UI
- [ ] 远程主机配置弹窗
- [ ] 端口配置详情弹窗（创建/编辑）
- [ ] 端口连通性测试功能
- [ ] Web UI（可选）

## 已完成

- [x] hostconfig数据结构
- [x] vpsconfig数据结构
