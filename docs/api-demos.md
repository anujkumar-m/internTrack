# InternTrack – API Demonstration Evidence (`curl` & JSON)

All endpoints are rooted at `http://localhost:8080/api/v1` (or your deployed Render URL + `/api/v1`).

---

## 1. Happy Path: Student Login (`200 OK`)
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"student1@interntrack.edu","password":"Password123!"}'
```
**Response (`200`)**:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "<student1_jwt>",
    "user": { "id": 1, "name": "Aarav Sharma", "email": "student1@interntrack.edu", "role": "student" }
  }
}
```

---

## 2. Student Creates an Internship in `draft` (`201 Created`)
```bash
curl -X POST http://localhost:8080/api/v1/internships \
  -H "Authorization: Bearer <student1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"company_id":1,"role_title":"Backend Go Intern","start_date":"2026-06-01","end_date":"2026-08-31"}'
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

---

## 3. Student Applies (`draft -> applied`) (`200 OK`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/1/transition \
  -H "Authorization: Bearer <student1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"action":"apply"}'
```
**Response (`200`)**:
```json
{
  "success": true,
  "message": "Internship status updated successfully",
  "data": { "id": 1, "lifecycle_status": "applied" }
}
```

---

## 4. Student Records Offer with PDF (`applied -> offered`) + Admin Approval (`200 OK`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/1/transition \
  -H "Authorization: Bearer <student1_jwt>" \
  -F "action=offer" \
  -F "date=2026-05-15" \
  -F "document=@offer-letter.pdf"
```
Admin approves the uploaded offer letter:
```bash
curl -X POST http://localhost:8080/api/v1/admin/internships/1/offer-review \
  -H "Authorization: Bearer <admin1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"action":"approve","remark":"Offer verified"}'
```

---

## 5. Student Joins Internship (`offered -> joined`) (`200 OK`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/1/transition \
  -H "Authorization: Bearer <student1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"action":"join","date":"2026-06-01"}'
```
**Response (`200`)**:
```json
{
  "success": true,
  "message": "Internship status updated successfully",
  "data": { "id": 1, "lifecycle_status": "joined" }
}
```

---

## 6. Student Submits Weekly Log (`201 Created`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/1/logs \
  -H "Authorization: Bearer <student1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"week_no":1,"work_summary":"Implemented REST endpoints and tests."}'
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

---

## 7. Mentor Approves / Rejects Weekly Log (`200 OK`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/logs/1/review \
  -H "Authorization: Bearer <mentor1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"action":"approve","remark":"Great first week!"}'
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

---

## 8. IDOR Attempt Blocked (`403 Forbidden`)
Student 2 tries to read, update, or transition Student 1's internship:
```bash
curl -X GET http://localhost:8080/api/v1/internships/1 \
  -H "Authorization: Bearer <student2_jwt>"
```
**Response (`403`)**:
```json
{
  "success": false,
  "message": "You are not authorized to access this internship",
  "error": "FORBIDDEN"
}
```

---

## 9. Unauthorized Mentor Review Blocked (`403 Forbidden`)
Mentor 2 (not mapped to Student 1) tries to review Student 1's weekly log:
```bash
curl -X POST http://localhost:8080/api/v1/internships/logs/1/review \
  -H "Authorization: Bearer <mentor2_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"action":"approve"}'
```
**Response (`403`)**:
```json
{
  "success": false,
  "message": "You are not authorized to review this weekly log",
  "error": "FORBIDDEN"
}
```

---

## 10. Invalid Lifecycle Transition Blocked (`400 Bad Request`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/1/transition \
  -H "Authorization: Bearer <student1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"action":"apply"}'
```
**Response (`400`)**:
```json
{
  "success": false,
  "message": "lifecycle transition is not permitted from the current status: cannot perform \"apply\" from \"joined\"",
  "error": "BAD_REQUEST"
}
```

---

## 11. Duplicate Weekly Log Blocked (`409 Conflict`)
```bash
curl -X POST http://localhost:8080/api/v1/internships/1/logs \
  -H "Authorization: Bearer <student1_jwt>" \
  -H "Content-Type: application/json" \
  -d '{"week_no":1,"work_summary":"Duplicate week 1"}'
```
**Response (`409`)**:
```json
{
  "success": false,
  "message": "a weekly log for this internship and week already exists",
  "error": "CONFLICT"
}
```

---

## 12. Soft-Delete & Deleted Record Hidden (`200 OK` -> `404 Not Found`)
```bash
curl -X DELETE http://localhost:8080/api/v1/internships/1 \
  -H "Authorization: Bearer <admin1_jwt>"
```
**Response (`200`)**:
```json
{
  "success": true,
  "message": "Internship deleted successfully",
  "data": null
}
```
Subsequent `GET /api/v1/internships/1` returns `404`:
```json
{
  "success": false,
  "message": "Internship not found",
  "error": "NOT_FOUND"
}
```
