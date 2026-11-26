### Description

List namespaces of a cluster

Query all namespaces created in a cluster of the specified project, including quota usage and labels. Suitable for enumerating all available namespaces in a cluster or finding a specific namespace. The project code (projectCode) and cluster ID (clusterID) are required, both as path parameters. Returns the list of namespaces, each with name, status, resource quota, and usage.

### Method and Path

`GET /bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/clusters/{clusterID}/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
