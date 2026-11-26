### 描述

查询 release 详细信息

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | path | string | 是 | 命名空间名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "name": "nginx",
        "namespace": "default",
        "revision": 1,
        "status": "deployed",
        "chart": "nginx",
        "appVersion": "0.0.1",
        "updateTime": "2022-11-18 14:25:12",
        "chartVersion": "0.0.1",
        "values": [
            "a:b"
        ],
        "description": "desc",
        "notes": "notes",
        "args": [
            "--timeout=600s",
            "--wait=true"
        ],
        "createBy": "user",
        "updateBy": "user",
        "message": "",
        "repo": "projecttest"
    },
    "requestID": "f4395621-8249-471a-8b9e-eb75c3f80f16"
}
```
