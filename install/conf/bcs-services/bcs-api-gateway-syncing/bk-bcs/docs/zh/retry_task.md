### 描述

重试失败Task

针对失败的任务, 进行重试操作. 重试仅限于失败任务且从当前失败step开始执行。

### 请求方法与路径

`PUT /clustermanager/v1/task/{taskID}/retry`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| taskID | path | string | 是 | 任务 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| updater | string | 是 | 任务重试发起人 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task/{taskID}/retry' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "updater": ""
}'
```
