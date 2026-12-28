---
title: 04_TDD.md
version: 1.8.0
created: 2026-05-29
last_modified: 2026-06-15
---

# Technical Design Document (TDD)

## 1. Tech Stack

| Component | Technology | Version | Purpose |
|-----------|------------|---------|---------|
| **Backend Framework** | Go (Golang) + Gin | 1.25+ | REST API development |
| **ORM** | GORM | Latest | Database operations |
| **Database** | MySQL | 8.0+ | Primary data storage |
| **Cache** | Redis | 7+ | Session cache, permission cache |
| **Authentication** | JWT (golang-jwt) RS256 | Latest | Asymmetric token-based auth |
| **Password Hashing** | bcrypt | Built-in | Secure password storage |
| **Validation** | go-playground/validator | Latest | Request validation |
| **Face Recognition** | GoCV / face-recognition-go | Latest | Face detection & matching (OPTIONAL — not required for core check-in) |
| **QR Code** | tuotoo/qrcode | Latest | QR code generation & scanning |
| **File Storage** | Local Storage | - | Photo & document storage (`storage/`) |
| **Email** | net/smtp | Built-in | Password reset emails |
| **Logging** | Custom file-based logger | - | Structured logging with daily rotation |
| **Frontend Framework** | Vue.js 3 + TypeScript | 3.5+ | SPA development |
| **State Management** | Pinia | 3+ | Vue state management |
| **HTTP Client** | Axios | 1.14+ | API communication |
| **UI Components** | Custom (Tailwind CSS) | 4+ | Tailwind-based UI primitives |
| **Validation (FE)** | Vuelidate | 2+ | Form validation |
| **QR Scanner** | vue-qrcode-reader | Latest | QR code scanning |
| **QR Generator** | qrcode (npm) | Latest | QR code image generation on frontend |
| **Charts** | Chart.js / ECharts | Latest | Dashboard visualizations |
| **Export Excel** | xlsx (Go backend) | Latest | Excel export |
| **Export PDF** | go-pdf/fpdf (Go backend) | Latest | PDF export |
| **Migration** | goose (SQL files) | 3.27 | Database migration |

## 2. System Architecture

```mermaid
graph TB
    subgraph Client
        A[Vue.js SPA] --> B[Pinia Store]
        A --> C[Axios HTTP Client]
        A --> D[Vue Router]
    end

    subgraph Backend
        C --> E[Gin Router]
        E --> F[Middleware]
        F --> G[JWT Auth RS256]
        F --> H[CORS]
        F --> I[Rate Limiter]

        E --> K[Handlers]
        K --> L[Auth Handler]
        K --> M[Attendance Handler]
        K --> N[Shift Handler]
        K --> O[User Handler]
        K --> P[Role Handler]
        K --> R[Report Handler]
        K --> SA[Dashboard Handler]
        K --> SB[Location Handler]
        K --> SC[QR Code Handler]
        K --> SD[Notification Handler]

        K --> S[Services]
        S --> T[Face Recognition Service]
        S --> U[QR Code Service]
        S --> V[Geolocation Service]
        S --> W[Notification Service]
        S --> X[Email Service]
    end

    subgraph DataLayer
        S --> Y[Repositories]
        Y --> Z[(MySQL)]
        Y --> AA[(Redis)]
        Y --> AB[Local Storage]
    end

    subgraph External
        T --> AC[Face Detection Model]
        U --> AD[QR Code Generator]
        X --> AE[SMTP Server]
    end

    style Client fill:#e1f5fe
    style Backend fill:#fff3e0
    style DataLayer fill:#e8f5e9
    style External fill:#f3e5f5
```

### Architecture Pattern

```
Routes → Handlers → Services → Repositories → Database/Redis
              ↑
         Middleware (JWT RS256, CORS, Rate Limit, Permission)
```

All layers use **Dependency Injection** via `internal/di/container.go`.

### Directory Structure

