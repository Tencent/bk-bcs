### 描述

查询集群命名空间列表

查询指定项目下某个集群内所有已创建的命名空间，包含配额使用情况和标签信息。 适用于需要枚举集群内所有可用命名空间或查找特定命名空间的场景。 需要提供项目英文编码（projectCode）和集群 ID（clusterID），两者均为路径参数。 返回命名空间列表，每条包含名称、状态、资源配额和使用率等详情。

### 请求方法与路径

`GET /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
