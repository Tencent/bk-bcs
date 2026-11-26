### 描述

创建 PersistentVolumeClaim

### 请求方法与路径

`POST /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/storages/persistent_volume_claims`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |
| clusterID | path | string | 是 | 集群 ID |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/storages/persistent_volume_claims' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
