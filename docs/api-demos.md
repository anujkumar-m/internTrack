# InternTrack – API Demonstration Evidence

All examples below are derived from the implemented handlers and verified in the automated test suite (`backend/tests/stage8_e2e_security_test.go`).

## 1. Successful Internship Creation (`201 Created`)
**Request**: `POST /api/v1/internships` (`Authorization: Bearer <student_jwt>`)
```json
{
  "company_id": 1,
  "role_title": "Backend Go Intern",
  "start_date": "2026-06-01",
  "end_date": "2026-08-31"
}
```
**Response (`201`)**:
```json
{
  "success": true,
  "message": "Internship created successfully",
  "data": {
    "id": 1,
    "student_id": 1,
    "company_id": 1,
    "role_title": "Backend Go Intern",
    "lifecycle_status": "draft",
    "status": "1"
  }
}
```

## 2. Successful Lifecycle Transition (`200 OK`)
**Request**: `POST /api/v1/internships/1/transition` (`Authorization: Bearer <student_jwt>`)
```json
{ "action": "apply" }
```
**Response (`200`)**:
```json
{
  "success": true,
  "message": "Internship status updated successfully",
  "data": {
    "id": 1,
    "lifecycle_status": "applied"
  }
}
```

## 3. Successful Weekly Log Submission (`201 Created`)
**Request**: `POST /api/v1/internships/1/logs` (`Authorization: Bearer <student_jwt>`)
```json
{
  "week_no": 1,
  "work_summary": "Implemented REST endpoints and tests."
}
```
**Response (`201`)**:
```json
{
  "success": true,
  "message": "Weekly log submitted successfully",
  "data": {
    "id": 1,
    "internship_id": 1,
    "student_id": 1,
    "week_no": 1,
    "work_summary": "Implemented REST endpoints and tests.",
    "review_status": "submitted"
  }
}
```

## 4. Successful Mentor Review (`200 OK`)
**Request**: `POST /api/v1/internships/logs/1/review` (`Authorization: Bearer <mentor_jwt>`)
```json
{
  "action": "approve",
  "remark": "Great first week!"
}
```
**Response (`200`)**:
```json
{
  "success": true,
  "message": "Weekly log reviewed successfully",
  "data": {
    "id": 1,
    "review_status": "approved",
    "reviewed_by": 4,
    "review_remark": "Great first week!"
  }
}
```

## 5. IDOR Attempt Blocked (`403 Forbidden`)
**Request**: `GET /api/v1/internships/1` (`Authorization: Bearer <student2_jwt>`)
**Response (`403`)**:
```json
{
  "success": false,
  "message": "You are not authorized to access this internship",
  "error": "FORBIDDEN"
}
```

## 6. Invalid Lifecycle Transition Blocked (`400 Bad Request`)
**Request**: `POST /api/v1/internships/1/transition` on `joined` internship with `{ "action": "apply" }`
**Response (`400`)**:
```json
{
  "success": false,
  "message": "lifecycle transition is not permitted from the current status: cannot perform \"apply\" from \"joined\"",
  "error": "BAD_REQUEST"
}
```

## 7. Duplicate Weekly Log Blocked (`409 Conflict`)
**Request**: `POST /api/v1/internships/1/logs` for already-submitted `week_no: 1`
**Response (`409`)**:
```json
{
  "success": false,
  "message": "a weekly log for this internship and week already exists",
  "error": "CONFLICT"
}
```

## 8. Unauthorized API Blocked (`401 Unauthorized`)
**Request**: `GET /api/v1/internships/1` (no `Authorization` header)
**Response (`401`)**:
```json
{
  "success": false,
  "message": "Authentication token is required",
  "error": "UNAUTHORIZED"
}
```
