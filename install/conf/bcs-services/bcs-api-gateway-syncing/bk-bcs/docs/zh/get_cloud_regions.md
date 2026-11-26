### 描述

查询云厂商地域列表

查询指定云厂商下所有可用地域（Region）的列表。 适用于需要了解某个云厂商支持哪些地域或选择集群部署地域的场景。 需要提供 cloudID 路径参数，可选填认证账号相关参数。 返回地域列表，包含地域 ID、名称和支持的可用区信息。

### 请求方法与路径

`GET /clustermanager/v1/clouds/{cloudID}/regions`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云厂商模板 ID，如 tencentCloud |
| accountID | query | string | 否 | 云账号ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/regions' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
