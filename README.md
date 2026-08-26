# Model Registry Service

纯Go机器学习模型注册与评估治理服务，管理模型族、不可变版本、特征契约、评估指标、审批、部署候选、退役和影响范围。

## 本地运行

```bash
go run ./cmd/server
```

命令需在项目根目录执行，也可从任意目录运行`./scripts/run.sh`。默认监听`:8096`；`CONFIG_FILE`可选择YAML配置，`SERVER_ADDR`等环境变量在文件配置之后覆盖。默认内存适配器支持无外部依赖验证；Repository、ArtifactStore、Evaluator、SignatureVerifier和EventBus接口可替换为PostgreSQL、Redis和企业基础设施。

## 主流程

1. `POST /v1/models`创建模型族。
2. `POST /v1/models/{id}/versions`注册不可变语义版本和特征契约。
3. `POST /v1/versions/{id}/evaluations`上报带签名的指标结果。
4. `POST /v1/versions/{id}/approve`按阈值审批。
5. `GET /v1/candidates?model_id=...`查询冠军和候选。
6. `POST /v1/versions/{id}/retire`退役版本，`GET /v1/versions/{id}/impact`查询影响范围。

治理接口还提供`POST /v1/versions/{id}/reject`、`POST /v1/versions/{id}/rollback`、`POST /v1/contracts/validate`和`POST /v1/models/events/replay?model_id=...`。

包含OpenAPI、迁移、部署文件、结构化日志、HTTP中间件、YAML/环境变量配置、健康/就绪/指标端点和优雅关闭。
