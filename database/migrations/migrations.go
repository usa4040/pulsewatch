package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_000001_create_workflow_tables", Run: createWorkflowTables},
	{Name: "2026_12_03_000002_create_monitors_table", Run: createMonitorsTable},
	{Name: "2026_12_03_000003_create_check_results_table", Run: createCheckResultsTable},
	{Name: "2026_12_03_000004_create_incidents_table", Run: createIncidentsTable},
	{Name: "2026_12_03_000005_create_incident_updates_table", Run: createIncidentUpdatesTable},
}
