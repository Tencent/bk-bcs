### 描述

查询节点组详情

查询指定集群内某个节点组（NodeGroup）的完整配置，包括扩缩容策略和实例模板。 适用于需要了解节点组的自动扩缩参数或实例配置的场景。 需要提供 nodeGroupID 路径参数。 返回节点组的完整配置，包含扩缩容策略、实例类型和当前节点列表。

### 请求方法与路径

`GET /clustermanager/v1/nodegroup/{nodeGroupID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
