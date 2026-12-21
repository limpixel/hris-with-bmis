feat(web): adopt BMIS HRIS UI and wire API-backed modules

Replace the scaffold pages with the BMIS operational UI and connect
authentication, payroll components, and pay grades to apps/api.
Attendance, leave, overtime, roster, and organization modules keep
local repositories until the matching API routes exist.

Switch the web build to Tailwind v3 with PostCSS so the copied UI's
v3 directives and theme compile. Fix the API startup call after the
router signature change.
