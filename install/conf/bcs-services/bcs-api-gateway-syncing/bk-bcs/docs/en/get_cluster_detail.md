### Description

Get cluster details

### Method and Path

`GET /clustermanager/v1/cluster/{clusterID}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |
| cloudInfo | query | boolean | No | Get the associated cloud cluster information, from the database by default |
| projectId | query | string | No | Project ID; a shared cluster is treated as a standalone cluster in its own project |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "clusterID": "BCS-K8S-00000",
        "clusterName": "test-cluster",
        "projectID": "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx",
        "provider": "tencentCloud",
        "region": "ap-guangzhou",
        "status": "RUNNING"
    },
    "extra": {},
    "web_annotations": {
        "perms": null
    }
}
```