```
be/
├── cmd/
│   ├── api/main.go              # Application entry point
│   ├── genkey/main.go           # RSA key pair generator for JWT
│   └── migration/               # DB migrations & seeders
│       ├── main.go
│       └── seeders/
├── internal/
│   ├── clients/email/           # SMTP email client
│   ├── database/                # MySQL, Redis connections
│   ├── di/                      # Dependency injection container
│   ├── dtos/                    # Request/Response DTOs
│   ├── handlers/                # HTTP handlers (single Handlers struct)
│   ├── helpers/                 # Utilities (JWT, crypto, response, logger, access)
│   ├── middleware/              # JWT, CORS, RBAC, rate limiting
│   ├── models/                  # GORM models (single struct per file)
│   ├── repositories/            # Data access layer (GenericRepository[T])
│   ├── routes/                  # Gin route definitions
│   └── services/                # Business logic (single Services struct)
├── storage/                     # Runtime files (logs, keys, uploads)
├── .env
├── go.mod
└── go.sum

fe/
├── src/
│   ├── api/                     # (via plugins/axios.ts)
│   ├── assets/                  # Icons, styles
│   ├── components/
│   │   ├── directives/          # v-click-outside
│   │   ├── layouts/             # SidebarMenu, TopBar, etc
│   │   └── utils/               # FormInput, UiButton, UiModal, UiTable, etc
│   ├── composables/             # useCrud, useFormError, withFile
│   ├── helpers/                 # date, storage, upload, vuelidate
│   ├── layouts/                 # DefaultLayout
│   ├── pages/                   # Page components
│   ├── plugins/                 # Axios interceptor, SweetAlert
│   ├── router/                  # Vue Router config
│   ├── stores/                  # Pinia stores
│   ├── App.vue
│   └── main.ts
├── .env
├── package.json
└── vite.config.ts
```

### Geolocation Validation

Server-side geotagging validation menggunakan **Haversine formula**:

```
a = sin²(Δφ/2) + cos φ1 ⋅ cos φ2 ⋅ sin²(Δλ/2)
c = 2 ⋅ atan2(√a, √(1−a))
d = R ⋅ c
```

Dimana:
- φ = latitude (radians), λ = longitude (radians)
- R = earth radius (6371 km)
- d = distance in meters

Jika `d <= office.radius_meters`, maka user dianggap dalam area kantor.

## 3. Entity Relationship Diagram (ERD)

### Existing Boilerplate Models (already implemented)

| Model | Table | Soft Delete | Key Fields |
|-------|-------|-------------|------------|
| `User` | `users` | Yes | id, email (unique), password, name, avatar |
| `Role` | `roles` | Yes | id, name (unique), description |
| `Permission` | `permissions` | Yes | id, name (unique), description |
| `UserHasRole` | `user_has_roles` | No | user_id, role_id (composite PK) |
| `RoleHasPermission` | `role_has_permissions` | No | role_id, permission_id (composite PK) |
| `PasswordReset` | `password_resets` | Yes | id, email, token (unique), expires_at, used |
| `UserSession` | `user_sessions` | No | id, user_id, expires_at (one row per login) |
| `Notification` | `notifications` | Yes | id, user_id, type, title, message, data (JSON), read_at |

### New HadirYuk Models (to be implemented)

```mermaid
erDiagram
    USERS ||--o{ ATTENDANCES : has
    USERS ||--o{ USER_HAS_ROLES : assigned
    USERS ||--o{ EMPLOYEE_SHIFTS : assigned
    USERS ||--o{ NOTIFICATIONS : receives
    USERS ||--o| USER_PROFILES : has

    ROLES ||--o{ USER_HAS_ROLES : contains
    ROLES ||--o{ ROLE_HAS_PERMISSIONS : contains
    PERMISSIONS ||--o{ ROLE_HAS_PERMISSIONS : belongs

    SHIFTS ||--o{ USER_SHIFT_ASSIGNMENTS : assigned

    OFFICE_LOCATIONS ||--o{ ATTENDANCES : recorded_at
    ATTENDANCES ||--o{ ATTENDANCE_CORRECTIONS : corrected
    USERS ||--o{ ATTENDANCE_CORRECTIONS : corrects
    OFFICE_LOCATIONS ||--o{ QR_CODES : generates


    QR_CODES ||--o| ATTENDANCES : scanned_at

    USERS {
        bigint id PK
        string email UK
        string password
        string name
        string avatar
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    USER_PROFILES {
        bigint user_id PK,FK
        string department
        string position
        string phone
        date join_date
        string profile_photo_url
        text face_embedding
        datetime created_at
        datetime updated_at
    }

    ROLES {
        bigint id PK
        string name UK
        string description
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    PERMISSIONS {
        bigint id PK
        string name UK
        string description
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    USER_HAS_ROLES {
        bigint user_id PK,FK
        bigint role_id PK,FK
        datetime created_at
    }

    ROLE_HAS_PERMISSIONS {
        bigint role_id PK,FK
        bigint permission_id PK,FK
        datetime created_at
    }

    SHIFTS {
        bigint id PK
        string name UK
        time start_time
        time end_time
        int break_duration
        int flexi_minutes
        string color_code
        int total_hours
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    USER_SHIFT_ASSIGNMENTS {
        bigint id PK
        bigint user_id FK
        bigint shift_id FK
        date start_date
        date end_date
        boolean is_active
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    OFFICE_LOCATIONS {
        bigint id PK
        string name
        string address
        decimal latitude
        decimal longitude
        int radius_meters
        boolean is_active
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    ATTENDANCES {
        bigint id PK
        bigint user_id FK
        bigint shift_id FK
        varchar shift_start
        varchar shift_end
        bigint office_id FK
        date date
        datetime time_in
        datetime time_out
        decimal lat_in
        decimal lng_in
        decimal lat_out
        decimal lng_out
        varchar image_in
        varchar image_out
        varchar status
        decimal distance_meters
        varchar method_in
        varchar method_out
        varchar duration
        int overtime_minutes
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    ATTENDANCE_CORRECTIONS {
        bigint id PK
        bigint attendance_id FK
        bigint corrected_by FK
        text reason
        datetime created_at
        datetime old_time_in
        datetime old_time_out
        varchar old_status
        varchar old_status_out
        int old_duration_minutes
        int old_overtime_minutes
        datetime new_time_in
        datetime new_time_out
        varchar new_status
        varchar new_status_out
        int new_duration_minutes
        int new_overtime_minutes
    }

    QR_CODES {
        bigint id PK
        bigint office_id FK
        bigint created_by FK
        string code_value UK
        string signature
        datetime expires_at
        boolean is_active
        datetime revoked_at
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }

    NOTIFICATIONS {
        bigint id PK
        bigint user_id FK
        string type
        string title
        string message
        json data
        datetime read_at
        datetime created_at
        datetime deleted_at
    }

    PASSWORD_RESETS {
        bigint id PK
        string email
        string token UK
        datetime expires_at
        boolean used
        datetime created_at
        datetime used_at
        datetime deleted_at
    }
```

