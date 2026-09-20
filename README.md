# covetrol

covetrol 是一个用 Go 从零构建的轻量容器编排实验，沿着“容器运行时 → Pod 节点代理 → 控制循环 → Service 转发”逐层实现：

- `covet`：Linux 下基于 namespace、cgroup、rootfs、veth 的容器运行时，提供容器生命周期、exec、挂载和共享网络 namespace 能力。
- `covelet`：节点侧 Pod 管理器，负责 infra container、共享 netns、Pod 状态持久化和故障清理。
- `covet-controller`：本地 ReplicaSet 控制器，按 selector 维护期望 Pod 数量，将 spec/status 落盘，并通过 `run` 命令周期性恢复和 reconcile 已保存工作负载。
- `covet-proxy`：按 selector 发现 Running Pod endpoint，提供 round-robin 转发、连接级 endpoint 刷新、失效 endpoint 重试和 context 驱动的优雅停止。

每个组件都提供独立 CLI、示例 YAML 和 smoke test；GitHub Actions 会执行全仓库测试与静态检查。
