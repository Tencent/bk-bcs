### Description

List cluster releases V2

Query summaries of all Helm releases in the specified cluster with pagination (V2), with optional filtering by namespace and release name. Same functionality as V1 but with an enhanced response format; this version is recommended. The project code and cluster ID are required; namespace, name, and pagination parameters are optional for filtering. Returns a paginated list of releases, each with release name, status, chart version, and update time. (App-only)

### Method and Path

`GET /system/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/v2/releases`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | query | string | No | Namespace, used to filter releases in the specified namespace |
| name | query | string | No | Release name, used for filtering |
| page | query | integer | No | Page number |
| size | query | integer | No | Number of items per page |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/v2/releases' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
