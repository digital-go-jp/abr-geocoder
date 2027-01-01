package command

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/digital-go-jp/abr-geocoder/common/progress"
	"github.com/digital-go-jp/abr-geocoder/common/version"

	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/config"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/infra/duckdb"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/infra/postgres"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/schema"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/service/catalog"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/service/download"
	"github.com/digital-go-jp/abr-geocoder/abrdb/internal/service/importer"
)

// ChangesPendingError reports that a dry-run found changes to import. It is a
// result rather than a failure, so it exits 1 the way diff(1) reports
// differences, leaving 2 to mean the check itself could not be completed.
type ChangesPendingError struct{ Message string }

func (e ChangesPendingError) Error() string { return e.Message }

// ImportOptions holds the import command options.
type ImportOptions struct {
	DryRun  bool
	Force   bool
	Verbose bool
	Quiet   bool
}

// NewImportCmd creates a new import command.
func NewImportCmd() *cobra.Command {
	opts := &ImportOptions{}

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import address data",
		Long: `Download and import address data from the ABR data source to the database.

By default, checks for changes first and only imports if updates are detected.
Use --force to skip change detection and import immediately.`,
		Example: `
	# See what would be imported
	abrdb import --dry-run

	# Import only if changes detected (default behavior)
	abrdb import

	# Force import without change detection
	abrdb import --force`,
		RunE: WithServices(func(ctx context.Context, sc *ServiceContainer) error {
			cfg := sc.Config

			// Load all import configuration from database (single query)
			importConfig, err := config.LoadImportConfig(ctx, sc.QueryExecutor)
			if err != nil {
				return fmt.Errorf("load config from database: %w", err)
			}
			if err := validateImportConfig(importConfig); err != nil {
				return err
			}

			// The database names the profile.
			// The config itself is embedded in this binary,
			// so config changes take effect on binary update.
			importCfg, err := schema.LoadProfile(importConfig.Profile)
			if err != nil {
				return fmt.Errorf("resolve import config profile: %w: run 'abrdb init' to reinitialize", err)
			}

			// The tables were created at init time, possibly by a different
			// binary. Verify they provide every column the embedded profile
			// expects, so a profile/table mismatch stops here instead of
			// failing mid-import.
			if err := postgres.VerifyTableColumns(ctx, sc.QueryExecutor, importCfg.TableColumns()); err != nil {
				return err
			}

			categoryInfoMap := importCfg.ToCategoryInfoMap()

			s3Prefixes, err := buildS3Prefixes(importConfig, categoryInfoMap)
			if err != nil {
				return fmt.Errorf("build S3 prefixes: %w", err)
			}

			categoryMap := make(map[model.FileCategory]bool, len(importConfig.EnabledCategory))
			for _, cat := range importConfig.EnabledCategory {
				categoryMap[cat] = true
			}

			// Ensure download directory exists
			if err := os.MkdirAll(cfg.Process.DownloadDir, 0o755); err != nil {
				return fmt.Errorf("create download dir %q: %w", cfg.Process.DownloadDir, err)
			}

			store := postgres.NewCatalog(sc.QueryExecutor)
			catalogService := catalog.New(catalog.ServiceConfig{
				APIClient:       sc.APIClient,
				Store:           store,
				DownloadDir:     cfg.Process.DownloadDir,
				EnabledPref:     importConfig.EnabledPref,
				EnabledCategory: categoryMap,
				EnabledPos:      importConfig.EnabledPos,
				CategoryInfoMap: categoryInfoMap,
			})

			// Dry-run: only catalog comparison, skip DuckDB/importer initialization
			if opts.DryRun {
				return runImportDryRun(ctx, store, catalogService, s3Prefixes, opts)
			}

			// Force mode: skip change detection and re-import every in-scope file
			if opts.Force {
				return runImportPipeline(ctx, sc, store, catalogService, s3Prefixes, importConfig.EnabledCategory, categoryInfoMap, opts, false)
			}

			// Default: check for changes first, import only if updates exist
			return runImportWithChangeDetection(ctx, sc, store, catalogService, s3Prefixes, importConfig.EnabledCategory, categoryInfoMap, opts)
		}),
	}

	cmd.Flags().BoolVar(&opts.DryRun, "dry-run", false, "Show what would be imported without making changes")
	cmd.Flags().BoolVarP(&opts.Force, "force", "f", false, "Force import without change detection")
	cmd.Flags().BoolVarP(&opts.Verbose, "verbose", "v", false, "Show detailed file list (with --dry-run)")
	cmd.Flags().BoolVarP(&opts.Quiet, "quiet", "q", false, "Suppress progress output")
	cmd.MarkFlagsMutuallyExclusive("dry-run", "force")

	return cmd
}

