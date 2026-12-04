# InternTrack – Internship Lifecycle & Transition Rules

The internship lifecycle (`lifecycle_status`) is strictly separated from record soft-deletion (`status = '1'` active, `'0'` deleted) and is managed exclusively through the dedicated transition endpoint:

```
POST /api/v1/internships/:id/transition
```

Clients **cannot** directly supply a destination status or modify `lifecycle_status` via `PUT /api/v1/internships/:id`. Instead, clients submit an `action`, and the backend validates the current state, role/ownership, required fields, and documents before atomically transitioning the record inside a database transaction.

---

## 1. State Machine

```
draft ──(apply)──▶ applied ──(offer)──▶ offered ──(join)──▶ joined ──(complete)──▶ completed
  │                   │                    │                   │
  └────(cancel)───────┴──────(cancel)──────┴─────(cancel)──────┴──────(cancel)────▶ cancelled
```

### Allowed Transitions

| Current Status | Action | Next Status | Required Inputs |
|---|---|---|---|
| `draft` | `apply` | `applied` | Optional `date` (`YYYY-MM-DD`, defaults to now) |
| `applied` | `offer` | `offered` | Optional `date`, optional `document` (offer letter) |
| `offered` | `join` | `joined` | **Required** `date` (joining date), **Required** offer document (existing or uploaded in request) |
| `joined` | `complete` | `completed` | **Required** `date` (completion date), **Required** completion document (existing or uploaded in request) |
| `draft`, `applied`, `offered`, `joined` | `cancel` | `cancelled` | **Required** `reason` (cancellation reason) |

### Forbidden Transitions (HTTP `400`)
- Any transition from `completed` or `cancelled` (terminal states), including `cancel`.
- Skipping stages (e.g., `draft` + `complete`, `draft` + `join`, `applied` + `complete`).
- Unknown actions outside `{apply, offer, join, complete, cancel}`.

---

## 2. Authorization & Ownership

- **Permitted roles**: `student` (owner of the internship only) and `admin`.
- **Mentors**: Cannot initiate lifecycle transitions (`403 FORBIDDEN`).
- **Other students**: Cannot transition another student's internship (`403 FORBIDDEN`).
- **Soft-deleted records**: Rejected with `404 NOT_FOUND`.

---

## 3. Document & File Policy

- Joining (`join`) requires an offer letter (`PDF`, `PNG`, or `JPEG` up to `MAX_UPLOAD_SIZE`). If not already uploaded on the internship, it must be attached as `document` in `multipart/form-data`.
- Completion (`complete`) requires a completion certificate (`PDF`, `PNG`, or `JPEG` up to `MAX_UPLOAD_SIZE`). If not already uploaded, it must be attached as `document` in `multipart/form-data`.
- Uploaded files are validated by extension, MIME content sniffing, and size limit, then saved with cryptographically random filenames under `UPLOAD_DIR/offers/` or `UPLOAD_DIR/completion/`.

---

## 4. Concurrency & Race-Condition Protection

All transitions execute inside a database transaction (`db.Transaction`) with:
1. Row-level pessimistic lock (`SELECT ... FOR UPDATE`) on the active internship row.
2. Conditional `UPDATE ... WHERE id = ? AND lifecycle_status = ? AND status = '1'`.
3. `RowsAffected` check; stale or simultaneous conflicting transitions return `409 CONFLICT`.
