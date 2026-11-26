### Description

List all projects (app-only)

### Method and Path

`GET /system/bcsproject/v1/projects`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| projectIDs | query | string | No | Project IDs, separated by commas |
| names | query | string | No | Project names, separated by commas |
| projectCode | query | string | No | Filter by project code |
| searchName | query | string | No | Fuzzy search by project name |
| kind | query | string | No | Filter by project cluster type, such as k8s or mesos |
| offset | query | string | No | Pagination offset; only takes effect with all=true when querying authorized projects |
| limit | query | string | No | Number of items per page; only takes effect with all=true when querying authorized projects |
| all | query | boolean | No | Query all projects; when querying authorized projects, all projects and their permissions are returned |
| businessID | query | string | No | Business ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": {
        "total": 1,
        "results": [
            {
                "createTime": "2006-01-02T15:04:05Z",
                "updateTime": "2006-01-02T15:04:05Z",
                "creator": "testuser",
                "updater": "testuser",
                "managers": "testuser",
                "projectID": "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx",
                "name": "testproject",
                "projectCode": "testproject",
                "useBKRes": false,
                "description": "test",
                "isOffline": false,
                "kind": "k8s",
                "businessID": "100000",
                "businessName": "xxxxx"
            }
        ],
        "requestID": "894f7249f43c4e5xxxx9207058045e8e",
        "webAnnotations": {
            "perms": {
                "1xxx3xxx5xxx4xxx8xxx1xxx2xxxexxx": {
                    "project_create": true,
                    "project_delete": false,
                    "project_edit": false,
                    "project_view": true
                }
            }
        }
    }
}
```
