### 描述

获取 charts 列表

### 请求方法与路径

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |
| repoName | path | string | 是 | Helm 仓库名称 |
| page | query | integer | 否 | 页数 |
| size | query | integer | 否 | 每页数量 |
| name | query | string | 否 | Chart 名称，支持模糊搜索 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts' \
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
        "total": 4,
        "data": [
            {
                "projectID": "projecttest",
                "repository": "projecttest",
                "type": "HELM",
                "key": "helm://nginx",
                "name": "nginx",
                "latestVersion": "0.0.1",
                "latestAppVersion": "0.0.1",
                "latestDescription": "A Helm chart",
                "createBy": "admin",
                "updateBy": "admin",
                "createTime": "2022-11-16 18:00:06",
                "updateTime": "2022-11-18 16:05:33",
                "projectCode": "projecttest",
                "icon": ""
            }
        ]
    },
    "requestID": "1bce1136-a00e-47ca-b5e4-6b077a8ee7d4"
}
```