### Enum Values

| Field | Possible Values |
|-------|-----------------|
| `ATTENDANCES.status` | `present`, `late`, `absent` |
| `NOTIFICATIONS.type` | `info`, `warning`, `success`, `error` |
> **Note**: `ATTENDANCES.method_in` / `method_out` store how each side was recorded: `gps`, `qr`, `manual` (HR correction) or empty (unknown).

## 4. API Contract

> All endpoints use base path `/api/` (not `/api/v1/`). Responses follow the boilerplate `Response` envelope.

### §4.1 Authentication Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/auth/login` | POST | ❌ | - | `{ "email": "string", "password": "string" }` | `{ "code": 200, "message": "...", "data": { "token": "...", "refresh_token": "...", "user": { "id": 1, "name": "...", "email": "...", "roles": ["..."] } } }` |
| `/api/auth/logout` | POST | ❌ | - | `{ "refresh_token": "string" }`, or no body and a bearer access token | `{ "code": 200, "message": "Logout successful" }` |
| `/api/auth/refresh` | POST | ❌ | - | `{ "refresh_token": "string" }` | `{ "code": 200, "message": "...", "data": { "token": "..." } }` |
| `/api/auth/forgot-password` | POST | ❌ | - | `{ "email": "string" }` | `{ "code": 200, "message": "Reset password email sent" }` (same answer for an unknown email; max 3 per email per hour) |
| `/api/auth/reset-password` | POST | ❌ | - | `{ "token": "string", "new_password": "string" }` | `{ "code": 200, "message": "Password reset successfully" }` |

### §4.2 Attendance Endpoints

