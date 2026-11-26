### 描述

查询云厂商列表

查询平台中所有已配置的云厂商（Cloud）列表，支持按云厂商 ID、名称等条件过滤。 适用于需要了解平台支持哪些云厂商或查找特定云厂商配置的场景。 各查询条件可单独使用或组合；所有条件为空时返回所有云厂商。 返回云厂商列表，包含 cloudID、名称、提供商类型和配置信息。

### 请求方法与路径

`GET /clustermanager/v1/cloud`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | query | string | 否 | 云类型ID |
| name | query | string | 否 | 名称，用于过滤 |
| editable | query | boolean | 否 | 是否可编辑 |
| creator | query | string | 否 | 创建者 |
| updater | query | string | 否 | 更新者 |
| cloudProvider | query | string | 否 | 云服务商实现类型，如 qcloud/aws/blueking |
| businessID | query | string | 否 | 业务ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cloud' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
