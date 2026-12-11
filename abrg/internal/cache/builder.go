package cache

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"time"

	duckdbdriver "github.com/duckdb/duckdb-go/v2"

	"github.com/digital-go-jp/abr-geocoder/common/db"
	"github.com/digital-go-jp/abr-geocoder/common/duck"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/duckdb"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/schema"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
)

func Build(ctx context.Context, cachePath string) error {
	startTime := time.Now()
	phaseSec := make(map[string]float64)

	if err := removeCacheFiles(cachePath); err != nil {
		return err
	}

	openStart := time.Now()
	conn, err := duckdb.Open(cachePath)
	if err != nil {
		return fmt.Errorf("failed to open DuckDB: %w", err)
	}
	defer func() { _ = conn.Close() }()
	phaseSec["open"] = time.Since(openStart).Seconds()

	udfStart := time.Now()
	if err := registerUDF(ctx, conn); err != nil {
		return fmt.Errorf("register UDF: %w", err)
	}
	phaseSec["udf"] = time.Since(udfStart).Seconds()

	schemaStart := time.Now()
	if err := initSchema(ctx, conn); err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}
	phaseSec["schema"] = time.Since(schemaStart).Seconds()

	if err := loadFromPostgres(ctx, conn, phaseSec); err != nil {
		return fmt.Errorf("load from PostgreSQL: %w", err)
	}

	totalSec := time.Since(startTime).Seconds()
	slog.Debug("cache build timing",
		"event", "cache_build_timing",
		"path", cachePath,
		"total_sec", totalSec,
		"category_sec", phaseSec,
	)
	return nil
}

// removeCacheFiles deletes the file at cachePath and its WAL. Build starts from
// an empty file because schema setup creates only the tables that are missing,
// so a file left by an earlier or killed build would keep its old tables.
func removeCacheFiles(cachePath string) error {
	for _, p := range []string{cachePath, cachePath + ".wal"} {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove previous cache file: %w", err)
		}
	}
	return nil
}

func registerUDF(ctx context.Context, conn *sql.DB) error {
	dbConn, err := conn.Conn(ctx)
	if err != nil {
		return fmt.Errorf("failed to get connection: %w", err)
	}
	defer func() { _ = dbConn.Close() }()

	if err := duckdbdriver.RegisterScalarUDF(dbConn, "normalize_text_go", &transform.TextForDBUDF{}); err != nil {
		return fmt.Errorf("failed to register normalize_text_go UDF: %w", err)
	}
	return nil
}

func initSchema(ctx context.Context, conn *sql.DB) error {
	sqlText, err := schema.InitSchemaSQL()
	if err != nil {
		return fmt.Errorf("failed to get init schema SQL: %w", err)
	}
	if _, err := conn.ExecContext(ctx, sqlText); err != nil {
		return fmt.Errorf("failed to execute init schema: %w", err)
	}
	return nil
}

// buildCategoryTable creates one category table and records its build time.
func buildCategoryTable(ctx context.Context, conn *sql.DB, phaseSec map[string]float64, name, createSQL string) error {
	sec, err := execTimed(ctx, conn, "create", name, createSQL)
	if err != nil {
		return err
	}
	phaseSec[name] = sec
	return nil
}

