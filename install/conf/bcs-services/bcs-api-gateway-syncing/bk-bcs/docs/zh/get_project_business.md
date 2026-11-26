### 描述

查询项目关联业务信息

查询指定项目关联的 CMDB 业务信息，包括业务 ID、业务名称和运维人员列表。 适用于需要了解项目对应的 CMDB 业务归属或联系运维人员的场景。 需要提供项目英文编码（projectCode），该参数为非 32 位字符的英文编码，与 projectID 不同。 返回业务 ID（businessID）、业务名称和运维负责人列表。

### 请求方法与路径

`GET /bcsproject/v1/projects/{projectCode}/business`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| projectCode | path | string | 是 | 项目英文名 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projects/{projectCode}/business' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
