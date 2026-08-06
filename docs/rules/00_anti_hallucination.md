# 00 - Strict Anti-Hallucination Constraints

<CRITICAL_RULES>
You MUST strictly follow these negative constraints. Any violation is considered a critical system failure.

1. **NO GORM IN HANDLERS**: Handlers (Controllers) MUST NEVER call `db.Create()`, `db.Save()`, etc. All database operations MUST be extracted to the `Repository` layer.
2. **NO PHYSICAL DELETES**: You are STRICTLY FORBIDDEN from writing physical `DELETE FROM` SQL queries. You MUST use GORM's `DeletedAt` for Soft Delete.
3. **NO UNPROTECTED TRANSACTIONS**: Every database transaction (`db.Begin()`) MUST immediately be followed by a `defer` block that recovers from panics and executes `tx.Rollback()`.
4. **NO TRUSTING FILE EXTENSIONS**: You MUST NEVER trust user-provided file extensions for uploads. You MUST use `http.DetectContentType` to check Magic Bytes.
5. **NO CACHE STAMPEDES**: You MUST NOT use static TTL for EMSifa region cache. You MUST implement Expiry Jitter (Base TTL + Random Offset).
</CRITICAL_RULES>
