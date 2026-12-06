package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_212441_create_sites_table", Run: createSitesTable},
	{Name: "2026_12_05_214023_create_checks_table", Run: createChecksTable},
	{Name: "2026_12_05_225111_create_incidents_table", Run: createIncidentsTable},
	{Name: "2026_12_05_233154_create_workflow_tables", Run: createWorkflowTables},
	{Name: "2026_12_05_233205_add_alert_columns_to_incidents_table", Run: addAlertColumnsToIncidentsTable},
	{Name: "2026_12_06_120000_create_machines_tables", Run: createMachinesTables},
	{Name: "2026_12_06_130000_add_alert_columns_to_machines_table", Run: addAlertColumnsToMachinesTable},
	{Name: "2026_12_07_100000_create_systems_table", Run: createSystemsTable},
	{Name: "2026_12_08_100000_create_machine_processes_table", Run: createMachineProcessesTable},
}
