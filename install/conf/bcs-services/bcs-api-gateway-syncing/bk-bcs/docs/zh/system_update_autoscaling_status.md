### 描述

开启/关闭集群弹性扩缩容（应用态）

### 请求方法与路径

`PUT /system/clustermanager/v1/autoscalingoption/{clusterID}/status`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| enable | boolean | 否 | 是否开启集群扩缩容 |
| updater | string | 否 | 更新人 |
| provider | string | 否 | 所属云provider |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/autoscalingoption/{clusterID}/status' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "enable": false,
  "updater": "",
  "provider": ""
}'
```
