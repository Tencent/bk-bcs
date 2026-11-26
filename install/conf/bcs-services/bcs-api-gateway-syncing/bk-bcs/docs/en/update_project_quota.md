### Description

Update project resource quota

Update project quota information

### Method and Path

`PUT /bcsproject/v1/projectQuotas/{quotaId}`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| quotaId | path | string | Yes | Project quota ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| name | string | No | Project name, no longer than 64 characters |
| quota | object | No |  |
| quota.cpu | object | No |  |
| quota.cpu.attributes | map<string, string> | No |  |
| quota.cpu.deviceType | string | No |  |
| quota.cpu.deviceQuota | string | No |  |
| quota.cpu.deviceQuotaUsed | string | No |  |
| quota.gpu | object | No |  |
| quota.gpu.attributes | map<string, string> | No |  |
| quota.gpu.deviceType | string | No |  |
| quota.gpu.deviceQuota | string | No |  |
| quota.gpu.deviceQuotaUsed | string | No |  |
| quota.mem | object | No |  |
| quota.mem.attributes | map<string, string> | No |  |
| quota.mem.deviceType | string | No |  |
| quota.mem.deviceQuota | string | No |  |
| quota.mem.deviceQuotaUsed | string | No |  |
| quota.zoneResources | object | No | InstanceTypeConfig: whole-machine resource configuration |
| quota.zoneResources.cpu | integer | No | CPU of the instance type; mutually exclusive with instanceType and takes higher priority |
| quota.zoneResources.gpu | integer | No | GPU of the instance type; mutually exclusive with instanceType and takes higher priority; may be 0 |
| quota.zoneResources.mem | integer | No | Memory of the instance type; mutually exclusive with instanceType and takes higher priority |
| quota.zoneResources.region | string | No | Region |
| quota.zoneResources.zoneId | string | No | Zone ID |
| quota.zoneResources.quotaNum | integer | No | Requested quota of the instance type |
| quota.zoneResources.zoneName | string | No | Zone name |
| quota.zoneResources.dataDisks | object[] | No | Data disk information; not purchased if there is no default setting |
| quota.zoneResources.dataDisks[].diskSize | string | No | Data disk size, starting from 10G, default 0; not purchased when 0 |
| quota.zoneResources.dataDisks[].diskType | string | No | Data disk type: LOCAL_BASIC (default), LOCAL_SSD, CLOUD_BASE, CLOUD_SSD, CLOUD_PREMIUM (premium cloud disk) |
| quota.zoneResources.quotaUsed | integer | No | Used quota of the instance type |
| quota.zoneResources.systemDisk | object | No | DataDisk: data disk definition |
| quota.zoneResources.systemDisk.diskSize | string | No | Data disk size, starting from 10G, default 0; not purchased when 0 |
| quota.zoneResources.systemDisk.diskType | string | No | Data disk type: LOCAL_BASIC (default), LOCAL_SSD, CLOUD_BASE, CLOUD_SSD, CLOUD_PREMIUM (premium cloud disk) |
| quota.zoneResources.instanceType | string | No | Instance type |
| labels | map<string, string> | No |  |
| updater | string | No | Updater |
| quotaAttr | object | No | Project attributes |
| quotaAttr.endTime | string | No | Supply end time in UTC: 2024-01-31 23:59:59 |
| quotaAttr.startTime | string | No | Supply start time in UTC: 2024-01-25 23:59:59 |
| quotaAttr.computeType | string | No | Compute type [General: general computing, Intelligent: intelligent computing] |
| quotaAttr.sourceBkBizIDs | string | No | List of business IDs that resources come from: [all] any business; [100148] resources from business 100148; [1068, 100148] resources from multiple businesses |
| quotaAttr.SourceBkBizNames | string | No | Name of the business that resources come from |
| quotaAttr.purchaseDurationType | string | No | Purchase period type [once: one-time, periodic: periodic]; currently only one-time purchase is supported for whole-machine quotas |
| quotaAttr.purchaseDurationSettings | string | No | Purchase period configuration; the period may be unlimited |
| annotations | map<string, string> | No |  |
| quotaSharedEnabled | boolean | No | Whether to enable quota sharing |
| quotaSharedProjectList | object[] | No | Quota sharing configuration |
| quotaSharedProjectList[].status | string | No | Sharing status, [active: in effect, expired: expired, suspended: suspended] |
| quotaSharedProjectList[].projectID | string | No | Project ID |
| quotaSharedProjectList[].usageLimit | object | No | Project quota information (different types supported) |
| quotaSharedProjectList[].usageLimit.quotaNum | string | No | Quota amount (number of whole machines) |
| quotaSharedProjectList[].usedAmount | object | No | Project quota information (different types supported) |
| quotaSharedProjectList[].usedAmount.quotaNum | string | No | Quota amount (number of whole machines) |
| quotaSharedProjectList[].projectCode | string | No | Project code |
| quotaSharedProjectList[].projectName | string | No | Project name |
| quotaSharedProjectList[].shareEndTime | string | No | Sharing end time |
| quotaSharedProjectList[].shareStrategy | string | No | Sharing policy [elastic: elastic sharing mode, rigid: rigid sharing mode] |
| quotaSharedProjectList[].shareStartTime | string | No | Sharing start time |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projectQuotas/{quotaId}' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "name": "example-name",
  "quota": {},
  "labels": {},
  "updater": "2024-01-01T00:00:00Z",
  "quotaAttr": {},
  "annotations": {},
  "quotaSharedEnabled": false,
  "quotaSharedProjectList": [
    {}
  ]
}'
```
