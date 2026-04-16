# 二开部署与使用说明

这个 fork 基于上游 `Sub2API v0.1.112`，增加了一套 API Key 自助查询工作流。

## 当前二开内容

- 公共自助查询页：`/key-usage`
- `/v1/usage` 会返回：
  - API Key 元数据
  - 最近调用记录
  - 模型统计
- 浏览器本地保存多把 Key，方便再次查询
- 查询页直接提供：
  - `使用密钥`
  - `导入 CCS`
- 查询 `/v1/usage` 不会刷新 `last_used_at`
- 到期时间按自然日显示，并精确到分钟

## 终端用户如何使用

用户直接访问：

- `https://你的域名/key-usage`

基本流程：

1. 粘贴 API Key
2. 点击 `查询`
3. 查看额度、模型统计、最近调用记录
4. 点击 `使用密钥` 打开内置教程/使用说明
5. 点击 `导入 CCS` 生成 CCS deep link

补充说明：

- 已保存的 Key 只保存在当前浏览器
- 这个页面不需要单独端口，仍然走同一个站点服务

## 如何部署这个 fork

这个 fork 必须按“自定义镜像”来部署。不要依赖后台的一键在线更新，因为那会把你的二开代码覆盖成官方 release 二进制。

推荐流程：

1. 尽量在生产机之外构建镜像
2. 把镜像推送或传到生产机
3. 修改部署配置里的镜像 tag
4. 重建 `sub2api` 容器

构建示例：

```bash
docker build \
  --build-arg VERSION=0.1.112 \
  --build-arg COMMIT=f9f57e95 \
  -t your-registry/sub2api:key-usage-0.1.112 .
```

Docker Compose 部署示例：

```bash
# 修改 deploy/docker-compose.yml 或服务器上的 compose 文件
image: your-registry/sub2api:key-usage-0.1.112

docker compose up -d sub2api
```

## 后续如何维护

建议长期维护方式：

1. `upstream` 指向 `Wei-Shaw/sub2api`
2. `origin` 指向你自己的 fork
3. 后续从 upstream 的 release tag 合并或 rebase 到你的二开分支
4. 处理冲突
5. 重新构建自定义镜像
6. 用替换容器的方式部署

升级时重点关注这些二开文件：

- `backend/internal/handler/gateway_handler.go`
- `backend/internal/server/middleware/api_key_auth.go`
- `backend/internal/server/middleware/api_key_auth_test.go`
- `backend/internal/handler/gateway_handler_usage_test.go`
- `frontend/src/views/KeyUsageView.vue`
- `frontend/src/composables/useSavedApiKeys.ts`
- `frontend/src/composables/__tests__/useSavedApiKeys.spec.ts`
- `frontend/src/i18n/locales/en.ts`
- `frontend/src/i18n/locales/zh.ts`

## 运维建议

对于低内存服务器，不要再在生产机上直接跑重型 `docker build` 或测试容器。  
更稳的方式是：

- 在本地或独立构建机完成构建
- 生产机只负责拉镜像与重启容器
