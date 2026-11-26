### 描述

删除模板配置信息

根据配置ID删除特定的模板配置。

### 请求方法与路径

`DELETE /clustermanager/v1/templateconfigs/{templateConfigID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| templateConfigID | path | string | 是 | 模板配置 ID |
| businessID | query | string | 否 | businessID. 删除的模板配置所属的业务ID |
| projectID | query | string | 否 | BCS 项目唯一标识（32 位十六进制字符串，如 MD5）。删除的模板配置所属的项目；与 projectCode 区别：projectID 为内部标识，projectCode 为人类可读的项目英文编码。 |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/templateconfigs/{templateConfigID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
