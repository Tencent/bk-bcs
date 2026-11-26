### Description

List charts

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| repoName | path | string | Yes | Helm repository name |
| page | query | integer | No | Page number |
| size | query | integer | No | Number of items per page |
| name | query | string | No | Chart name, supports fuzzy search |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/repos/{repoName}/charts' \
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
