### 描述

更新ClusterAutoscalingOption使用的资源池，主要应用于自研云便于产品记忆上次用户使用的资源池

### 请求方法与路径

`PUT /clustermanager/v1/autoscalingoption/{clusterID}/providers/{provider}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |
| provider | path | string | 是 | 资源池提供方 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/autoscalingoption/{clusterID}/providers/{provider}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
