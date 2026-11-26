### 描述

查询云厂商详情

查询指定云厂商（Cloud）的完整配置信息，包括认证配置和区域信息。 适用于需要了解某个云厂商的具体参数配置或验证云厂商是否正确配置的场景。 需要提供 cloudID 路径参数。 返回云厂商的完整配置，包含 provider、region、认证相关字段。

### 请求方法与路径

`GET /clustermanager/v1/cloud/{cloudID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云厂商模板 ID，如 tencentCloud |
| businessID | query | string | 否 | 业务ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cloud/{cloudID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
