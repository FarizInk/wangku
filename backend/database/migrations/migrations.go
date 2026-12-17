package migrations

import (
	"go.laravel.com/db"
)

// All are the application's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_12_16_000001_create_users_table", Run: createUsersTable},
	{Name: "2026_12_16_000002_create_sessions_table", Run: createSessionsTable},
	{Name: "2026_12_16_000003_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_16_000004_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_16_000005_create_photos_table", Run: createPhotosTable},
	{Name: "2026_12_16_000006_create_transactions_table", Run: createTransactionsTable},
	{Name: "2026_12_16_000007_create_items_table", Run: createItemsTable},
	{Name: "2026_12_16_000008_create_settings_table", Run: createSettingsTable},
}
