package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestDB represents a test database connection
type TestDB struct {
	DB        *gorm.DB
	SQLDB     *sql.DB
	Pool      *dockertest.Pool
	Resource  *dockertest.Resource
	Config    *TestConfig
	Cleanup   func()
}

// SetupTestDatabase sets up a test database using Docker
func SetupTestDatabase(config *TestConfig) (*TestDB, error) {
	// Skip Docker setup if using existing database
	if os.Getenv("TEST_USE_EXISTING_DB") == "true" {
		return connectToExistingDatabase(config)
	}

	// Use Docker for isolated testing
	pool, err := dockertest.NewPool("")
	if err != nil {
		return nil, fmt.Errorf("could not connect to Docker: %w", err)
	}

	// Pull PostgreSQL image
	err = pool.Client.PullImage(docker.PullImageOptions{
		Repository: "postgres",
		Tag:        "15-alpine",
	}, docker.AuthConfiguration{})
	if err != nil {
		return nil, fmt.Errorf("could not pull PostgreSQL image: %w", err)
	}

	// Run PostgreSQL container
	resource, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "postgres",
		Tag:        "15-alpine",
		Env: []string{
			"POSTGRES_USER=" + config.DBUser,
			"POSTGRES_PASSWORD=" + config.DBPassword,
			"POSTGRES_DB=" + config.DBName,
			"listen_addresses = '*'",
		},
		PortBindings: map[docker.Port][]docker.PortBinding{
			"5432/tcp": {{HostIP: "", HostPort: "0"}},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("could not start PostgreSQL container: %w", err)
	}

	// Configure cleanup function
	cleanup := func() {
		if err := pool.Purge(resource); err != nil {
			log.Printf("Could not purge resource: %s", err)
		}
	}

	// Exponential backoff-retry for database connection
	var db *gorm.DB
	var sqlDB *sql.DB

	if err := pool.Retry(func() error {
		var err error
		dsn := fmt.Sprintf("host=localhost port=%s user=%s password=%s dbname=%s sslmode=disable",
			resource.GetPort("5432/tcp"), config.DBUser, config.DBPassword, config.DBName)

		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err != nil {
			return err
		}

		sqlDB, err = db.DB()
		if err != nil {
			return err
		}

		return sqlDB.Ping()
	}); err != nil {
		cleanup()
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(config.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(config.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return &TestDB{
		DB:       db,
		SQLDB:    sqlDB,
		Pool:     pool,
		Resource: resource,
		Config:   config,
		Cleanup:  cleanup,
	}, nil
}

// connectToExistingDatabase connects to an existing database for testing
func connectToExistingDatabase(config *TestConfig) (*TestDB, error) {
	dsn := config.GetDatabaseDSN()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("could not connect to existing database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("could not get sql.DB: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("could not ping database: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(config.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(config.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	cleanup := func() {
		// Clean up test data but don't close the connection
		CleanupTestData(db)
	}

	return &TestDB{
		DB:      db,
		SQLDB:   sqlDB,
		Pool:    nil,
		Config:  config,
		Cleanup: cleanup,
	}, nil
}

// CleanupTestData removes test data from the database
func CleanupTestData(db *gorm.DB) {
	// Get all table names
	var tables []string
	if err := db.Raw(
		"SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE'",
	).Scan(&tables).Error; err != nil {
		log.Printf("Could not get table names: %s", err)
		return
	}

	// Truncate all tables
	for _, table := range tables {
		if table == "schema_migrations" {
			continue // Skip migrations table
		}
		if err := db.Exec("TRUNCATE TABLE " + table + " CASCADE").Error; err != nil {
			log.Printf("Could not truncate table %s: %s", table, err)
		}
	}
}

// Close closes the database connection and cleans up resources
func (tdb *TestDB) Close() error {
	if tdb.Cleanup != nil {
		tdb.Cleanup()
	}

	if tdb.SQLDB != nil {
		return tdb.SQLDB.Close()
	}

	return nil
}

// Migrate runs database migrations
func (tdb *TestDB) Migrate(models ...interface{}) error {
	return tdb.DB.AutoMigrate(models...)
}

// CreateTestData creates test data in the database
func (tdb *TestDB) CreateTestData(dataFactory func(*gorm.DB) error) error {
	return dataFactory(tdb.DB)
}

// CountRows counts the number of rows in a table
func (tdb *TestDB) CountRows(table string) (int64, error) {
	var count int64
	err := tdb.DB.Table(table).Count(&count).Error
	return count, err
}

// TruncateTable truncates a specific table
func (tdb *TestDB) TruncateTable(table string) error {
	return tdb.DB.Exec("TRUNCATE TABLE " + table + " CASCADE").Error
}

// Exec executes a SQL query
func (tdb *TestDB) Exec(query string, args ...interface{}) error {
	return tdb.DB.Exec(query, args...).Error
}

// Query executes a SQL query and scans the result
func (tdb *TestDB) Query(dest interface{}, query string, args ...interface{}) error {
	return tdb.DB.Raw(query, args...).Scan(dest).Error
}