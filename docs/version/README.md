# cocola-ci-operator Version Roadmap

本目录记录 `cocola-ci-operator` 分阶段复刻 `gydev-ci-operator` 的实现计划。

硬性要求：每个版本都必须能成功运行在 Kubernetes 中，并且有对应 sample 可以验收。

## 版本列表

| 版本 | 主题 | 文档 |
| --- | --- | --- |
| v0.1.0 | DeployWebService 单服务部署基线 | [v0.1.0.md](./v0.1.0.md) |
| v0.2.0 | VersionDeployment + Revision 基础部署 | [v0.2.0.md](./v0.2.0.md) |
| v0.3.0 | BusinessEnv 与环境公共配置 | [v0.3.0.md](./v0.3.0.md) |
| v0.4.0 | VersionDeployment 组件依赖编排 | [v0.4.0.md](./v0.4.0.md) |
| v0.5.0 | Web 组件自动创建 Service | [v0.5.0.md](./v0.5.0.md) |
| v0.6.0 | 主/开发版本服务命名与 HTTPRoute 路由 | [v0.6.0.md](./v0.6.0.md) |
| v0.7.0 | GitLab + Tekton 构建集成 | [v0.7.0.md](./v0.7.0.md) |
| v0.8.0 | 跳过重复构建 | [v0.8.0.md](./v0.8.0.md) |
| v0.9.0 | 更新部署与 redeployCheck | [v0.9.0.md](./v0.9.0.md) |
| v0.10.0 | 强制重部署 annotation | [v0.10.0.md](./v0.10.0.md) |
| v0.11.0 | RevisionSnapshot 快照 | [v0.11.0.md](./v0.11.0.md) |
| v0.12.0 | 单组件回滚 | [v0.12.0.md](./v0.12.0.md) |
| v0.13.0 | 删除清理与 finalizer | [v0.13.0.md](./v0.13.0.md) |
| v0.14.0 | Admission Webhook 校验 | [v0.14.0.md](./v0.14.0.md) |
| v0.15.0 | Helm 安装包 | [v0.15.0.md](./v0.15.0.md) |
| v1.0.0 | 完整复刻验收 | [v1.0.0.md](./v1.0.0.md) |

## 每个版本的统一完成标准

1. `make manifests generate` 成功。
2. `make test` 成功，或明确记录失败原因。
3. controller manager 镜像可以构建并运行。
4. `make deploy IMG=<image>` 后 Pod 正常 Ready。
5. `config/samples` 中有该版本可验收的示例资源。
6. 文档中记录安装命令、验收命令、清理命令。
7. 提交只包含本版本能力，不混入下一版本功能。

## VersionDeployment API 说明规则

每个版本如果修改 `VersionDeployment` 的 API 定义，必须在该版本文档中提供 `VersionDeployment API 变化` 小节，写清楚新增字段、字段含义和 YAML 示例。

## 推荐验证命令

```bash
export IMG=<registry>/cocola-ci-operator:<version>
make manifests generate
make test
make docker-build docker-push IMG=$IMG
make deploy IMG=$IMG
kubectl get pods -n cocola-ci-operator-system
kubectl apply -k config/samples/
```

