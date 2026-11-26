### 描述

跳过当前失败Task

针对失败的任务, 进行跳过操作. 跳过操作仅操作当前失败任务且从下一步开始执行, 任务之间有相互依赖不建议跳过。适用于 Agent 需要执行写操作或修改资源的场景。需要提供必要的路径参数和请求体。返回结果可用于判断操作是否成功。

### 请求方法与路径

`PUT /clustermanager/v1/task/{taskID}/skip`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| taskID | path | string | 是 | 任务 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| updater | string | 是 | 任务跳过的发起人 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task/{taskID}/skip' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "updater": ""
}'
```
