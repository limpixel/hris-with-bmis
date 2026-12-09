# Ponytail Mode Summary

## Task: HRIS Backend Connect to Frontend - Move bug report to sidebar

### Changes Made

1. **apps/web/src/App.vue** - Removed bug report from header
   - Header now only shows "Status sistem" link
   - Removed now-unused `useFeatureFlag` import

2. **apps/web/src/components/AppSidebar.vue** - Added bug report button under User section
   - Added `useFeatureFlag` import from `@/features/feature-flags/composables/useFeatureFlag`
   - Added `bugReportEnabled` from `useFeatureFlag('bug_report')`
   - Added missing `</div>` closing tag for user container div (build fix - original template had unclosed div)
   - Added "Laporkan bug ke Admin HRIS" button, rendered only when backend flag is enabled (`v-if="bugReportEnabled"`)
   - Click navigates to existing `/bug-report` route

### Backend ↔ Frontend Connection

- **Backend**: Go API `/v1/feature-flags` (defined in `openapi.yaml`, auto-generated into `schema.gen.ts`)
- **Frontend**: `useFeatureFlag('bug_report')` composable fetches the flag from the API
- **Behavior**: 
  - Flag enabled → "Laporkan bug ke Admin HRIS" button appears in sidebar
  - Flag disabled → button hidden (safe default)
  - Click → navigates to `/bug-report` page (already existed in `router/index.ts`)

### Build

- ✓ `pnpm build` passes successfully

### What Was Skipped

- Not regenerating all backend endpoints or connecting unrelated features
- Only the minimal feature-flag UI connection that was already partially built (imports, schema, composable) but UI-gated was completed