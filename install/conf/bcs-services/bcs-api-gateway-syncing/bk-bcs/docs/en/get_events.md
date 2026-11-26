### Description

Query cluster events

### Method and Path

`GET /clusterresources/api/v1/projects/{project_code}/clusters/{cluster_id}/events`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |
| cluster_id | path | string | Yes | Cluster ID |
| env | query | string | No | Event environment, k8s for K8S clusters |
| kind | query | string | No | Filter by resource type, such as Pod or Deployment, separated by commas |
| level | query | string | No | Filter by event level, such as Normal or Warning, separated by commas |
| component | query | string | No | Filter by event source component, separated by commas |
| type | query | string | No | Filter by event type, separated by commas |
| extraInfo.namespace | query | string | No | Filter by namespace, separated by commas; required for shared clusters |
| extraInfo.name | query | string | No | Filter by resource name, separated by commas |
| extraInfo.kind | query | string | No | Filter by resource type (kind in extraInfo), separated by commas |
| timeBegin | query | integer | No | Start time, Unix timestamp in seconds |
| timeEnd | query | integer | No | End time, Unix timestamp in seconds |
| offset | query | integer | No | Pagination offset |
| length | query | integer | No | Maximum number of records to return |
| field | query | string | No | Fields to return, separated by commas; all fields are returned if not specified |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/api/v1/projects/{project_code}/clusters/{cluster_id}/events' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
    "result": true,
    "code": 0,
    "message": "success",
    "data": [
        {
            "env": "k8s",
            "kind": "Pod",
            "level": "Warning",
            "component": "kubelet",
            "type": "BackOff",
            "describe": "Back-off restarting failed container",
            "clusterId": "BCS-K8S-00000",
            "eventTime": "2026-01-01T00:00:00Z",
            "extraInfo": {
                "name": "nginx-7d9c6b5f4-abcde",
                "namespace": "default",
                "kind": "Pod"
            }
        }
    ],
    "total": 1
}
```
