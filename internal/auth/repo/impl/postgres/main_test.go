package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/c4forge/server-c4auth/internal/platform/config"
)

var (
	testConfig *config.Config
	testDB     *sqlx.DB
	adminDB    *sqlx.DB
	testDBName string
)

func TestMain(m *testing.M) {
	if err := setupTestDB(); err != nil {
		slog.Error("setup test db failed", "err", err)
		os.Exit(1)
	}
	code := m.Run()
	if err := teardownTestDB(); err != nil {
		slog.Error("teardown test db failed", "err", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func repoRootDir() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "..", ".."), nil
}

func setupTestDB() error {
	root, err := repoRootDir()
	if err != nil {
		return err
	}
	cfg, err := config.LoadForEnv("dev", filepath.Join(root, "configs"))
	if err != nil {
		return err
	}
	testConfig = cfg
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	adminCfg := cfg.PostgreSQL
	adminCfg.DB = "postgres"
	adminDB, err = NewPostgresDB(ctx, adminCfg)
	if err != nil {
		return err
	}
	testDBName = fmt.Sprintf("test_c4auth_%d_%d", os.Getpid(), time.Now().UnixNano())
	if _, err := adminDB.ExecContext(ctx, "CREATE DATABASE "+testDBName); err != nil {
		return fmt.Errorf("create test database: %w", err)
	}
	testCfg := cfg.PostgreSQL
	testCfg.DB = testDBName
	testDB, err = NewPostgresDB(ctx, testCfg)
	if err != nil {
		return err
	}
	ddlPath := filepath.Join(root, "docs", "sql", "c4auth-ddl.sql")
	ddlBytes, err := os.ReadFile(ddlPath)
	if err != nil {
		return fmt.Errorf("read ddl: %w", err)
	}
	if err := applyDDL(ctx, testDB, string(ddlBytes)); err != nil {
		return err
	}
	return nil
}

func teardownTestDB() error {
	var errs []error
	if testDB != nil {
		if err := testDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if adminDB != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		if _, err := adminDB.ExecContext(ctx, "DROP DATABASE IF EXISTS "+testDBName+" WITH (FORCE)"); err != nil {
			errs = append(errs, err)
		}
		cancel()
		if err := adminDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func applyDDL(ctx context.Context, db *sqlx.DB, ddl string) error {
	lines := strings.Split(ddl, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		if idx := strings.Index(line, "--"); idx >= 0 {
			line = line[:idx]
		}
		cleaned = append(cleaned, line)
	}
	for _, statement := range strings.Split(strings.Join(cleaned, "\n"), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if strings.Contains(strings.ToUpper(statement), "CREATE SCHEMA PUBLIC") {
			continue
		}
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("exec ddl statement failed: %w; statement=%s", err, statement)
		}
	}
	return nil
}

func newTestTx(t *testing.T) (context.Context, *sqlx.Tx, *UserRepo) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	tx, err := testDB.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTxx() error = %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			t.Errorf("Rollback() error = %v", err)
		}
	})
	return ctx, tx, NewUserRepo(tx)
}

func insertUser(t *testing.T, ctx context.Context, tx *sqlx.Tx, userID int64, username, secretKey string, isSuperuser, isActive bool, lastLogin *time.Time) {
	t.Helper()
	uid := fmt.Sprintf("00000000-0000-0000-0000-%012d", userID)
	joined := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	var login any
	if lastLogin != nil {
		login = *lastLogin
	}
	const query = `INSERT INTO c4auth_user
		(id, password, last_login, is_superuser, username, first_name, last_name, email, is_staff, is_active, date_joined, uid, secret_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	if _, err := tx.ExecContext(ctx, query, userID, "pass-hash", login, isSuperuser, username, "First", "Last", username+"@example.com", false, isActive, joined, uid, secretKey); err != nil {
		t.Fatalf("insert user %d: %v", userID, err)
	}
}

func insertContentType(t *testing.T, ctx context.Context, tx *sqlx.Tx, id int, appLabel, model string) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `INSERT INTO django_content_type (id, app_label, model) VALUES ($1, $2, $3)`, id, appLabel, model); err != nil {
		t.Fatalf("insert content type %d: %v", id, err)
	}
}

func insertPermission(t *testing.T, ctx context.Context, tx *sqlx.Tx, id, contentTypeID int, codename string) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `INSERT INTO auth_permission (id, name, content_type_id, codename) VALUES ($1, $2, $3, $4)`, id, codename, contentTypeID, codename); err != nil {
		t.Fatalf("insert permission %d: %v", id, err)
	}
}

func insertGroup(t *testing.T, ctx context.Context, tx *sqlx.Tx, id int, name string) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `INSERT INTO auth_group (id, name) VALUES ($1, $2)`, id, name); err != nil {
		t.Fatalf("insert group %d: %v", id, err)
	}
}

func assignUserPermission(t *testing.T, ctx context.Context, tx *sqlx.Tx, userID int64, permissionID int) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `INSERT INTO c4auth_user_user_permissions (user_id, permission_id) VALUES ($1, $2)`, userID, permissionID); err != nil {
		t.Fatalf("assign user permission: %v", err)
	}
}

func assignUserGroup(t *testing.T, ctx context.Context, tx *sqlx.Tx, userID int64, groupID int) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `INSERT INTO c4auth_user_groups (user_id, group_id) VALUES ($1, $2)`, userID, groupID); err != nil {
		t.Fatalf("assign user group: %v", err)
	}
}

func assignGroupPermission(t *testing.T, ctx context.Context, tx *sqlx.Tx, groupID, permissionID int) {
	t.Helper()
	if _, err := tx.ExecContext(ctx, `INSERT INTO auth_group_permissions (group_id, permission_id) VALUES ($1, $2)`, groupID, permissionID); err != nil {
		t.Fatalf("assign group permission: %v", err)
	}
}
