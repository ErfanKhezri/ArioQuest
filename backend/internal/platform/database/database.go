package database

import (
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func Open(path string) (*sql.DB, error) {
	connectionString := "file:" + path +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)"

	sqlDatabase, err := sql.Open("sqlite", connectionString)
	if err != nil {
		return nil, err
	}

	sqlDatabase.SetMaxOpenConns(1)

	err = migrate(sqlDatabase)
	if err != nil {
		sqlDatabase.Close()
		return nil, err
	}
	return sqlDatabase, nil
}

func IsUniqueViolation(err error) bool {
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return false
	}
	return sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}

func migrate(sqlDatabase *sql.DB) error {
	var appliedCount int
	err := sqlDatabase.QueryRow(`PRAGMA user_version`).Scan(&appliedCount)
	if err != nil {
		return err
	}

	for index := appliedCount; index < len(migrations); index++ {
		migrationNumber := index + 1
		err := applyMigration(sqlDatabase, migrations[index], migrationNumber)
		if err != nil {
			return fmt.Errorf("migration %d: %w", migrationNumber, err)
		}
	}
	return nil
}

func applyMigration(sqlDatabase *sql.DB, migration string, migrationNumber int) error {
	transaction, err := sqlDatabase.Begin()
	if err != nil {
		return err
	}
	defer transaction.Rollback()

	_, err = transaction.Exec(migration)
	if err != nil {
		return err
	}

	_, err = transaction.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, migrationNumber))
	if err != nil {
		return err
	}

	return transaction.Commit()
}