type catalogAPI interface {
	ScanAndCompare(ctx context.Context, prefixes []string) (*catalog.ScanResult, error)
	ScanAndUpdate(ctx context.Context, prefixes []string, force bool) (*catalog.UpdateResult, error)
}

type downloadAPI interface {
	DownloadPendingFiles(ctx context.Context) error
}

type importerAPI interface {
	ImportCategoryBatch(ctx context.Context, category []model.FileCategory) (map[string]float64, error)
}

// importServices holds initialized services for import operations
type importServices struct {
	etl      *duckdb.ETL
	download downloadAPI
	importer importerAPI
}

// pendingSummaryStore reports pending download/import counts per category and
// the tables still awaiting their post-import index and ANALYZE.
type pendingSummaryStore interface {
	GetPendingSummary(ctx context.Context) ([]postgres.PendingSummary, error)
	PendingAnalyzeTables(ctx context.Context) ([]string, error)
	CountOrphanPosFiles(ctx context.Context) (int, error)
}

// validateImportConfig reports an error when the config stored by 'abrdb init'
// lacks a field that import requires.
func validateImportConfig(c *config.ImportConfig) error {
	switch {
	case c.Profile == "":
		return errors.New("import config profile not found in database: run 'abrdb init' first")
	case len(c.EnabledPref) == 0:
		return errors.New("enabled_pref not configured: run 'abrdb init' first")
	case len(c.EnabledCategory) == 0:
		return errors.New("enabled_category not configured: run 'abrdb init' first")
	}
	return nil
}

// warnOrphanPosFiles surfaces pos files
// whose text counterpart the feed never published.
// They stay needs_import forever but are invisible in the pending summary
// (which counts text files),
// so without this warning the catalog holds pending rows
// while the run reports "No changes detected".
// The warning is best-effort and never affects the exit code contract.
// The count query is bounded so it cannot delay process exit indefinitely.
func warnOrphanPosFiles(ctx context.Context, store pendingSummaryStore) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	count, err := store.CountOrphanPosFiles(ctx)
	if err != nil {
		slog.Warn("failed to count orphan pos files", "event", "import", "error", err)
		return
	}
	if count > 0 {
		slog.Warn("pos files without a text counterpart stay pending and are never imported",
			"event", "import", "count", count)
	}
}

// initImportServices initializes DuckDB ETL, download, and import services.
func initImportServices(sc *ServiceContainer, store *postgres.Catalog, categoryInfoMap map[string]*schema.CategoryInfo, quiet bool) (*importServices, error) {
	cfg := sc.Config

	etl, err := duckdb.New(duckdb.ETLConfig{
		DB: cfg.Database,
	})
	if err != nil {
		return nil, fmt.Errorf("create DuckDB ETL: %w", err)
	}

	progressMonitor := progress.NewConsoleIfEnabled(quiet)

	downloadService := download.New(
		sc.APIClient,
		store,
		progressMonitor,
		cfg.Process.DownloadDir,
	)

	importService := importer.New(
		etl,
		store,
		progressMonitor,
		cfg.Process.DownloadDir,
		categoryInfoMap,
	)

	return &importServices{
		etl:      etl,
		download: downloadService,
		importer: importService,
	}, nil
}

// runImportDryRun handles the dry-run mode: compare catalog only, no downloads or imports.
// It only reads, so it does not take the import lock and may run concurrently
// with an actual import.
func runImportDryRun(
	ctx context.Context,
	store pendingSummaryStore,
	catalogService catalogAPI,
	s3Prefixes []string,
	opts *ImportOptions,
) error {
	slog.Info("starting import dry-run", "event", "import")

	result, err := catalogService.ScanAndCompare(ctx, s3Prefixes)
	if err != nil {
		return fmt.Errorf("scan and compare catalog: %w", err)
	}
	warnOrphanPosFiles(ctx, store)
	return printDryRunSummary(ctx, store, result, opts.Verbose)
}