> **Note:** Photo field in check-in/check-out endpoints uses `image` (UUID) obtained from `POST /api/upload`. Frontend MUST upload photo first via `/api/upload`, then pass the returned `uuid` as `image` field to check-in/check-out. Photo is for **evidence purposes only**. No face recognition matching is performed unless the optional face recognition feature is enabled.
>
> **Multi-Session:** The attendance system supports multiple sessions per day (one per shift). The unique constraint is `(user_id, date, shift_id)`. The backend auto-detects the applicable shift based on the current time window.
>
> **Geolocation:** Server validates location using Haversine formula against the nearest active office location. User must be within the office's `radius_meters` to check-in/out.

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/attendance/checkin` | POST | ✅ | `attendance.checkin` | `{ "lat": float, "lng": float, "image": "uuid-string" }` | `{ "code": 201, "message": "Check-in berhasil", "data": { "id": 1, "time_in": "...", "status": "present", "distance_meters": 45.2 } }` |
| `/api/attendance/checkout` | POST | ✅ | `attendance.checkout` | `{ "lat": float, "lng": float, "image": "uuid-string", "checkout_reason": "overtime\|forgot" (optional) }` | `{ "code": 200, "message": "Check-out berhasil", "data": { "id": 1, "time_out": "...", "duration": "8h 0m", "overtime_minutes": 0 } }` |
| `/api/attendance/today` | GET | ✅ | baseline | - | `{ "code": 200, "message": "...", "data": { "sessions": [...], "current_action": { "action": "checkin\|checkout\|waiting\|done", "shift": {...}, "cross_day_session": {...} }, "todays_shifts": [{ ..., "status": "not_started\|active\|completed\|missed" }] } }` |
| `/api/attendance/nearest-office` | POST | ✅ | baseline | `{ "latitude": float, "longitude": float }` | `{ "code": 200, "message": "Nearest office found", "data": { "id": 1, "name": "...", "latitude": float, "longitude": float, "radius_meters": 100, "distance": 45.2 } }` |

> **Note:** QR code check-in/out: `POST /api/attendance/checkin/qr` and `/api/attendance/checkout/qr`, with `{ "code_value": "string" }` instead of location and photo. History, stats, correction and late-statistics endpoints exist too; see `be/internal/routes`.

> **Photo Validation:** Backend validates the `image` UUID by checking file existence in `storage/tmp`, verifying file extension (`.jpg`, `.jpeg`, `.png`, `.webp`), and ensuring file size ≤ 5MB. On success, the file is moved from `storage/tmp` to `storage/attendance-evidence`.

> **Check-in Window Logic:** User can check-in within `[shiftStart - flexi_minutes, shiftEnd]`. Status is `present` up to and including the minute of `shiftStart`, `late` from one minute after it (08:00 shift: late from 08:01); `flexi_minutes` does not excuse lateness. Check-in outside this window is rejected.

> **Check-out Window Logic:** User can check-out from `shiftEnd - flexi_minutes` onwards. Check-out before that is rejected. Check-out before `shiftEnd` is `early_leave`; after `shiftEnd`, `overtime_minutes` is counted from `shiftEnd`. More than 6 hours after `shiftEnd` the request needs `checkout_reason`; without it the answer is 422 with `errors.checkout_reason`, and nothing is saved. `overtime` counts as usual; `forgot` counts up to `shiftEnd` without overtime and sets `status_out` to `forgot`. More than 24 hours after `shiftEnd` it always counts as forgotten. The same applies to `/api/attendance/checkout/qr`.

> **Recorded Shift Hours:** `shift_start`/`shift_end` are copied from the shift when the attendance is created. Lateness, check-out and corrections use them, so editing a shift does not change attendances that already exist.

> **Method:** `method_in`/`method_out` are `gps`, `qr`, `manual` (an HR correction filled or changed the time) or empty (unknown or absent).

> **Correction Log:** each correction adds a row to `attendance_corrections` with the values before and after, in the same transaction. Corrections made before this table exist only as `corrected_*` on the attendance.

> **Auto-Detect Shift:** Backend uses `findApplicableShift()` to determine which shift the user should check-in/out based on the current time. No `shift_id` is required from the frontend.

> **Cross-Day Support:** Active sessions are checked across ALL dates (not just today). If a user has an unchecked-out session from a previous day, they must check-out that session before starting a new one.

### §4.3 Shift Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/shifts` | POST | ✅ | `shift.create` | `{ "name": "string", "start_time": "08:00", "end_time": "17:00", "break_duration": 60, "flexi_minutes": 15, "color_code": "#FF0000" }` | `{ "code": 201, "message": "...", "data": { "id": 1, ... } }` |
| `/api/shifts` | GET | ✅ | baseline | `?page=1&page_size=20` | Paginated response |
| `/api/shifts/:id` | GET | ✅ | baseline | - | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/shifts/:id` | PUT | ✅ | `shift.update` | `{ "name": "string", "start_time": "08:00", "end_time": "17:00", "break_duration": 60, "flexi_minutes": 15 }` | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/shifts/:id` | DELETE | ✅ | `shift.delete` | - | `{ "code": 200, "message": "Shift deleted successfully" }` |
| `/api/shifts/assignments` | POST | ✅ | `shift-assign.create` | `{ "users": [1,2,3], "shift": 1, "start_date": "...", "end_date": "..." }` | 201: `{ "code": 201, "message": "...", "data": { "assigned": [{ "id": 1, "user_id": 1, ... }], "skipped": [{ "user_id": 2, "name": "...", "reason": "..." }] } }`; 422 if nothing was assigned |
| `/api/shifts/assignments/:id` | PUT | ✅ | `shift-assign.update` | `{ "users": [1,2,3], "shift": 1, "start_date": "...", "end_date": "..." }` | `{ "code": 200, "message": "Shift assignment updated successfully" }` |
| `/api/shifts/assignments/:id` | DELETE | ✅ | `shift-assign.delete` | - | `{ "code": 200, "message": "Shift assignment deleted successfully" }` |

