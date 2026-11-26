### Description

Add subnet resources to a cluster

Add subnet resources to a cluster; adds subnets in Tencent Cloud VPC-CNI mode.

### Method and Path

`POST /clustermanager/v1/clusters/{clusterID}/subnets`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| clusterID | path | string | Yes | Cluster ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| subnet | object | Yes |  |
| subnet.new | object[] | No | Subnets to apply for in VPC-CNI network mode |
| subnet.new[].mask | integer | No | Netmask size when applying for VPC-CNI subnets |
| subnet.new[].zone | string | No | Zone in the region when applying for VPC-CNI subnets |
| subnet.new[].ipCnt | integer | No | Number of IPs when applying for VPC-CNI subnets |
| subnet.existed | object | No |  |
| subnet.existed.ids | string[] | No | Use existing subnet IDs directly |
| operator | string | No | Operator |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/subnets' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "subnet": {}
}'
```
