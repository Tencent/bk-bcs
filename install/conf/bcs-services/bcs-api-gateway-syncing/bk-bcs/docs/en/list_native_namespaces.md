### Description

List namespaces of a cluster

### Method and Path

`GET /bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/native/namespaces`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | Yes | Project ID or project code |
| clusterID | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/native/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": [
        {
            "uid": "c4eb240e-1234-1234-1234-6c41580839dc",
            "name": "ieg-testproject-test",
            "status": "Active",
            "createTime": "2022-09-01 02:58:19",
            "projectID": "xxxxxc8b5de5440a887a1c5126cxxxxx",
            "projectCode": "testproject"
        }
    ],
    "requestID": "9f5eb04c2cb1436cae9af75c4a43bd6f",
    "web_annotations": null
}
```
