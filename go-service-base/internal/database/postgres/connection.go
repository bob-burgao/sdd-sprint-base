package postgres

import (
	"database/sql"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

var (
	dbInstance *sql.DB
	once       sync.Once
)

// GetDatabase retorna o singleton de conexão com o PostgreSQL.
// Faz panic se não conseguir conectar — erro fatal no startup.
func GetDatabase(dsn string) *sql.DB {
	once.Do(func() {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			panic("failed to open PostgreSQL connection: " + err.Error())
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(25)
		db.SetConnMaxLifetime(5 * time.Minute)

		if err = db.Ping(); err != nil {
			panic("failed to ping PostgreSQL: " + err.Error())
		}

		dbInstance = db
	})

	return dbInstance
}
