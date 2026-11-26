### 描述

查询 Release 资源部署状态

查询指定 Helm Release 下所有 Kubernetes 资源的部署状态，Workload 类资源额外返回 Pod 运行状态。 适用于需要快速了解 Release 整体健康情况或定位某类资源未就绪问题的场景。 需要提供项目编码、集群 ID、命名空间和 Release 名称。 返回资源列表，每条记录包含资源类型、名称和当前状态。

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/status`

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
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/status' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
