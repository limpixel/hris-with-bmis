package router

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/access"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/auth"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/bmis"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/payroll"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/refdata"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/salary_component"
)

func New(ctx context.Context, rdb *redis.Client, pgxPool *pgxpool.Pool, logger *slog.Logger, tokenTTL time.Duration) http.Handler {
	db := database.Pool{Pgx: pgxPool}
	sm := auth.NewSessionManager(rdb)
	authHandler := auth.NewHandler(logger, &db, sm, tokenTTL)
	salaryHandler := salary_component.NewHandler(&db)
	accessHandler := access.NewHandler(&db)
	refHandler := refdata.NewHandler(&db)
	bmisHandler := bmis.NewHandler(&db)
	payrollHandler := payroll.NewHandler(&db)

	requireAdmin := auth.RequireAdmin(logger, rdb, &db, tokenTTL)
	admin := func(h http.HandlerFunc) http.Handler { return requireAdmin(h) }

	mux := http.NewServeMux()

	// --- AUTH ROUTES: GA PERLU AUTH / REQUIREADMIN ---
	// Login pakai GET + Basic Auth, harus public (bukan dicek token)
	mux.HandleFunc("GET /api/login", authHandler.Login)
	// Logout butuh token valid, tapi kasi tau dulu kalau login work dulu
	mux.HandleFunc("DELETE /api/logout", authHandler.Logout)

	// Salary Component Routes (admin only)
	mux.Handle("GET /api/salary-components", admin(salaryHandler.List))
	mux.Handle("GET /api/salary-components/{id}", admin(salaryHandler.Get))
	mux.Handle("POST /api/salary-components", admin(salaryHandler.Create))
	mux.Handle("PUT /api/salary-components/{id}", admin(salaryHandler.Update))
	mux.Handle("DELETE /api/salary-components/{id}", admin(salaryHandler.Delete))

	// Salary Component Category Routes (admin only)
	mux.Handle("GET /api/salary-component-categories", admin(salaryHandler.ListCategories))
	mux.Handle("GET /api/salary-component-categories/{id}", admin(salaryHandler.GetCategory))
	mux.Handle("POST /api/salary-component-categories", admin(salaryHandler.CreateCategory))
	mux.Handle("PUT /api/salary-component-categories/{id}", admin(salaryHandler.UpdateCategory))
	mux.Handle("DELETE /api/salary-component-categories/{id}", admin(salaryHandler.DeleteCategory))

	// Salary Component Rule Routes (admin only)
	mux.Handle("GET /api/salary-component-rules", admin(salaryHandler.ListRules))
	mux.Handle("GET /api/salary-component-rules/{id}", admin(salaryHandler.GetRule))
	mux.Handle("POST /api/salary-component-rules", admin(salaryHandler.CreateRule))
	mux.Handle("PUT /api/salary-component-rules/{id}", admin(salaryHandler.UpdateRule))
	mux.Handle("DELETE /api/salary-component-rules/{id}", admin(salaryHandler.DeleteRule))

	// Roles (admin only)
	mux.Handle("GET /api/roles", admin(accessHandler.ListRoles))
	mux.Handle("GET /api/roles/{id}", admin(accessHandler.GetRole))
	mux.Handle("POST /api/roles", admin(accessHandler.CreateRole))
	mux.Handle("PUT /api/roles/{id}", admin(accessHandler.UpdateRole))
	mux.Handle("DELETE /api/roles/{id}", admin(accessHandler.DeleteRole))

	// Permissions (admin only)
	mux.Handle("GET /api/permissions", admin(accessHandler.ListPermissions))
	mux.Handle("GET /api/permissions/{id}", admin(accessHandler.GetPermission))
	mux.Handle("POST /api/permissions", admin(accessHandler.CreatePermission))
	mux.Handle("PUT /api/permissions/{id}", admin(accessHandler.UpdatePermission))
	mux.Handle("DELETE /api/permissions/{id}", admin(accessHandler.DeletePermission))

	// Menus (admin only)
	mux.Handle("GET /api/menus", admin(accessHandler.ListMenus))
	mux.Handle("GET /api/menus/{id}", admin(accessHandler.GetMenu))
	mux.Handle("POST /api/menus", admin(accessHandler.CreateMenu))
	mux.Handle("PUT /api/menus/{id}", admin(accessHandler.UpdateMenu))
	mux.Handle("DELETE /api/menus/{id}", admin(accessHandler.DeleteMenu))

	// Mapping (admin only)
	mux.Handle("GET /api/users/{id}/roles", admin(accessHandler.ListUserRoles))
	mux.Handle("POST /api/users/{id}/roles", admin(accessHandler.AssignUserRole))
	mux.Handle("DELETE /api/users/{id}/roles/{roleId}", admin(accessHandler.RemoveUserRole))
	mux.Handle("GET /api/roles/{id}/permissions", admin(accessHandler.ListRolePermissions))
	mux.Handle("POST /api/roles/{id}/permissions", admin(accessHandler.AssignRolePermission))
	mux.Handle("DELETE /api/roles/{id}/permissions/{permissionId}", admin(accessHandler.RemoveRolePermission))

	// Ref master data, generic CRUD per table (admin only)
	mux.Handle("GET /api/ref/{table}", admin(refHandler.List))
	mux.Handle("GET /api/ref/{table}/{id}", admin(refHandler.Get))
	mux.Handle("POST /api/ref/{table}", admin(refHandler.Create))
	mux.Handle("PUT /api/ref/{table}/{id}", admin(refHandler.Update))
	mux.Handle("DELETE /api/ref/{table}/{id}", admin(refHandler.Delete))

	// BMIS Management (admin only)
	// Leave Types
	mux.Handle("GET /api/bmis/leave-types", admin(bmisHandler.ListLeaveTypes))
	mux.Handle("GET /api/bmis/leave-types/{id}", admin(bmisHandler.GetLeaveType))
	mux.Handle("POST /api/bmis/leave-types", admin(bmisHandler.CreateLeaveType))
	mux.Handle("PUT /api/bmis/leave-types/{id}", admin(bmisHandler.UpdateLeaveType))
	mux.Handle("DELETE /api/bmis/leave-types/{id}", admin(bmisHandler.DeleteLeaveType))

	// Employee Rosters
	mux.Handle("GET /api/bmis/rosters", admin(bmisHandler.ListRosters))
	mux.Handle("GET /api/bmis/rosters/{id}", admin(bmisHandler.GetRoster))
	mux.Handle("POST /api/bmis/rosters", admin(bmisHandler.CreateRoster))
	mux.Handle("PUT /api/bmis/rosters/{id}", admin(bmisHandler.UpdateRoster))
	mux.Handle("DELETE /api/bmis/rosters/{id}", admin(bmisHandler.DeleteRoster))

	// Attendances
	mux.Handle("GET /api/bmis/attendances", admin(bmisHandler.ListAttendances))
	mux.Handle("GET /api/bmis/attendances/{id}", admin(bmisHandler.GetAttendance))
	mux.Handle("POST /api/bmis/attendances", admin(bmisHandler.CreateAttendance))
	mux.Handle("POST /api/bmis/attendances/bulk", admin(bmisHandler.CreateAttendancesBulk))
	mux.Handle("PUT /api/bmis/attendances/{id}", admin(bmisHandler.UpdateAttendance))
	mux.Handle("DELETE /api/bmis/attendances/{id}", admin(bmisHandler.DeleteAttendance))

	// Leave Requests
	mux.Handle("GET /api/bmis/leave-requests", admin(bmisHandler.ListLeaveRequests))
	mux.Handle("GET /api/bmis/leave-requests/{id}", admin(bmisHandler.GetLeaveRequest))
	mux.Handle("POST /api/bmis/leave-requests", admin(bmisHandler.CreateLeaveRequest))
	mux.Handle("PUT /api/bmis/leave-requests/{id}", admin(bmisHandler.UpdateLeaveRequest))
	mux.Handle("DELETE /api/bmis/leave-requests/{id}", admin(bmisHandler.DeleteLeaveRequest))
	// Leave Request Workflow
	mux.Handle("POST /api/bmis/leave-requests/{id}/submit", admin(bmisHandler.SubmitLeaveRequest))
	mux.Handle("POST /api/bmis/leave-requests/{id}/approve", admin(bmisHandler.ApproveLeaveRequest))
	mux.Handle("POST /api/bmis/leave-requests/{id}/reject", admin(bmisHandler.RejectLeaveRequest))
	mux.Handle("POST /api/bmis/leave-requests/{id}/cancel", admin(bmisHandler.CancelLeaveRequest))

	// Overtime Assignments
	mux.Handle("GET /api/bmis/overtime-assignments", admin(bmisHandler.ListOvertimeAssignments))
	mux.Handle("GET /api/bmis/overtime-assignments/{id}", admin(bmisHandler.GetOvertimeAssignment))
	mux.Handle("POST /api/bmis/overtime-assignments", admin(bmisHandler.CreateOvertimeAssignment))
	mux.Handle("PUT /api/bmis/overtime-assignments/{id}", admin(bmisHandler.UpdateOvertimeAssignment))
	mux.Handle("DELETE /api/bmis/overtime-assignments/{id}", admin(bmisHandler.DeleteOvertimeAssignment))
	// Overtime Assignment Workflow
	mux.Handle("POST /api/bmis/overtime-assignments/{id}/verify", admin(bmisHandler.VerifyOvertimeAssignment))
	mux.Handle("POST /api/bmis/overtime-assignments/{id}/reject", admin(bmisHandler.RejectOvertimeAssignment))
	mux.Handle("POST /api/bmis/overtime-assignments/{id}/lock", admin(bmisHandler.LockOvertimeAssignment))

	// Payroll calculation endpoint. Only admin can trigger a run calculation.
	mux.Handle("POST /api/payroll/runs/{id}/calculate", admin(payrollHandler.CalculatePayrollRun))

	// Catch-all: route yang tidak terdaftar
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Not found", http.StatusNotFound)
	})

	return httpapi.Chain(mux,
		httpapi.RequestID,
		httpapi.AccessLog(logger),
		httpapi.Recover(httpapi.NewResponder(logger), logger),
		httpapi.LimitBody(1<<20),
	)
}
