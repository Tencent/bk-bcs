### Description

Get release details

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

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
