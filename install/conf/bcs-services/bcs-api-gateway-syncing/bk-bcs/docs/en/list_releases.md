### Description

List releases

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/releases`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | query | string | No | Namespace to query; all namespaces by default |
| name | query | string | No | Filter by release name, supports regular expressions |
| page | query | integer | No | Page number |
| size | query | integer | No | Number of items per page |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/releases' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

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
