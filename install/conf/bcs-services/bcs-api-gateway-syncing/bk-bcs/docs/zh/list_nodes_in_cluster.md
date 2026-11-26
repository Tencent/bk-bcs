### 描述

查询集群所有节点列表

查询指定集群内所有节点的基本信息列表，包含节点 IP 和状态。 适用于需要快速枚举集群节点 IP 列表或统计节点数量的场景。 需要提供 clusterID 路径参数，可选填额外过滤条件。 返回所有节点的 IP、状态和所在可用区信息。

### 请求方法与路径

`GET /clustermanager/v1/cluster/{clusterID}/node`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |
| region | query | string | 否 | 地域信息 |
| vpcID | query | string | 否 | VPC ID |
| nodeGroupID | query | string | 否 | 节点组ID |
| instanceType | query | string | 否 | 机型信息 |
| status | query | string | 否 | 状态过滤条件 |
| offset | query | integer | 否 | 分页偏移量 |
| limit | query | integer | 否 | 每页数量 |
| showPwd | query | boolean | 否 | 是否显示密码 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
