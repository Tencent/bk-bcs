### 描述

查询集群节点组列表

查询指定集群下所有节点组（NodeGroup）的列表，包含每个节点组的配置和当前副本数。 适用于需要了解集群节点自动扩缩容配置或查找特定节点组的场景。 需要提供 clusterID 路径参数。 返回节点组列表，包含名称、最小/最大节点数、当前节点数和实例类型。

### 请求方法与路径

`GET /clustermanager/v1/clusters/{clusterID}/nodegroups`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |
| enableFilter | query | boolean | 否 | 是否启用过滤 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/nodegroups' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
