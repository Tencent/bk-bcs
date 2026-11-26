### Description

API for the IAM permission center to pull projects (app-only)

### Method and Path

`GET /system/bcsproject/v1/projects_for_iam`

### Authentication

Only the app is verified; the user is not verified.

### Request Parameters

None

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/system/bcsproject/v1/projects_for_iam' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***"}'
```

### Response Example

```json
{
    "code": 0,
    "message": "success",
    "data": [
        {
            "name": "test-project",
            "projectID": "xxxx23c8xxxx499eb3990b6a59a23b9f",
            "projectCode": "project-xxx",
            "businessID": "100",
            "managers": "testuser1,testuser2",
            "bkmSpaceBizID": 123,
            "bkmSpaceName": "test-project"
        }
    ],
    "requestID": "12341234ed2e44012348bf33b054a564"
}
```
