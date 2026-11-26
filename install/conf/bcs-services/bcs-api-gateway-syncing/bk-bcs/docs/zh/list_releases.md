### 描述

获取 release 列表

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/releases`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| clusterID | path | string | 是 | 集群 ID |
| namespace | query | string | 否 | 指定命名空间查询，默认全部命名空间 |
| name | query | string | 否 | Release 名称过滤，支持正则表达式 |
| page | query | integer | 否 | 页数 |
| size | query | integer | 否 | 每页数量 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/releases' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "page": 0,
        "size": 0,
        "total": 1,
        "data": [
            {
                "name": "name",
                "namespace": "namespace",
                "revision": 1,
                "status": "deployed",
                "chart": "nginx",
                "appVersion": "0.0.1",
                "updateTime": "2022-11-18 16:17:45",
                "chartVersion": "0.0.1",
                "createBy": "admin",
                "updateBy": "admin",
                "message": "Install complete",
                "repo": "projecttest",
                "projectCode": "projecttest",
                "clusterID": "BCS-K8S-00000"
            }
        ]
    },
    "requestID": "92127d0f-b3ab-4e87-85b0-60166ef1412f"
}
```
