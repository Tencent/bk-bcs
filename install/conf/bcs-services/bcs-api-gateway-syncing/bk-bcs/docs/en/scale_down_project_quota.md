### Description

Scale down project resource quota

Scale down a project quota

### Method and Path

`PUT /bcsproject/v1/projectQuotas/{quotaId}/scaledown`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| quotaId | path | string | Yes | Project quota ID |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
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
| updater | string | No | Operator |

### Request Example

```sh
curl -X PUT 'http://bkapi.example.com/api/bk-bcs/prod/bcsproject/v1/projectQuotas/{quotaId}/scaledown' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "quota": {},
  "updater": "2024-01-01T00:00:00Z"
}'
```
