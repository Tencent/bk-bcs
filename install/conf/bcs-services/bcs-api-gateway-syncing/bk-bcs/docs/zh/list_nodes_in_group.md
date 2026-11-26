### 描述

查询节点组内节点列表

查询指定节点组（NodeGroup）内所有节点的列表，包含节点 IP 和当前状态。 适用于需要了解某个节点组实际包含哪些节点实例的场景。 需要提供 nodeGroupID 路径参数。 返回节点列表，包含 IP、状态和实例 ID 等信息。

### 请求方法与路径

`GET /clustermanager/v1/nodegroup/{nodeGroupID}/node`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
