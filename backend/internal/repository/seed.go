package repository

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
)

// SeedSpecies inserts built-in species if table is empty.
func SeedSpecies(db *sqlx.DB) error {
	var count int
	if err := db.Get(&count, "SELECT COUNT(*) FROM species WHERE is_custom=FALSE"); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	// The migration already inserts 10 sample species.
	return nil
}
