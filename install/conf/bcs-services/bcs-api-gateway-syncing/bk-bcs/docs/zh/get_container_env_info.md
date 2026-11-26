### 描述

获取指定 Pod 下单个容器环境变量信息

### 请求方法与路径

`GET /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/namespaces/{namespace}/workloads/pods/{podName}/containers/{containerName}/env_info`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间 |
| podName | path | string | 是 | Pod 名称 |
| containerName | path | string | 是 | 容器名称 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/namespaces/{namespace}/workloads/pods/{podName}/containers/{containerName}/env_info' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
