### 描述

更新DesiredSize信息

更新NodeGroup中autoscaling信息的DesiredSize节点数，主要是修正数据不一致情况。适用于 Agent 需要执行写操作或修改资源的场景。需要提供必要的路径参数和请求体。返回结果可用于判断操作是否成功。（应用态）

### 请求方法与路径

`POST /system/clustermanager/v1/nodegroup/{nodeGroupID}/desiredsize`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| operator | string | 否 | 操作人员 |
| desiredSize | integer | 是 | 修改nodeGroup |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/nodegroup/{nodeGroupID}/desiredsize' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "desiredSize": 0
}'
```
