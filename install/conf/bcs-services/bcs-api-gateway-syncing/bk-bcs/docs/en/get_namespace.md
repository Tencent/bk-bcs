### Description

Get namespace details

Query the details of a namespace in the specified cluster, including resource quota, labels, annotations, and variable configuration. Suitable for checking the current quota usage of a namespace or viewing its metadata. Three path parameters are required: project code, cluster ID, and namespace name. Returns the namespace quota (quota/used), CPU and memory usage, and labels and annotations.

### Method and Path

`GET /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace name |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
