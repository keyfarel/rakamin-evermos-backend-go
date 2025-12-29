## 🛠️ Project Tech Stack
- **Language:** Go (Golang)
- **Framework:** Gorilla Mux (Routing)
- **ORM:** GORM (MySQL)
- **Architecture:** Clean Architecture (Entity, Repository, Service, Handler)
- **Security:** JWT Authentication & Password Hashing (Bcrypt)

## 📂 Project Structure Standard
- `app/main.go`: Entry point
- `internal/entity/`: Database Models
- `internal/repository/`: Data Access Layer
- `internal/service/`: Business Logic
- `internal/handler/`: HTTP Controller
- `internal/middleware/`: Auth Guard (JWT & Admin Check)
- `internal/utils
- `internal/config
- test/api_tester.pt
- .env
- go.mod
- go.sum
- docs/

## 📂 File Naming & SOP Convention
- **01 - 89**: Task Coding (Step-by-step feature development).
- **90 - 99**: Documentation, Refactoring, & Emergency Fixes.
- **Example**: `01_setup_database.md`, `02_auth_register.md`.

## ⚠️ CRITICAL RULES (DO NOT IGNORE)
1. **NO TRUNCATION**: Always return FULL CODE for the file being edited.
2. **CLEAN ARCHITECTURE**: Logic must be in Service, not in Handler or Repository.
3. **SECURITY FIRST**: All private resources must check `UserID` to prevent unauthorized access to other people's data.
4. **CONTEXT AWARE**: Check existing interfaces and entities before creating new methods.
5. **JSDoc/GoDoc**: Add professional comments for every function created.