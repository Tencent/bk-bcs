### 描述

回收节点组中的节点，使用query参数指定需要清理的节点

指定IP地址从节点组中移除，也从集群中移除，并清理资源回收节点。该接口为异步接口，当该接口正常返回时，仅能确认清理任务正常创建，不能保证节点清理已经完成，如果需要确认进度，需要通过返回的Task...。适用于 Agent 需要执行写操作或修改资源的场景。需要提供必要的路径参数和请求体。返回结果可用于判断操作是否成功。

### 请求方法与路径

`DELETE /clustermanager/v2/nodegroup/{nodeGroupID}/groupnode`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |
| clusterID | query | string | 否 | clusterID. 集群ID |
| nodes | query | string | 否 | nodes. 需要清理回收的IP列表，使用','分割 |
| operator | query | string | 否 | operator. 操作者 |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v2/nodegroup/{nodeGroupID}/groupnode' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
