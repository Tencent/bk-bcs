### Description

List chart versions

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| repoName | path | string | Yes | Helm repository name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |
| page | query | integer | No | Page number |
| size | query | integer | No | Number of items per page |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts/{name}/versions' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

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
