//go:build all
// +build all

package tests

import "github.com/siro-cc/gin-boilerplate/db"

func deleteUserByEmail(email string) error {
	if db.GetDB() == nil {
		return nil
	}

	_, err := db.GetDB().Exec(db.GetDB().Rebind("DELETE FROM users WHERE email=?"), email)
	return err
}
