package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_wangku_schema", Run: wangkuSchemaUp},
}
