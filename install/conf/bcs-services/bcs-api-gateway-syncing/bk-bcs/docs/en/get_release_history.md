### Description

Get release history

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/history`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |
| filter | query | string | No | Filter by release history status |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/history' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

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
