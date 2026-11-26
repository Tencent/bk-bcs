### Description

List tasks

Query the list of platform operation tasks, including the status of asynchronous tasks such as cluster creation and node addition. Suitable for tracking the progress of an operation (such as cluster creation) or viewing historical tasks. Tasks can be filtered by conditions such as clusterID and taskType. Returns the list of tasks, each with taskID, type, status, and step execution details.

### Method and Path

`GET /clustermanager/v1/task`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | query | string | No | Cluster ID |
| projectID | query | string | No | Project ID |
| creator | query | string | No | Creator |
| updater | query | string | No | Updater |
| taskType | query | string | No | Task type, such as CreateCluster or AddNodesToCluster |
| status | query | string | No | Status filter |
| nodeIP | query | string | No | Node IP |
| nodeGroupID | query | string | No | Node group ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/task' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