// runImportWithChangeDetection handles the default mode: check for changes first, import only if updates exist.
// Designed for automated workflows (e.g., AWS Step Functions).
// Returns exit code 0 for both "no changes" and "import completed successfully".
func runImportWithChangeDetection(
	ctx context.Context,
	sc *ServiceContainer,
	store *postgres.Catalog,
	catalogService catalogAPI,
	s3Prefixes []string,
	enabledCategory []model.FileCategory,
	categoryInfoMap map[string]*schema.CategoryInfo,
	opts *ImportOptions,
) error {
	slog.Info("checking for updates", "event", "import")
	printStatus("Checking for updates.")

	scanResult, err := catalogService.ScanAndCompare(ctx, s3Prefixes)
	if err != nil {
		return fmt.Errorf("scan and compare catalog: %w", err)
	}

	pendingSummary, err := store.GetPendingSummary(ctx)
	if err != nil {
		return fmt.Errorf("get pending summary: %w", err)
	}

	pendingAnalyze, err := store.PendingAnalyzeTables(ctx)
	if err != nil {
		return fmt.Errorf("get pending analyze tables: %w", err)
	}

	// Determine if there's anything to do. A non-empty analyze backlog counts
	// as pending work even without file changes, so an unfinished index or ANALYZE
	// is retried by the next scheduled run instead of being dropped.
	hasS3Changes := len(scanResult.UpdatedFiles) > 0
	hasPendingWork := len(pendingSummary) > 0
	hasPendingAnalyze := len(pendingAnalyze) > 0

	if !hasS3Changes && !hasPendingWork && !hasPendingAnalyze {
		warnOrphanPosFiles(ctx, store)
		slog.Info("no changes detected", "event", "import")
		printStatus("No changes detected.")
		return nil
	}

	// Log what we're doing
	switch {
	case !hasS3Changes && !hasPendingWork:
		slog.Info("resuming pending index and analyze",
			"event", "import",
			"tables", pendingAnalyze,
		)
	case hasPendingWork && !hasS3Changes:
		slog.Info("resuming pending imports",
			"event", "import",
			"category_pending", len(pendingSummary),
		)
	default:
		slog.Info("changes detected, starting import",
			"event", "import",
			"updated_files", len(scanResult.UpdatedFiles),
		)
	}

	// The scan above ran before the lock and is advisory only. The import
	// mutates the data tables, so it runs under the exclusive advisory lock,
	// and the catalog is rescanned after the lock is taken (ScanAndUpdate in
	// executeImportPipeline), closing the check-then-act window.
	return runImportPipeline(ctx, sc, store, catalogService, s3Prefixes, enabledCategory, categoryInfoMap, opts, hasPendingWork || hasPendingAnalyze)
}

// runImportPipeline runs the import under the exclusive advisory lock: acquire
// the lock, initialize the ETL and services, run the pipeline, then report
// orphan pos files. The warning comes after the pipeline so orphans first
// registered by this run's catalog scan are reported now rather than on the
// next run. force is taken from opts, which the caller has already used to
// choose between the force and change-detection paths. A run that imported
// data records its abrdb version, which abrg copies into the cache and
// reports as db_version.
func runImportPipeline(
	ctx context.Context,
	sc *ServiceContainer,
	store *postgres.Catalog,
	catalogService catalogAPI,
	s3Prefixes []string,
	enabledCategory []model.FileCategory,
	categoryInfoMap map[string]*schema.CategoryInfo,
	opts *ImportOptions,
	hasPendingWork bool,
) error {
	lock, err := sc.QueryExecutor.AcquireImportLock(ctx)
	if err != nil {
		return err
	}
	defer lock.Release(ctx)

	services, err := initImportServices(sc, store, categoryInfoMap, opts.Quiet)
	if err != nil {
		return err
	}
	defer func() { _ = services.etl.Close() }()

	imported, err := executeImportPipeline(ctx, catalogService, services.download, services.importer, s3Prefixes, enabledCategory, hasPendingWork, opts.Force)
	if err != nil {
		return err
	}
	if imported {
		if err := postgres.SaveVersion(ctx, sc.QueryExecutor, version.Version); err != nil {
			return fmt.Errorf("save application version: %w", err)
		}
	}
	warnOrphanPosFiles(context.WithoutCancel(ctx), store)
	return nil
}

// executeImportPipeline runs the full import pipeline: scan → download → import.
// hasPendingWork indicates whether the database holds pending imports
// or a pending analyze backlog.
// It disables the early return when no new S3 changes are detected,
// so the run can finish the leftover work.
// With only an analyze backlog, ImportCategoryBatch finds no pending files
// and only indexes and analyzes the backlog tables.
// force re-imports every in-scope file regardless of change detection.
// It reports whether the import step ran.
func executeImportPipeline(
	ctx context.Context,
	catalogService catalogAPI,
	downloadService downloadAPI,
	importService importerAPI,
	s3Prefixes []string,
	enabledCategory []model.FileCategory,
	hasPendingWork bool,
	force bool,
) (bool, error) {
	totalStart := time.Now()
	slog.Info("starting import", "event", "import")
	printStatus("Starting import.")

	// 1. Scan and update catalog
	updateResult, err := catalogService.ScanAndUpdate(ctx, s3Prefixes, force)
	if err != nil {
		return false, fmt.Errorf("scan and update catalog: %w", err)
	}

	// Early return if no changes and no pending work (force always re-imports)
	if !force && updateResult.UpdatedCount == 0 && !hasPendingWork {
		printStatus("No changes detected.")
		return false, nil
	}

	// 2. Download pending files
	downloadStart := time.Now()
	if err := downloadService.DownloadPendingFiles(ctx); err != nil {
		return false, fmt.Errorf("download pending files: %w", err)
	}
	downloadSec := time.Since(downloadStart).Seconds()

	// 3. Import downloaded data (single query for pending files, per-category timing)
	categoryTimings, err := importService.ImportCategoryBatch(ctx, enabledCategory)
	if err != nil {
		return false, fmt.Errorf("import data: %w", err)
	}

	totalSec := time.Since(totalStart).Seconds()
	slog.Debug("import timing",
		"event", "import_timing",
		"total_sec", totalSec,
		"download_sec", downloadSec,
		"category_sec", categoryTimings,
	)
	printStatus("Import completed.")
	return true, nil
}