> **Note:** Both `start_date` and `end_date` are required fields.
| `/api/shifts/schedule` | GET | ✅ | baseline | `?date_from=YYYY-MM-DD&date_to=YYYY-MM-DD&page=1&page_size=50` (max. one year) | Paginated, sorted by name |
| `/api/shifts/assignments` | GET | ✅ | `shift-assign.index` | `?page=1&page_size=20&search=string` | Paginated response |
| `/api/shifts/assignments/:user_id` | GET | ✅ | `shift-assign.index` | - | `[{ "id": 1, "user_id": 1, "shift_id": 1, "start_date": "...", "end_date": "...", "is_active": true }]` |
| `/api/shifts/assignments/:user_id/active` | GET | ✅ | `shift-assign.index` | - | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |

> **Note:** Schedule and assignment endpoints only return the caller's own data (403 for another user's) unless the caller has `attendance.view-all` or may create, update or delete assignments. The shift of an assignment that has already started cannot be changed: end it and create a new one.

### §4.4 User Management Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/users` | POST | ✅ | `user.create` | `{ "name": "string", "email": "string", "phone": "string", "department": "string", "position": "string" }` | `{ "code": 201, "message": "...", "data": { "id": 1, ... } }` |
| `/api/users` | GET | ✅ | `user.index` | `?page=1&page_size=20&search=string` | Paginated response |
| `/api/users/:id` | GET | ✅ | `user.index` | - | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/users/:id` | PUT | ✅ | `user.update` | `{ "name": "string", "phone": "string", "department": "string", "position": "string", "roles": [1, 2] }` | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/users/:id` | DELETE | ✅ | `user.delete` | - | `{ "code": 200, "message": "User deactivated successfully" }` |
| `/api/users/:id/face-photo` | POST | ✅ | baseline | `multipart/form-data: { "photo": file }` | `{ "code": 200, "message": "Profile photo uploaded successfully", "data": { "photo_url": "..." } }` |

### §4.5 UAM (Role & Permissions) Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/roles` | POST | ✅ | `role.create` | `{ "name": "string", "description": "string" }` | `{ "code": 201, "message": "...", "data": { "id": 1, ... } }` |
| `/api/roles` | GET | ✅ | `role.index` | `?page=1&page_size=20` | Paginated response |
| `/api/roles/:id` | GET | ✅ | `role.index` | - | `{ "code": 200, "message": "...", "data": { "id": 1, "permissions": [...] } }` |
| `/api/roles/:id` | PUT | ✅ | `role.update` | `{ "name": "string", "description": "string", "permissions": [1, 2, 3] }` | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/roles/:id` | DELETE | ✅ | `role.delete` | - | `{ "code": 200, "message": "Role deleted successfully" }` |
| `/api/permissions` | GET | ✅ | `permission.index` | - | Paginated response |
| `/api/permissions` | POST | ✅ | `permission.create` | `{ "name": "string", "description": "string" }` | `{ "code": 201, "message": "...", "data": { "id": 1, ... } }` |
| `/api/permissions/:id` | PUT | ✅ | `permission.update` | `{ "name": "string", "description": "string" }` | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/permissions/:id` | DELETE | ✅ | `permission.delete` | - | `{ "code": 200, "message": "Permission deleted successfully" }` |

### §4.6 Location Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/locations` | POST | ✅ | `location.create` | `{ "name": "string", "address": "string", "latitude": float, "longitude": float, "radius_meters": 100 }` | `{ "code": 201, "message": "...", "data": { "id": 1, ... } }` |
| `/api/locations` | GET | ✅ | `location.index` | `?page=1&page_size=20` | Paginated response |
| `/api/locations/:id` | GET | ✅ | `location.index` | - | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/locations/:id` | PUT | ✅ | `location.update` | `{ "name": "string", "address": "string", "latitude": float, "longitude": float, "radius_meters": 100 }` | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/locations/:id` | DELETE | ✅ | `location.delete` | - | `{ "code": 200, "message": "Location deleted successfully" }` |

### §4.7 QR Code Management Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/qr-codes/generate` | POST | ✅ | `qrcode.generate` | `{ "office": 1, "end_date": "YYYY-MM-DD", "end_time": "HH:MM" }` | `{ "code": 201, "message": "...", "data": { "id": 1, "code_value": "...", "expires_at": "..." } }` |
| `/api/qr-codes` | GET | ✅ | `qrcode.view` | `?office=1&page=1&page_size=20` | Paginated response |
| `/api/qr-codes/:id/revoke` | POST | ✅ | `qrcode.revoke` | `{}` | `{ "code": 200, "message": "QR code revoked successfully" }` |

> **Note:** QR code image is generated on the **frontend** using the `qrcode` npm library from `code_value`. This reduces server CPU load and response size. Backend only stores and returns the `code_value` UUID string.

