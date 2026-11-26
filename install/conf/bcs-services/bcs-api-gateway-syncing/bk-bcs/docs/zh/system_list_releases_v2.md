### 描述

查询集群 Release 列表 V2

分页查询指定集群下所有 Helm Release 的概要信息（V2 版本），支持按命名空间和 Release 名称过滤。 功能与 V1 版本相同，但返回格式有所增强，建议优先使用此版本。 需要提供项目编码和集群 ID，可选填命名空间、名称、分页参数进行过滤。 返回分页的 Release 列表，每条包含 Release 名称、状态、Chart 版本和更新时间。（应用态）

### 请求方法与路径

`GET /system/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/v2/releases`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | query | string | 否 | 命名空间，用于过滤指定命名空间下的 Release |
| name | query | string | 否 | Release 名称，用于过滤 |
| page | query | integer | 否 | 页码 |
| size | query | integer | 否 | 每页数量 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/v2/releases' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
