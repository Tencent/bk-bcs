### 描述

获取 chart versions 列表

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| repoName | path | string | 是 | Helm 仓库名称 |
| name | path | string | 是 | 目标名称（仓库、Chart、Release 或集群组件，取决于接口路径） |
| page | query | integer | 否 | 页数 |
| size | query | integer | 否 | 每页数量 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "page": 1,
        "size": 1000,
        "total": 2,
        "data": [
            {
                "name": "nginx",
                "version": "0.0.2",
                "appVersion": "0.0.2",
                "description": "A Helm chart",
                "createBy": "admin",
                "updateBy": "admin",
                "createTime": "2022-11-18T16:05:33.758",
                "updateTime": "2022-11-18T16:05:33.758"
            },
            {
                "name": "nginx",
                "version": "0.0.1",
                "appVersion": "0.0.1",
                "description": "A Helm chart",
                "createBy": "admin",
                "updateBy": "admin",
                "createTime": "2022-11-17T12:06:02.107",
                "updateTime": "2022-11-17T12:06:02.107"
            }
        ]
    },
    "requestID": "0eb1451a-19d0-4002-bd26-a634af5f59e2"
}
```
