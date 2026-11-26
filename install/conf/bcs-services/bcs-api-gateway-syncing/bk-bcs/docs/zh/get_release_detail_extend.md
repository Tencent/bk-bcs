### 描述

查询 Release 扩展资源信息

查询指定 Helm Release 的扩展资源信息，包括 Ingress、Service、Secret 等关联资源。 适用于需要了解 Release 对外暴露的服务入口或敏感配置的场景。 需要提供项目编码、集群 ID、命名空间和 Release 名称。 返回扩展资源的详细配置，可用于网络访问排查。

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/expend`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/expend' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
