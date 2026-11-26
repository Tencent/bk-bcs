### 描述

查询任务详情

查询指定操作任务的完整执行详情，包括每个步骤的状态、日志和错误信息。 适用于需要了解某个异步任务（如集群创建）当前执行到哪一步或排查任务失败原因的场景。 需要提供 taskID 路径参数。 返回任务的所有步骤列表，包含每步的名称、状态、开始/结束时间和错误消息。

### 请求方法与路径

`GET /clustermanager/v1/task/{taskID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| taskID | path | string | 是 | 任务 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task/{taskID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
