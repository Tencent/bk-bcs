### 描述

查询云厂商 VPC 列表（V1）

查询指定云厂商地域下所有可用 VPC 的列表，包含 VPC ID 和网络配置。 适用于需要为新建集群选择 VPC 或列举可用网络环境的场景。 需要提供 cloudID 路径参数，可选填地域 ID 和账号参数。 返回 VPC 列表，包含 vpcID、名称、CIDR 和可用区信息。

### 请求方法与路径

`GET /clustermanager/v1/clouds/{cloudID}/vpcs`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云厂商模板 ID，如 tencentCloud |
| region | query | string | 否 | 地域信息 |
| accountID | query | string | 否 | 云账号ID |
| vpcID | query | string | 否 | VPC ID |
| resourceGroupName | query | string | 否 | 资源组名称 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/vpcs' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
