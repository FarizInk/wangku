// Package dompet serves the wallet names the Android client suggests.
package dompet

import (
	"go.laravel.com/web"

	"app/models"
	"app/transactions"
)

// Index lists the distinct wallets of the user's live transactions.
func Index(r *web.Request) *web.Response {
	dompet, err := transactions.ListDompet(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string][]string{"dompet": dompet})
}
