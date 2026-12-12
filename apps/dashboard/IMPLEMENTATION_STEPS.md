# Dashboard — implementation steps

## Zero-click local UI
```bash
cd apps/dashboard && npm install && npm run dev
```
Open http://localhost:3000 — sign-in via configured NextAuth.

## Add a read view
1. Create `src/app/<route>/page.tsx` server component.
2. `getServerSession` + `can(roles, "<domain>.read")`.
3. Data only from `query_layer` or `apiForSession` (proxy).
4. Link in `SidebarNav`.

## Add control (audited)
1. Form POSTs to `/api/proxy/...` only.
2. Backend must call planner/ingestion audited path.
3. Extend `rbac.ts` with a **control** action (not a read action).

## Verify
- Auditor can open `/audit` and `/platforms`, cannot submit policy forms.
- Operator can open `/c2` task buttons only if `action.create` allowed.
