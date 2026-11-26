### 描述

查询 Release 关联 Pod 列表

查询指定 Helm Release 下所有关联 Pod 的信息，支持根据时间戳过滤。 适用于需要检查 Release 部署后 Pod 运行状态或定位 Pod 异常的场景。 需要提供项目编码、集群 ID、命名空间和 Release 名称，可通过 after 参数只返回指定时间后创建的 Pod。 返回 Pod 列表，包含 Pod 名称、状态及所在节点等信息。

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/pods`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |
| after | query | integer | 否 | 筛选该时间戳之后的 Pod，Unix 时间戳（秒） |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/pods' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
