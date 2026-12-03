package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_141147_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_03_141156_create_access_tokens_table", Run: createAccessTokensTable},
}
