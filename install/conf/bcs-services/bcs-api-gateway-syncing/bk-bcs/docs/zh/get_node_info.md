### 描述

获取节点详情接口

### 请求方法与路径

`GET /clustermanager/v1/node/{nodeIP}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeIP | path | string | 是 | 节点内网 IP |
| showPwd | query | boolean | 否 | 节点密码是否展示，默认不展示 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/node/{nodeIP}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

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
