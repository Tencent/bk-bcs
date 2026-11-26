### Description

Get native K8s namespaces

Query the complete native Kubernetes namespaces (Namespace resource objects) of the specified cluster. Suitable for obtaining the raw Namespace YAML/JSON configuration or viewing native K8s metadata. Two path parameters are required: project ID or project code (projectIDOrCode) and cluster ID. Returns the list of native Kubernetes Namespace objects with complete metadata, spec, and status fields. (App-only)

### Method and Path

`GET /system/bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/api/v1/namespaces`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectIDOrCode | path | string | Yes | Project ID or project code |
| clusterID | path | string | Yes | Cluster ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects/{projectIDOrCode}/clusters/{clusterID}/api/v1/namespaces' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
