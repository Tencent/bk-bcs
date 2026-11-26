### 描述

查询节点组内节点列表 V2

查询指定节点组（NodeGroup）内所有节点的详细信息（V2 版本，返回字段更丰富）。 适用于需要了解节点组内节点实例的详细配置和状态的场景。 需要提供 nodeGroupID 路径参数。 返回节点列表，包含 IP、状态、实例类型和资源配置等详细信息。

### 请求方法与路径

`GET /clustermanager/v2/nodegroup/{nodeGroupID}/node`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |
| output | query | string | 否 | 输出格式 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v2/nodegroup/{nodeGroupID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
