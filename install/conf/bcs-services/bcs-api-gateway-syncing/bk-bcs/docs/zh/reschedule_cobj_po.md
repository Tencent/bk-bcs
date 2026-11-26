### 描述

重新调度自定义资源下属的 Pod（仅 GameDeployment, GameStatefulSet 可用）

### 请求方法与路径

`PUT /clusterresources/v1/projects/{projectID}/clusters/{clusterID}/crds/{CRDName}/custom_objects/{cobjName}/reschedule`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectID | path | string | 是 | 项目 ID |
| clusterID | path | string | 是 | 集群 ID |
| CRDName | path | string | 是 | CRD 名称 |
| cobjName | path | string | 是 | 自定义资源名称 |

### 调用示例

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{projectID}/clusters/{clusterID}/crds/{CRDName}/custom_objects/{cobjName}/reschedule' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
