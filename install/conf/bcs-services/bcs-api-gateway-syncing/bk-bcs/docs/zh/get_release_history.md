### 描述

获取 release 历史记录

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/history`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |
| filter | query | string | 否 | Release 历史记录状态过滤 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/history' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": [
        {
            "revision": 1,
            "name": "nginx",
            "namespace": "default",
            "updateTime": "2022-11-18 16:58:30",
            "description": "Install complete",
            "status": "deployed",
            "chart": "nginx",
            "chartVersion": "0.0.1",
            "appVersion": "0.0.1",
            "values": "enable: true\nenv: {}\nreplicas: 1\ntag: 3.8\n"
        }
    ],
    "requestID": "300c969e-ad23-49c1-a16b-56a47fd106cb"
}
```
