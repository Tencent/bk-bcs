### 描述

云vpc下cidr冲突检测

### 请求方法与路径

`GET /clustermanager/v1/clouds/{cloudID}/vpcs/{vpcId}/cidrconflict`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云 ID |
| vpcId | path | string | 是 | VPC ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/vpcs/{vpcId}/cidrconflict' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
