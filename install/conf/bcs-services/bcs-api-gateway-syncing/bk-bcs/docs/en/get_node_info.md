### Description

Get node details

### Method and Path

`GET /clustermanager/v1/node/{nodeIP}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| nodeIP | path | string | Yes | Node internal IP |
| showPwd | query | boolean | No | Whether to show the node password, hidden by default |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/{nodeIP}' \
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
      "nodeID": "ins-xxxxxxxx",
      "innerIP": "127.0.0.1",
      "instanceType": "S5.MEDIUM4",
      "CPU": 2,
      "mem": 4,
      "GPU": 0,
      "status": "RUNNING",
      "zoneID": "ap-guangzhou-3",
      "nodeGroupID": "",
      "clusterID": "BCS-K8S-00000",
      "VPC": "vpc-xxxxxxxx",
      "region": "ap-guangzhou",
      "passwd": "",
      "zone": 100003,
      "deviceID": "",
      "nodeTemplateID": "",
      "nodeType": "CVM",
      "nodeName": "",
      "innerIPv6": "",
      "zoneName": "广州三区",
      "taskID": "",
      "failedReason": "",
      "chargeType": "POSTPAID_BY_HOUR",
      "dataDiskNum": 1,
      "isGpuNode": false
    }
  ]
}
```
