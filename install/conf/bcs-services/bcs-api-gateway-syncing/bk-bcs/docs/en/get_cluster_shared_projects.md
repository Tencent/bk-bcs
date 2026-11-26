### Description

Get the projects a cluster is shared with

Query the sharing configuration of the specified cluster, including which projects it is shared with. Suitable for checking the sharing status of a cluster or seeing which projects use it. The clusterID path parameter is required. Returns the list of shared projects, including project ID and sharing permission configuration.

### Method and Path

`GET /clustermanager/v1/cluster/{clusterID}/sharedprojects`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}/sharedprojects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
