### Description

List of node pools

### Method and Path

`GET /clustermanager/v1/nodegroup`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| name | query | string | No | Node pool name |
| clusterID | query | string | No | BCS cluster ID of the node pool |
| region | query | string | No | Region of the node pool |
| projectID | query | string | No | Project ID of the node pool |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
  "code": 0,
  "message": "success",
  "result": true,
  "data": [
    {
      "nodeGroupID": "BCS-ng-xxxxxxxx",
      "name": "test-nodegroup",
      "clusterID": "BCS-K8S-00000",
      "region": "ap-guangzhou",
      "enableAutoscale": true,
      "autoScaling": {
        "autoScalingID": "asg-xxxxxxxx",
        "minSize": 0,
        "maxSize": 10,
        "desiredSize": 1,
        "subnetIDs": [
          "subnet-xxxxxxxx"
        ]
      },
      "nodeOS": "TencentOS Server 3.1",
      "creator": "admin",
      "updater": "admin",
      "createTime": "2026-01-01T00:00:00+08:00",
      "updateTime": "2026-01-01T00:00:00+08:00",
      "projectID": "xxx",
      "provider": "tencentCloud",
      "status": "RUNNING",
      "cloudNodeGroupID": "np-xxxxxxxx",
      "nodeGroupType": "normal",
      "nodeTemplate": {},
      "area": {
        "bkCloudID": 0,
        "bkCloudName": "Default Area"
      }
    }
  ]
}
```
