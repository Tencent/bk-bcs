### 描述

查询集群共享项目信息

查询指定集群的共享配置信息，包括共享给哪些项目使用。 适用于需要了解某个集群的共享状态或查看有哪些项目在使用该集群的场景。 需要提供 clusterID 路径参数。 返回共享项目列表，包含项目 ID 和共享权限配置。

### 请求方法与路径

`GET /clustermanager/v1/cluster/{clusterID}/sharedprojects`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}/sharedprojects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