// memoryLimitFormat accepts DuckDB memory-limit literals such as "8GB", "512MiB"
// or "1.5GB". The value is interpolated into a SET statement, so nothing else is allowed.
var memoryLimitFormat = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?\s*(B|KB|MB|GB|TB|KiB|MiB|GiB|TiB)$`)

// cacheMemoryLimit returns ABRG_CACHE_MEMORY_LIMIT, or 8GB when it is unset or malformed.
func cacheMemoryLimit() string {
	const def = "8GB"
	v, ok := os.LookupEnv("ABRG_CACHE_MEMORY_LIMIT")
	if !ok || v == "" {
		return def
	}
	if !memoryLimitFormat.MatchString(v) {
		slog.Warn("ignoring invalid memory limit setting",
			"event", "set_memory_limit", "env", "ABRG_CACHE_MEMORY_LIMIT", "value", v)
		return def
	}
	return v
}

func loadFromPostgres(ctx context.Context, conn *sql.DB, phaseSec map[string]float64) error {
	ctx, cancel := context.WithTimeout(ctx, 900*time.Second) // Large datasets need 10+ min
	defer cancel()

	if _, err := conn.ExecContext(ctx, "SET memory_limit='"+cacheMemoryLimit()+"'"); err != nil {
		slog.Warn("failed to set memory limit", "event", "set_memory_limit", "error", err)
	}

	pgExtStart := time.Now()
	if err := duck.LoadExtension(ctx, conn, "postgres"); err != nil {
		return fmt.Errorf("failed to load postgres extension: %w", err)
	}
	phaseSec["pg_extension"] = time.Since(pgExtStart).Seconds()

	// The extension would otherwise send a whole join to PostgreSQL, which runs it far slower than DuckDB.
	// The setting applies to databases attached after it.
	if _, err := conn.ExecContext(ctx, "SET GLOBAL pg_enable_remote_pushdown = false"); err != nil {
		return fmt.Errorf("failed to disable remote pushdown: %w", err)
	}

	dbCfg := db.LoadDBConfigFromEnv()
	secretSQL := db.BuildPostgresSecretSQL(dbCfg, "pg_secret")
	if _, err := conn.ExecContext(ctx, secretSQL); err != nil {
		return fmt.Errorf("create postgres secret: %w", err)
	}

	attachStart := time.Now()
	attachSQL := db.BuildPostgresAttachSQL(dbCfg.SSLMode, "pg_secret", true)
	if _, err := conn.ExecContext(ctx, attachSQL); err != nil {
		return fmt.Errorf("failed to attach PostgreSQL database: %w", err)
	}
	phaseSec["attach"] = time.Since(attachStart).Seconds()

	cfg, err := loadConfigFromTable(ctx, conn, "pg."+db.TableABRDBConfig)
	if err != nil {
		return fmt.Errorf("failed to load config from PostgreSQL: %w", err)
	}
	category := cfg.EnabledCategory
	if category == "" {
		return fmt.Errorf("enabled_category not configured in PostgreSQL: run 'abrdb init' first")
	}

	defer func() {
		_, _ = conn.ExecContext(context.Background(), "DETACH pg;")
	}()

	return buildCacheTables(ctx, conn, cfg, phaseSec)
}

// buildCacheTables builds every cache table, index and config row for the
// configured category from the PostgreSQL database attached as pg. Category
// tables load first because the cache_machiaza insert counts their rows.
func buildCacheTables(ctx context.Context, conn *sql.DB, cfg *Config, phaseSec map[string]float64) error {
	category := cfg.EnabledCategory
	switch category {
	case "basic", "rsdtdsp", "parcel", "all":
	default:
		return fmt.Errorf("unknown category: %q", category)
	}
	if category == "rsdtdsp" || category == "all" {
		if err := buildCategoryTable(ctx, conn, phaseSec, "rsdtdsp", createRsdtdspSQL); err != nil {
			return err
		}
	}
	if category == "parcel" || category == "all" {
		if err := buildCategoryTable(ctx, conn, phaseSec, "parcel", createParcelSQL); err != nil {
			return err
		}
	}

	if err := insertBasicTables(ctx, conn, cfg, phaseSec); err != nil {
		return err
	}

	indexStart := time.Now()
	if err := execSchemaSQL(ctx, conn, "indexes", schema.GetCreateIndexesSQL); err != nil {
		return err
	}
	phaseSec["indexes"] = time.Since(indexStart).Seconds()

	if err := saveConfigToCache(ctx, conn, cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	return nil
}

func insertBasicTables(ctx context.Context, conn *sql.DB, cfg *Config, phaseSec map[string]float64) error {
	inserts := []struct{ name, stmt string }{
		{"machiaza", buildInsertMachiazaSQL(cfg.HasResidential(), cfg.HasParcel())},
		{"city", buildInsertSQL(insertCitySQLTemplate, cityNormalizedParts)},
		{"pref", buildInsertSQL(insertPrefSQLTemplate, prefNormalizedParts)},
	}
	for _, in := range inserts {
		sec, err := execTimed(ctx, conn, "insert", in.name, in.stmt)
		if err != nil {
			return err
		}
		phaseSec[in.name] = sec
	}
	return nil
}

func saveConfigToCache(ctx context.Context, conn *sql.DB, cfg *Config) error {
	schemaVersion, err := schema.Version()
	if err != nil {
		return fmt.Errorf("failed to load schema version: %w", err)
	}
	const insertSQL = `INSERT INTO cache_config (config_key, config_value) VALUES (?, ?)`
	configs := []struct{ key, value string }{
		{db.KeyABRDBVersion, cfg.DBVersion},
		{db.KeyEnabledCategory, cfg.EnabledCategory},
		{db.KeyEnabledPref, cfg.EnabledPref},
		{db.KeyEnabledPos, cfg.EnabledPos},
		{"build_time", time.Now().Format(time.RFC3339)},
		// KeySchemaVersion must stay last: it marks a completed build, and
		// the open-time check rejects a cache without it.
		{KeySchemaVersion, strconv.Itoa(schemaVersion)},
	}
	for _, c := range configs {
		if _, err := conn.ExecContext(ctx, insertSQL, c.key, c.value); err != nil {
			return fmt.Errorf("failed to insert %s: %w", c.key, err)
		}
	}
	return nil
}

func execTimed(ctx context.Context, conn *sql.DB, action, name, stmt string) (float64, error) {
	start := time.Now()
	if _, err := conn.ExecContext(ctx, stmt); err != nil {
		return 0, fmt.Errorf("failed to %s %s: %w", action, name, err)
	}
	return time.Since(start).Seconds(), nil
}

func execSchemaSQL(ctx context.Context, conn *sql.DB, name string, getSQL func() (string, error)) error {
	sqlText, err := getSQL()
	if err != nil {
		return fmt.Errorf("failed to get %s SQL: %w", name, err)
	}
	if _, err := conn.ExecContext(ctx, sqlText); err != nil {
		return fmt.Errorf("failed to create %s: %w", name, err)
	}
	return nil
}