### §4.8 Dashboard Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/dashboard/employee` | GET | ✅ | baseline | - | `{ "code": 200, "message": "...", "data": { "today_status": "...", "check_in_time": "...", "shift": {...}, "monthly_summary": {...}, "week_schedule": [...] } }` |
| `/api/dashboard/hr` | GET | ✅ | `dashboard.view-hr` | `?date=YYYY-MM-DD` | `{ "code": 200, "message": "...", "data": { "today_stats": {...}, "weekly_chart": [...], "not_attended": [...] } }` |
| `/api/dashboard/admin` | GET | ✅ | `dashboard.view-admin` | `?date=YYYY-MM-DD` | `{ "code": 200, "message": "...", "data": { "system_stats": {...}, "recent_activity": [...], "system_health": {...} } }` |

### §4.9 Report Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/attendance/reports` | GET | ✅ | `report.view` | `?date_from=...&date_to=...&user=1&department=...&status=...` | `{ "code": 200, "message": "...", "data": [...], "metadata": { "total": 100, ... } }` |
| `/api/attendance/reports/export` | GET | ✅ | `report.export-excel` | same filters | `File download (.xlsx)` |
| `/api/attendance/reports/export/pdf` | GET | ✅ | `report.export-pdf` | same filters | `File download (.pdf)` |
| `/api/attendance/reports/departments` | GET | ✅ | `report.view` | - | `{ "data": ["Finance", "IT"] }` |
| `/api/attendance/:id/corrections` | GET | ✅ | owner or `attendance.view-all` | - | `{ "data": [{ "id", "corrected_by", "corrected_by_name", "reason", "created_at", "old": {...}, "new": {...} }] }` |

### §4.10 Profile Endpoints

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/me` | GET | ✅ | baseline | - | `{ "code": 200, "message": "...", "data": { "id": 1, "name": "...", "email": "...", "avatar": "..." } }` |
| `/api/me` | PUT | ✅ | baseline | `{ "name": "string", "avatar": "string" }` | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/me/change-password` | POST | ✅ | baseline | `{ "current_password": "string", "new_password": "string" }` | `{ "code": 200, "message": "Password changed successfully" }` |

### §4.11 Notification Endpoints (boilerplate existing)

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/notifications` | GET | ✅ | - | `?page=1&page_size=20&type=...&read=true` | Paginated response |
| `/api/notifications/unread-count` | GET | ✅ | - | - | `{ "code": 200, "message": "...", "data": { "count": 5 } }` |
| `/api/notifications/:id` | GET | ✅ | - | - | `{ "code": 200, "message": "...", "data": { "id": 1, ... } }` |
| `/api/notifications/:id/read` | PATCH | ✅ | - | - | `{ "code": 200, "message": "Notification marked as read" }` |
| `/api/notifications/mark-all-read` | PATCH | ✅ | - | - | `{ "code": 200, "message": "All notifications marked as read" }` |
| `/api/notifications/:id` | DELETE | ✅ | - | - | `{ "code": 200, "message": "Notification deleted" }` |

### §4.12 System Endpoints (boilerplate existing)

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/health` | GET | ❌ | - | - | `{ "code": 200, "message": "OK", "data": { "status": "healthy", "components": {...} } }` |
| `/.well-known/jwks.json` | GET | ❌ | - | - | JWKS public key response |
| `/api/upload` | POST | ✅ | baseline | `multipart/form-data: { "file": file }` | `{ "code": 200, "message": "File uploaded successfully", "data": { "uuid": "uuid-string", "url": "<APP_URL>/storage/public/tmp/...?expires=...&signature=..." } }` |

### §4.13 Face Recognition Endpoints (Optional / Could Have)

> **Note:** These endpoints are ONLY used when face recognition feature is enabled. Core check-in/out works WITHOUT face recognition.

| Endpoint | Method | Auth | Permission | Request Payload | Success Response |
|----------|--------|------|------------|-----------------|------------------|
| `/api/face-recognition/enable` | POST | ✅ | baseline | `{ "enabled": true }` | `{ "code": 200, "message": "Face recognition enabled" }` |
| `/api/face-recognition/status` | GET | ✅ | baseline | - | `{ "code": 200, "message": "...", "data": { "enabled": false, "has_face_embedding": true } }` |

## 5. Permission-to-API Mapping

> **Note:** Endpoints dengan permission `baseline` tidak memerlukan permission spesifik — semua authenticated user dapat mengaksesnya.

