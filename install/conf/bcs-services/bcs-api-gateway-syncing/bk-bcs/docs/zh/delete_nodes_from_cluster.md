### 描述

下架集群节点

指定IP地址缩容集群node, 支持云和第三方节点。

### 请求方法与路径

`DELETE /clustermanager/v1/cluster/{clusterID}/node`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |
| nodes | query | string | 否 | nodes. 需要缩容的IP列表,字符','隔开 |
| deleteMode | query | string | 否 | deleteMode. 删除模式，RETAIN(移除集群，但是保留主机)，TERMINATE(只支持按量计费的机器)，默认是RETAIN |
| isForce | query | boolean | 否 | isForce. 不管节点处于任何状态都强制删除，例如可能刚初始化，NotReady等 |
| operator | query | string | 否 | operator. 操作者 |
| onlyDeleteInfo | query | boolean | 否 | onlyDeleteInfo. 默认为false。设置为true时，仅删除cluster-manager所记录的信息，不会触发任何自动化流程. |
| nodeTemplateID | query | string | 否 | nodeTemplateID. 关联的节点模板ID |
| nodeGroupID | query | string | 否 | nodeGroupID. 下架第三方节点需关联节点池ID |
| isExternalNode | query | boolean | 否 | 是否是第三方节点(IDC节点). 下架第三方节点需置为true, 且必须关联nodeGroupID |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/cluster/{clusterID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
