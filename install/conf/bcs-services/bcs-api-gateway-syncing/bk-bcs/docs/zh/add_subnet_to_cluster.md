### 描述

集群添加子网资源

集群添加子网资源, 腾讯云VPC-CNI模式下添加子网。

### 请求方法与路径

`POST /clustermanager/v1/clusters/{clusterID}/subnets`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| subnet | object | 是 |  |
| subnet.new | object[] | 否 | VPC-CNI网络模式下申请subnet |
| subnet.new[].mask | integer | 否 | 申请vpc-cni网络subnet时的网络掩码大小 |
| subnet.new[].zone | string | 否 | 申请vpc-cni网络subnet时region下的可用区 |
| subnet.new[].ipCnt | integer | 否 | 申请vpc-cni网络subnet时的IP个数 |
| subnet.existed | object | 否 |  |
| subnet.existed.ids | string[] | 否 | 直接使用已存在子网IDs |
| operator | string | 否 | 操作人 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/subnets' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "subnet": {}
}'
```