| Permission | Protected Endpoints |
|------------|---------------------|
| `attendance.checkin` | POST /api/attendance/checkin |
| `attendance.checkout` | POST /api/attendance/checkout |
| `attendance.view-all` | GET /api/attendance/history?user=all; other employees in GET /api/shifts/schedule and /api/shifts/assignments* |
| `attendance.export` | GET /api/reports/attendance/export/* (NOT YET IMPLEMENTED) |
| `attendance.correct` | PUT /api/attendance/:id/correct |
| `shift.create` | POST /api/shifts |
| `shift.update` | PUT /api/shifts/:id |
| `shift.delete` | DELETE /api/shifts/:id |
| `shift-assign.create` | POST /api/shifts/assignments |
| `shift-assign.update` | PUT /api/shifts/assignments/:id |
| `shift-assign.delete` | DELETE /api/shifts/assignments/:id |
| `shift-assign.index` | GET /api/shifts/assignments, GET /api/shifts/assignments/:user_id, GET /api/shifts/assignments/:user_id/active |
| `user.index` | GET /api/users, GET /api/users/:id |
| `user.create` | POST /api/users |
| `user.update` | PUT /api/users/:id (accepts `roles` array inline) |
| `user.delete` | DELETE /api/users/:id |
| `role.index` | GET /api/roles, GET /api/roles/:id |
| `role.create` | POST /api/roles |
| `role.update` | PUT /api/roles/:id (accepts `permissions` array inline) |
| `role.delete` | DELETE /api/roles/:id |
| `permission.index` | GET /api/permissions |
| `permission.create` | POST /api/permissions |
| `permission.update` | PUT /api/permissions/:id |
| `permission.delete` | DELETE /api/permissions/:id |
| `location.index` | GET /api/locations, GET /api/locations/:id |
| `location.create` | POST /api/locations |
| `location.update` | PUT /api/locations/:id |
| `location.delete` | DELETE /api/locations/:id |
| `dashboard.view-hr` | GET /api/dashboard/hr |
| `dashboard.view-admin` | GET /api/dashboard/admin |
| `report.view` | GET /api/attendance/reports, GET /api/attendance/reports/departments |
| `report.export-excel` | GET /api/attendance/reports/export |
| `report.export-pdf` | GET /api/attendance/reports/export/pdf |
| `qrcode.generate` | POST /api/qr-codes/generate |
| `qrcode.view` | GET /api/qr-codes |
| `qrcode.revoke` | POST /api/qr-codes/:id/revoke |
| `late-statistic.view` | GET /api/attendance/late-statistics |
| `audit.view` | GET /api/audit-logs |

## 6. API Response Standard

### Success Response Envelope

```json
{
  "code": 200,
  "message": "Roles fetched successfully",
  "data": []
}
```

### Paginated Response Envelope

```json
{
  "code": 200,
  "message": "Roles fetched successfully",
  "data": [],
  "metadata": {
    "total": 4,
    "page": 1,
    "page_size": 12,
    "total_pages": 1
  }
}
```

### Validation Error Response (422)

```json
{
  "code": 422,
  "message": "Validation failed",
  "errors": {
    "field": ["message 1", "message 2"]
  }
}
```

### HTTP Status Code Mapping

| Status | Usage |
|--------|-------|
| 200 | Success (GET, PUT, PATCH, POST) |
| 201 | Created (POST) |
| 204 | No Content (DELETE) |
| 400 | Bad Request (invalid payload format) |
| 401 | Unauthorized (missing/invalid token) |
| 403 | Forbidden (insufficient permission) |
| 404 | Not Found |
| 409 | Conflict (duplicate resource) |
| 422 | Unprocessable Entity (validation error) |
| 429 | Too Many Requests (rate limit) |
| 500 | Internal Server Error |

## 7. Infrastructure & Security

### JWT Authentication (RS256 Asymmetric)

```
Key Management:
- RSA 2048-bit key pair generated via cmd/genkey/main.go
- Private key: encrypted with AES-256 + passphrase, stored at storage/keys/private.pem
- Public key: PEM format, stored at storage/keys/public.pem
- Key ID (kid): SHA-256 fingerprint of public key (first 8 hex chars)

Access Token:
- Algorithm: RS256
- Expiry: 24 hours (configurable via JWT_EXPIRY_HOURS)
- Payload: { user_id, email, sid, typ: "access", iat, exp }
- Header: { alg: "RS256", kid: "..." }

Refresh Token:
- Algorithm: RS256
- Expiry: 168 hours (7 days)
- Payload: { user_id, email, sid, typ: "refresh", iat, exp }

Session Validation:
- One row in user_sessions per login; its id is the "sid" claim of both tokens
- Every request checks typ, and that the session exists, belongs to the user and is not expired (MySQL, not Redis)
- Refresh accepts only a refresh token and extends the session by JWT_REFRESH_EXPIRATION
- Logout deletes this session; password change, admin password change, reset and user deletion delete all of the user's
- A user keeps the 20 newest sessions; a login deletes older ones. Expired rows are deleted daily by `/cleartmp`. If the check itself fails the answer is 500, not 401
```

### Password Policy

- Minimum 6 characters
- Bcrypt cost factor: 10 (`helpers.PasswordCost`, the same everywhere)
- Default password generated for new employees (sent via email or shown once)

### Data Encryption

- Passwords: bcrypt hashing
- Face embeddings: stored as text in database (optional, only if face recognition enabled)
- JWT keys: RSA asymmetric, private key AES-256 encrypted
- Database connection: configurable SSL

### API Security

- CORS: configurable origins via `CORS_ALLOWED_ORIGINS`
- Rate limiting: fixed window per address (in-memory; an IPv6 /64 counts as one address), configurable via `RATE_LIMIT_REQUESTS` / `RATE_LIMIT_WINDOW`; `/storage/public` is not counted
- Visitor address: gin `ClientIP()` with `TRUSTED_PROXIES`; empty trusts nobody and logs a warning at start
- Failed logins: 5 per email + address, 15 per email + IPv6 /48 and 30 per email within 15 minutes (in-memory), then 429; an address that logged in to the email within 30 days has only the first limit; unknown emails behave the same
- Stored files: `/storage/public/*` needs a link signed by `helpers.GetFileURL` (HMAC-SHA256 over path and expiry, key derived from `QR_SECRET_KEY`), valid for 8 to 12 hours; otherwise 403. Store the path, never the link. The Content-Type follows the image extension, never the content; uploads must contain a JPEG, PNG, GIF or WebP image
- Input validation: go-playground/validator with JSON tag names
- SQL injection prevention: GORM parameterized queries
- Permission middleware: per-endpoint permission checks via `RequirePermission(acc, "permission.name")`

### Database Configuration

```
Connection Pool:
- Max Open Connections: 25
- Max Idle Connections: 10
- Connection Lifetime: 1 hour
```

### Indexing Strategy

| Table | Index | Type |
|-------|-------|------|
| users | email | UNIQUE |
| permissions | name | UNIQUE |
| roles | name | UNIQUE |
| password_resets | token | UNIQUE |
| user_sessions | user_id | BTREE |
| user_sessions | expires_at | BTREE |
| attendances | user_id + date + shift_id | COMPOSITE UNIQUE (idx_user_date_shift) |
| attendances | date | BTREE |
| attendances | user_id | BTREE |
| attendances | shift_id | BTREE |
| attendances | office_id | BTREE |
| user_shift_assignments | user_id + shift_id | BTREE |
| qr_codes | code_value | UNIQUE |
| qr_codes | office_id + is_active + expires_at | COMPOSITE |
| office_locations | name | BTREE |
| shifts | name | UNIQUE |

### Environment Variables

```env
# Server
PORT=8080
GIN_MODE=release

# Database
DB_CONNECTION=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=hadiryuk_user
DB_PASSWORD=your_secure_password
DB_NAME=hadiryuk_db

# Redis
REDIS_ENABLED=true
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT (RS256)
JWT_PRIVATE_KEY_PATH=storage/keys/private.pem
JWT_PUBLIC_KEY_PATH=storage/keys/public.pem
JWT_PASSPHRASE=your_passphrase
JWT_EXPIRY_HOURS=24
JWT_REFRESH_EXPIRY_HOURS=168

# Email
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your_email@gmail.com
SMTP_PASSWORD=your_app_password
SMTP_FROM=HadirYuk <noreply@hadiryuk.com>

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:5173

# Rate Limiting
RATE_LIMIT_REQUESTS=300
RATE_LIMIT_WINDOW=60

# Face Recognition (OPTIONAL — not required for core check-in)
FACE_RECOGNITION_ENABLED=false
FACE_MODEL_PATH=./models/face_model.dat
FACE_THRESHOLD=0.85
FACE_PHOTO_MAX_SIZE=2097152

# File Storage
STORAGE_PATH=./storage
MAX_UPLOAD_SIZE=2097152

# Logging
LOG_LEVEL=info
```

### Health Check Endpoints

| Endpoint | Description |
|----------|-------------|
| `/health` | Basic health check (DB ping, Redis ping) |

### Migration & Seed

```
Migration CLI (cmd/migration/main.go):
- up: Apply pending goose migrations (cmd/migration/migrations/*.sql)
- down: Rollback last migration
- status: Show applied and pending migrations
- up --seed: up, then run seeders (permissions, roles, users, role-permission mapping, user-role mapping)
- refresh: Rollback all, then up --seed

Default Seed Data:
- Permissions: user.*, role.*, permission.* (12 CRUD permissions)
- Roles: Super Admin, Admin, Editor, Viewer
- Users: suAdmin@app.com, admin@app.com, editor@app.com, viewer@app.com
```
