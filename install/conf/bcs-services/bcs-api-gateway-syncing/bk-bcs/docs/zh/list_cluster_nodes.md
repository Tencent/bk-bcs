### 描述

查询集群节点详情列表

查询指定集群内所有节点的详细信息，包含节点 IP、状态、标签和节点组归属。 适用于需要了解集群节点拓扑或按节点组筛选节点的场景。 需要提供 clusterID 路径参数，可选填额外过滤条件。 返回节点列表，包含 IP、状态、所属节点组和标签信息。

### 请求方法与路径

`GET /clustermanager/v1/clusters/{clusterID}/nodes`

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
| innerIP | query | string | 否 | 节点内网IP |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/nodes' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
