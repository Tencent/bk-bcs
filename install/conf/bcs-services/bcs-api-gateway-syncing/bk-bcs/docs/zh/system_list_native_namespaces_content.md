### 描述

查询原生 K8s 命名空间内容

查询指定集群的原生 Kubernetes 命名空间完整内容（Namespace 资源对象）。 适用于需要获取原始 Namespace YAML/JSON 配置或查看 K8s 原生元数据的场景。 需要提供项目 ID 或项目编码（projectIDOrCode）和集群 ID 两个路径参数。 返回原生 Kubernetes Namespace 对象列表，包含 metadata、spec 和 status 完整字段。（应用态）

### 请求方法与路径

`GET /system/bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/api/v1/namespaces`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | 是 | 项目 ID 或英文名 |
| clusterID | path | string | 是 | 集群 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/api/v1/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
