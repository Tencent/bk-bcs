### Description

List clusters of a project

### Method and Path

`GET /{version}/clustermanager/v1/projects/{projectID}/clusters`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| version | path | string | Yes | BCS API version, usually v4 |
| projectID | path | string | Yes | Project ID |
| region | query | string | No | Region of the cluster |
| provider | query | string | No | Cluster provider, cloud template ID |
| operator | query | string | No | Operator; when specified, returns the permissions of this user on the corresponding clusters |
| bizId | query | string | No | Business ID associated with the project, used to get clusters shared with this business |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/{version}/clustermanager/v1/projects/{projectID}/clusters' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
  "code": 0,
  "message": "string",
  "result": true,
  "data": [
    {
      "clusterID": "string",
      "clusterName": "string",
      "federationClusterID": "string",
      "provider": "string",
      "region": "string",
      "vpcID": "string",
      "projectID": "string",
      "businessID": "string",
      "environment": "string",
      "engineType": "string",
      "isExclusive": true,
      "clusterType": "string",
      "labels": {
        "property1": "string",
        "property2": "string"
      },
      "creator": "string",
      "createTime": "string",
      "updateTime": "string",
      "bcsAddons": {
        "property1": {
          "system": "string",
          "link": "string",
          "params": {
            "property1": "string",
            "property2": "string"
          },
          "allowSkipWhenFailed": true
        },
        "property2": {
          "system": "string",
          "link": "string",
          "params": {
            "property1": "string",
            "property2": "string"
          },
          "allowSkipWhenFailed": true
        }
      },
      "extraAddons": {
        "property1": {
          "system": "string",
          "link": "string",
          "params": {
            "property1": "string",
            "property2": "string"
          },
          "allowSkipWhenFailed": true
        },
        "property2": {
          "system": "string",
          "link": "string",
          "params": {
            "property1": "string",
            "property2": "string"
          },
          "allowSkipWhenFailed": true
        }
      },
      "systemID": "string",
      "manageType": "string",
      "master": {
        "property1": {
          "nodeID": "string",
          "innerIP": "string",
          "instanceType": "string",
          "CPU": 0,
          "mem": 0,
          "GPU": 0,
          "status": "string",
          "zoneID": "string",
          "nodeGroupID": "string",
          "clusterID": "string",
          "VPC": "string",
          "region": "string",
          "passwd": "string",
          "zone": 0,
          "deviceID": "string",
          "nodeTemplateID": "string",
          "nodeType": "string",
          "nodeName": "string",
          "innerIPv6": "string",
          "zoneName": "string",
          "taskID": "string",
          "failedReason": "string",
          "chargeType": "string"
        },
        "property2": {
          "nodeID": "string",
          "innerIP": "string",
          "instanceType": "string",
          "CPU": 0,
          "mem": 0,
          "GPU": 0,
          "status": "string",
          "zoneID": "string",
          "nodeGroupID": "string",
          "clusterID": "string",
          "VPC": "string",
          "region": "string",
          "passwd": "string",
          "zone": 0,
          "deviceID": "string",
          "nodeTemplateID": "string",
          "nodeType": "string",
          "nodeName": "string",
          "innerIPv6": "string",
          "zoneName": "string",
          "taskID": "string",
          "failedReason": "string",
          "chargeType": "string"
        }
      },
      "networkSettings": {
        "clusterIPv4CIDR": "string",
        "serviceIPv4CIDR": "string",
        "maxNodePodNum": 0,
        "maxServiceNum": 0,
        "enableVPCCni": true,
        "eniSubnetIDs": [
          "string"
        ],
        "subnetSource": {
          "new": [
            null
          ],
          "existed": {}
        },
        "isStaticIpMode": true,
        "claimExpiredSeconds": 0,
        "multiClusterCIDR": [
          "string"
        ],
        "cidrStep": 0,
        "clusterIpType": "string",
        "clusterIPv6CIDR": "string",
        "serviceIPv6CIDR": "string",
        "status": "string",
        "networkMode": "string"
      },
      "clusterBasicSettings": {
        "OS": "string",
        "version": "string",
        "clusterTags": {
          "property1": "string",
          "property2": "string"
        },
        "versionName": "string",
        "subnetID": "string",
        "clusterLevel": "string",
        "isAutoUpgradeClusterLevel": true,
        "area": {
          "bkCloudID": 0,
          "bkCloudName": "string"
        },
        "module": {
          "masterModuleID": "string",
          "masterModuleName": "string",
          "workerModuleID": "string",
          "workerModuleName": "string"
        },
        "upgradePolicy": {
          "supportType": "string"
        }
      },
      "clusterAdvanceSettings": {
        "IPVS": true,
        "containerRuntime": "string",
        "runtimeVersion": "string",
        "extraArgs": {
          "property1": "string",
          "property2": "string"
        },
        "networkType": "string",
        "deletionProtection": true,
        "auditEnabled": true,
        "enableHa": true,
        "clusterConnectSetting": {
          "isExtranet": true,
          "subnetId": "string",
          "domain": "string",
          "securityGroup": "string",
          "internet": {}
        }
      },
      "nodeSettings": {
        "dockerGraphPath": "string",
        "mountTarget": "string",
        "unSchedulable": 0,
        "labels": {
          "property1": "string",
          "property2": "string"
        },
        "extraArgs": {
          "property1": "string",
          "property2": "string"
        },
        "taints": [
          {
            "key": null,
            "value": null,
            "effect": null
          }
        ],
        "masterLogin": {
          "initLoginUsername": "string",
          "initLoginPassword": "string",
          "keyPair": {}
        },
        "workerLogin": {
          "initLoginUsername": "string",
          "initLoginPassword": "string",
          "keyPair": {}
        },
        "masterSecurityGroups": [
          "string"
        ],
        "workerSecurityGroups": [
          "string"
        ]
      },
      "status": "string",
      "updater": "string",
      "networkType": "string",
      "autoGenerateMasterNodes": true,
      "template": [
        {
          "region": "string",
          "zone": "string",
          "vpcID": "string",
          "subnetID": "string",
          "applyNum": 0,
          "CPU": 0,
          "Mem": 0,
          "GPU": 0,
          "instanceType": "string",
          "instanceChargeType": "string",
          "systemDisk": {
            "diskType": null,
            "diskSize": null
          },
          "dataDisks": [
            {}
          ],
          "imageInfo": {
            "imageID": null,
            "imageName": null,
            "imageType": null
          },
          "initLoginPassword": "string",
          "securityGroupIDs": [
            "string"
          ],
          "isSecurityService": true,
          "isMonitorService": true,
          "cloudDataDisks": [
            {}
          ],
          "initLoginUsername": "string",
          "keyPair": {
            "keyID": null,
            "keySecret": null,
            "keyPublic": null
          },
          "dockerGraphPath": "string",
          "nodeRole": "string",
          "charge": {
            "period": null,
            "renewFlag": null
          },
          "internetAccess": {
            "internetChargeType": null,
            "internetMaxBandwidth": null,
            "publicIPAssigned": null,
            "bandwidthPackageId": null,
            "publicIP": null,
            "publicAccessCidrs": null
          }
        }
      ],
      "extraInfo": {
        "property1": "string",
        "property2": "string"
      },
      "moduleID": "string",
      "extraClusterID": "string",
      "isCommonCluster": true,
      "description": "string",
      "clusterCategory": "string",
      "is_shared": true,
      "kubeConfig": "string",
      "importCategory": "string",
      "cloudAccountID": "string",
      "message": "string",
      "isMixed": true,
      "clusterIamRole": "string",
      "sharedRanges": {
        "bizs": [
          "string"
        ],
        "projectIdOrCodes": [
          "string"
        ]
      }
    }
  ],
  "clusterExtraInfo": {
    "property1": {
      "canDeleted": true,
      "providerType": "string",
      "autoScale": true
    },
    "property2": {
      "canDeleted": true,
      "providerType": "string",
      "autoScale": true
    }
  },
  "web_annotations": {
    "perms": {
      "property1": {},
      "property2": {}
    }
  }
}
```