func printDryRunSummary(ctx context.Context, store pendingSummaryStore, scanResult *catalog.ScanResult, verbose bool) error {
	pendingSummary, err := store.GetPendingSummary(ctx)
	if err != nil {
		return fmt.Errorf("get pending summary: %w", err)
	}
	pendingAnalyze, err := store.PendingAnalyzeTables(ctx)
	if err != nil {
		return fmt.Errorf("get pending analyze tables: %w", err)
	}
	return reportDryRunSummary(pendingSummary, scanResult, pendingAnalyze, verbose)
}

// reportDryRunSummary prints the dry-run summary and returns
// ChangesPendingError (exit 1) when there is anything to download or import,
// or when a previous run left tables awaiting index and ANALYZE. The exit code
// meaning is unchanged - 1 still means "the next import run has work to do" -
// which lets the daily workflow re-run the import and finish them.
func reportDryRunSummary(pendingSummary []postgres.PendingSummary, scanResult *catalog.ScanResult, pendingAnalyze []string, verbose bool) error {
	pendingImports := make(map[model.FileCategory]int)
	for _, s := range pendingSummary {
		pendingImports[s.Category] = s.ImportCount
	}

	// Group updated files by category
	updatedByCategory := make(map[model.FileCategory][]*model.File)
	for _, f := range scanResult.UpdatedFiles {
		updatedByCategory[f.FileCategory] = append(updatedByCategory[f.FileCategory], f)
	}

	// Collect all category (from both sources)
	category := collectCategory(pendingImports, updatedByCategory)
	if len(category) == 0 && len(pendingAnalyze) == 0 {
		printStatus("No changes detected.")
		return nil
	}

	printStatus("Pending changes:")
	var totalDownload, totalImport int

	for _, cat := range category {
		updated := updatedByCategory[cat]
		downloadCount := len(updated)
		importCount := max(downloadCount, pendingImports[cat])

		if downloadCount == 0 && importCount == 0 {
			continue
		}

		printStatus("  %s: %d files to download, %d pairs to import", cat, downloadCount, importCount)
		totalDownload += downloadCount
		totalImport += importCount

		if verbose {
			for _, f := range updated {
				printStatus("    - %s (updated)", f.Filename)
			}
		}
	}

	if len(pendingAnalyze) > 0 {
		printStatus("  index and analyze pending: %s", strings.Join(pendingAnalyze, ", "))
	}

	printStatus("Total: %d files to download, %d pairs to import", totalDownload, totalImport)
	if totalDownload > 0 || totalImport > 0 || len(pendingAnalyze) > 0 {
		return ChangesPendingError{Message: "changes pending"}
	}
	return nil
}

// collectCategory returns a sorted list of unique category values from both maps
func collectCategory(pending map[model.FileCategory]int, updated map[model.FileCategory][]*model.File) []model.FileCategory {
	allCategory := make(map[model.FileCategory]struct{}, len(pending)+len(updated))
	for cat := range pending {
		allCategory[cat] = struct{}{}
	}
	for cat := range updated {
		allCategory[cat] = struct{}{}
	}
	return slices.Sorted(maps.Keys(allCategory))
}

// buildS3Prefixes generates S3 prefixes for all enabled category
func buildS3Prefixes(importConfig *config.ImportConfig, categoryInfoMap map[string]*schema.CategoryInfo) ([]string, error) {
	maxPrefixes := len(importConfig.EnabledCategory)
	if importConfig.EnabledPos {
		maxPrefixes *= 2
	}
	s3Prefixes := make([]string, 0, maxPrefixes)

	for _, category := range importConfig.EnabledCategory {
		info := categoryInfoMap[string(category)]
		if info == nil {
			return nil, fmt.Errorf("category %q not found in config map", category)
		}
		s3Prefixes = append(s3Prefixes, info.S3TextPath)
		if importConfig.EnabledPos {
			s3Prefixes = append(s3Prefixes, info.S3PosPath)
		}
	}
	return s3Prefixes, nil
}
