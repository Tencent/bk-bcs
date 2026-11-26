### 描述

容器磁盘写入量

### 请求方法与路径

`GET /monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/{pod}/containers/{container}/disk_write_total`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterId | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间 |
| pod | path | string | 是 | Pod 名称 |
| container | path | string | 是 | 容器名称 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/monitor/api/metrics/projects/{projectCode}/clusters/{clusterId}/namespaces/{namespace}/pods/{pod}/containers/{container}/disk_write_total' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
