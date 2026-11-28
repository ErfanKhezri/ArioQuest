---
type: "explain"
date: "2026-10-29T07:51:28.458181+00:00"
question: "Explain AuthService"
contributor: "graphify"
outcome: "useful"
source_nodes: ["Service", "NewService"]
---

# Q: Explain AuthService

## Answer

No node named AuthService; matched auth.Service (backend/internal/auth/service.go L19), community 19 Auth Service & Repository, degree 13. Business layer between Handler and Repository: SignUp/SignIn validate, bcrypt-hash/compare passwords, then startSession creates a random token stored as sha256 hash with 30-day expiry; Authenticate resolves token to User via FindUserBySession; SignOut deletes the session. Built by NewService in newRouter (cmd/server/main.go).

## Outcome

- Signal: useful

## Source Nodes

- Service
- NewService