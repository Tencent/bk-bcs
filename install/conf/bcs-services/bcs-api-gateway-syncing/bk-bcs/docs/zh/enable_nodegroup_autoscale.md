### 描述

开启节点池节点自动扩缩容

开启节点组的自动伸缩功能。

### 请求方法与路径

`POST /clustermanager/v1/nodegroup/{nodeGroupID}/autoscale/enable`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| nodeGroupID | path | string | 是 | 节点池 ID |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/nodegroup/{nodeGroupID}/autoscale/enable' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
