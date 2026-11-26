### 描述

查询任务列表

查询平台操作任务的列表，包含集群创建、节点添加等异步任务的状态信息。 适用于需要跟踪某个操作（如集群创建）的执行进度或查看历史任务的场景。 可通过 clusterID、taskType 等过滤条件筛选特定任务。 返回任务列表，每条包含 taskID、类型、状态和步骤执行详情。

### 请求方法与路径

`GET /clustermanager/v1/task`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | query | string | 否 | 集群ID |
| projectID | query | string | 否 | 项目ID |
| creator | query | string | 否 | 创建者 |
| updater | query | string | 否 | 更新者 |
| taskType | query | string | 否 | 任务类型，如 CreateCluster、AddNodesToCluster 等 |
| status | query | string | 否 | 状态过滤条件 |
| nodeIP | query | string | 否 | 节点IP |
| nodeGroupID | query | string | 否 | 节点组ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
