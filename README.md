# notify-hub

题25：多租户消息通知中心引擎（纯本地 CLI，不发送真实网络请求）。

## 功能

读取三份输入，执行「模板渲染 → 通道路由校验 → 令牌桶限流」流水线，输出
发送计划与统计：

- `-req`：通知请求 JSONL，每行
  `{"tenant","channel","user","template","vars":{...}}`
- `-templates`：模板文件，每行 `key=text`，占位符为 `{{var}}`
- `-config`：租户配置 CSV（表头 `tenant,rate_per_min,channels`，
  channels 用 `|` 分隔多个通道）

处理规则：

- 模板引用了不存在的变量 → 该请求失败，错误信息列出缺失变量名
- 租户未开通该通道 / 未知租户 → 该请求失败
- 超出租户令牌桶（rate_per_min 个/分钟，窗口内按租户共享桶）→ dropped 计数

## 构建与运行

```sh
go build -o notify-hub .
./notify-hub -req example/requests.jsonl -templates example/templates.txt -config example/tenants.csv
```

缺少任一 flag 打印 usage 并退出码 2；文件或解析错误退出码 1。

## 布局

- `internal/template`：模板加载与 `{{var}}` 渲染
- `internal/route`：租户配置加载、租户查找、通道路由校验
- `internal/quota`：令牌桶限流与全流程 PlanRendered

## 许可

MIT，见 LICENSE。
