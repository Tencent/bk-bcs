### 描述

更新DesiredNode信息

更新NodeGroup中autoscaling信息的DesiredNode信息，该更新会导致NodeGroup通过资源池引入机器进行初始化并加入集群。该接口设置的desiredNode只能比当前规模大，不能比之前小；如果要...。适用于 Agent 需要执行写操作或修改资源的场景。需要提供必要的路径参数和请求体。返回结果可用于判断操作是否成功。（应用态）

### 请求方法与路径

`POST /system/clustermanager/v1/nodegroup/{nodeGroupID}/desirednode`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| manual | boolean | 否 | 手动扩容操作,用户手动扩容操作不做数据回退清理，展示具体的步骤，支持用户重试 |
| operator | string | 是 | 扩容操作人员 |
| desiredNode | integer | 是 | 期望NodeGroup节点数 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/nodegroup/{nodeGroupID}/desirednode' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "desiredNode": 0,
  "operator": ""
}'
```
