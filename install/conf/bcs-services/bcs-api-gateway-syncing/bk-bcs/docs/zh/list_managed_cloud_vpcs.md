### 描述

查询 Cloud VPC 列表

根据云厂商、地域、VPC ID、网络类型和业务 ID 过滤 cluster-manager 中登记的 Cloud VPC 列表，某项条件为空时忽略该条件，所有条件都为空时返回全部记录。 无路径参数，过滤条件均通过查询参数传入。

### 请求方法与路径

`GET /clustermanager/v1/cloudvpc`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | query | string | 否 | 云类型ID |
| region | query | string | 否 | 地域信息 |
| vpcID | query | string | 否 | VPC ID |
| networkType | query | string | 否 | 网络类型 |
| businessID | query | string | 否 | 业务ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cloudvpc' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
