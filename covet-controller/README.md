# covet-controller

`covet-controller` 是 `covetrol` 中的最小控制循环组件。当前版本支持通过本地 `ReplicaSet` yaml 驱动 `covelet` 创建、缩容和删除 Pod。

控制器会把 ReplicaSet spec/status 持久化到 `.covetrol/controllers/replicasets/`，可以通过 `run` 命令周期性扫描并恢复所有已保存的工作负载；单个工作负载 reconcile 失败不会停止后续周期。

当前命令：

- `covet-controller apply -f <replicaset.yaml>`
- `covet-controller get rs <name>`
- `covet-controller reconcile <name>`
- `covet-controller run [-interval 2s]`
- `covet-controller delete rs <name>`

也可以直接跑 smoke test：

```bash
sudo ROOTFS_PATH=/tmp/covet-rootfs ./covet-controller/scripts/smoke_test_controller.sh
```
