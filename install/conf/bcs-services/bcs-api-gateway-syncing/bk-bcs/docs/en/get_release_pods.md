### Description

List pods of a release

Query information about all pods associated with the specified Helm release, with optional filtering by timestamp. Suitable for checking pod status after a release is deployed or locating abnormal pods. The project code, cluster ID, namespace, and release name must be provided; use the after parameter to return only pods created after the specified time. Returns the list of pods, including pod name, status, and node.

### Method and Path

`GET /helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/pods`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectCode | path | string | Yes | Project code |
| clusterID | path | string | Yes | Cluster ID |
| namespace | path | string | Yes | Namespace name |
| name | path | string | Yes | Target name (repository, chart, release, or cluster add-on, depending on the API path) |
| after | query | integer | No | Return pods created after this timestamp, Unix timestamp (seconds) |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/helmmanager/v1/projects/{projectCode}/clusters/{clusterID}/namespaces/{namespace}/releases/{name}/pods' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
