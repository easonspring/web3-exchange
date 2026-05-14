# 开发计划

## 模块依赖图

```
account (资金系统) ────┐
                       ├──▶ ledger (账本) ◀─── matching (撮合引擎)
wallet (多链钱包) ─────┘                       │
                                              ▼
                                       price (价格体系)
                                       risk (风控系统)
                                       market (行情)
                                              │
                                              ▼
                                       dex (DEX 模式)
                                            │
                                            ▼
                                     consensus (共识撮合)
```

- **无环依赖**: 每个模块只依赖下层模块的接口，不依赖实现
- **事件解耦**: matching → account/ledger 通过事件总线(Kafka)异步通知
- **接口隔离**: 每个模块在 `internal/<module>/` 下定义接口，实现放在子包

## Phase 1: 基础设施 (当前阶段)

- [ ] 项目骨架与目录结构完成 ✅
- [ ] 核心类型与模块接口定义 ✅
- [ ] 配置系统 ✅
- [ ] 日志工具 ✅
- [ ] Makefile ✅
- [ ] MySQL Schema 设计
- [ ] 单元测试框架
- [ ] CI 流水线

## Phase 2: 资金系统 + 撮合引擎

- [ ] 账户体系实现(现货/合约/资金三级)
- [ ] 余额 CRUD + 乐观锁
- [ ] 资金流转状态机
- [ ] 内存订单簿(跳表/SkipList)
- [ ] 撮合算法实现(Limit/Market/IOC/FOK)
- [ ] 订单生命周期管理
- [ ] 撮合事件发布

## Phase 3-7

详见 `docs/architecture.go` 中的开发计划。

## 启动方式

```bash
# 构建
make build

# 运行
make run

# 测试
make test

# Lint
make lint
```
