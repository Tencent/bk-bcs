### 描述

节点池列表

### 请求方法与路径

`GET /clustermanager/v1/nodegroup`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| name | query | string | 否 | 节点池名称 |
| clusterID | query | string | 否 | 节点池所属 BCS 集群 ID |
| region | query | string | 否 | 节点池所属地域 |
| projectID | query | string | 否 | 节点池所属项目 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup' \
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
