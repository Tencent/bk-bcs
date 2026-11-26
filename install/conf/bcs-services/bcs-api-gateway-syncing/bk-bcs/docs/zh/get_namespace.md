### 描述

查询单个命名空间详情

查询指定集群下某个命名空间的详细信息，包括资源配额、标签、注解和变量配置。 适用于需要确认命名空间当前配额使用情况或查看命名空间元数据的场景。 需要提供项目英文编码、集群 ID 和命名空间名称三个路径参数。 返回命名空间配额（quota/used）、CPU 和内存使用率以及标签注解信息。

### 请求方法与路径

`GET /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
