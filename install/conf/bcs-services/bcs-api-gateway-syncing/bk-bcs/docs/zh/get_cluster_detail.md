### 描述

获取集群详情

### 请求方法与路径

`GET /clustermanager/v1/cluster/{clusterID}`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |
| cloudInfo | query | boolean | 否 | 获取关联的云集群信息，默认从数据库获取 |
| projectId | query | string | 否 | 项目 ID，共享集群在自身项目下按独立集群处理 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "code": 0,
    "message": "success",
    "result": true,
    "data": {
        "clusterID": "BCS-K8S-00000",
        "clusterName": "test-cluster",
        "projectID": "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx",
        "provider": "tencentCloud",
        "region": "ap-guangzhou",
        "status": "RUNNING"
    },
    "extra": {},
    "web_annotations": {
        "perms": null
    }
}
```
