### 描述

节点池转换为节点模板

节点池转换为节点模版详情。（应用态）

### 请求方法与路径

`POST /system/clustermanager/v1/nodegroup/{nodeGroupID}/template`

### 认证

只认证应用，不认证用户。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/system/clustermanager/v1/nodegroup/{nodeGroupID}/template' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```
