package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/puppe1990/cais/pkg/cais/devlog"
	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"
	"github.com/puppe1990/cais/pkg/cais/session"
	caissqlite "github.com/puppe1990/cais/pkg/cais/sqlite"
	"github.com/puppe1990/cais/pkg/cais/sqllog"

	"github.com/puppe1990/atelie/internal/models"
)

var ErrEmailTaken = errors.New("email already registered")
var ErrNotFound = errors.New("not found")

type Store interface {
	InsertContact(contact models.Contact) (int64, error)
	FindContact(id int64) (models.Contact, error)
	CountContacts() (int64, error)
	FindUserByEmail(email string) (models.User, error)
	CreateUser(email, passwordHash string) (int64, error)
	CreatePasswordResetToken(userID int64) (string, error)
	FindPasswordResetUserID(token string) (int64, bool)
	ResetPasswordWithToken(token, passwordHash string) error
	CreateShop(shop models.Shop) (int64, error)
	LatestShopForUser(userID int64) (models.Shop, error)
	FindShopByID(id int64) (models.Shop, error)
	FindShopForUser(shopID, userID int64) (models.Shop, error)
	UpdateShopSync(shopID int64, status, errMsg string) error
	UpsertCreator(c models.Creator) (int64, error)
	FindCreatorForShop(creatorID, shopID int64) (models.Creator, error)
	ListCreatorsByShop(shopID int64) ([]models.Creator, error)
	UpsertLive(l models.Live) (int64, error)
	ListLivesByShop(shopID int64) ([]models.Live, error)
	ListLivesByCreator(shopID, creatorID int64) ([]models.Live, error)
	InsertSyncRun(run models.SyncRun) (int64, error)
	FinishSyncRun(id int64, status string, creators, lives int, errMsg string) error
	LatestSyncRun(shopID int64) (models.SyncRun, error)
	UpsertOrder(o models.AffiliateOrder) (int64, error)
	ListOrdersByShop(shopID int64) ([]models.AffiliateOrder, error)
	UpsertSKU(sku models.SKU) (int64, error)
	FindSKUByCode(shopID int64, code string) (models.SKU, error)
	ListSKUsByShop(shopID int64) ([]models.SKU, error)
	UpsertStoreStory(story models.StoreStory) error
	FindStoreStory(shopID int64) (models.StoreStory, error)
	InsertContentBrief(b models.ContentBrief) (int64, error)
	ListContentBriefs(shopID int64) ([]models.ContentBrief, error)
	InsertAd(ad models.Ad) (int64, error)
	UpsertAd(ad models.Ad) (int64, error)
	ListAds(shopID int64) ([]models.Ad, error)
	InsertCashEntry(e models.CashEntry) (int64, error)
	UpsertCashEntry(e models.CashEntry) (int64, error)
	ListCashEntries(shopID int64) ([]models.CashEntry, error)
	InsertSKUSale(sale models.SKUSale) (int64, error)
	UpsertSKUSale(sale models.SKUSale) (int64, error)
	ListSKUSales(shopID int64) ([]models.SKUSale, error)
	UpsertSewnLot(lot models.SewnLot) (int64, error)
	ListSewnLots(shopID int64) ([]models.SewnLot, error)
	UpsertContentPost(p models.ContentPost) (int64, error)
	ListContentPosts(shopID int64) ([]models.ContentPost, error)
	UpsertMonthBook(b models.MonthBook) error
	FindMonthBook(shopID int64, yearMonth string) (models.MonthBook, error)
	UpsertChannelAccount(a models.ChannelAccount) (int64, error)
	ListChannelAccounts(shopID int64) ([]models.ChannelAccount, error)
	FindChannelAccount(shopID int64, channel string) (models.ChannelAccount, error)
	Sessions() session.Store
	DB() *sql.DB
	Ping() error
	Close() error
}

type SQLiteStore struct {
	db *sqllog.DB
}

func NewSQLiteStore(dsn string, env string) (*SQLiteStore, error) {
	if dsn != ":memory:" {
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := caissqlite.Configure(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("configure sqlite: %w", err)
	}

	if err := applyMigrations(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := caisjobs.EnsureSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	cfg := sqllog.ConfigForEnv(env)
	if cfg.Enabled {
		cfg.Writer = devlog.MirrorDefault(os.Stdout)
	}
	wrapped := sqllog.Wrap(db, cfg)
	if err := seedAuthData(wrapped.Raw(), env); err != nil {
		_ = wrapped.Close()
		return nil, err
	}
	return &SQLiteStore{db: wrapped}, nil
}

func seedAuthData(db *sql.DB, env string) error {
	if env != "development" {
		return nil
	}
	if err := session.EnsureSQLiteSchema(db); err != nil {
		return err
	}
	hash, err := session.HashPassword("password")
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT OR IGNORE INTO users (email, password_hash) VALUES (?, ?)", "demo@example.com", hash)
	return err
}

func (s *SQLiteStore) InsertContact(contact models.Contact) (int64, error) {
	result, err := s.db.Exec(
		"INSERT INTO contacts (name, email) VALUES (?, ?)",
		contact.Name, contact.Email,
	)
	if err != nil {
		return 0, fmt.Errorf("insert contact: %w", err)
	}
	return result.LastInsertId()
}

func (s *SQLiteStore) FindContact(id int64) (models.Contact, error) {
	var c models.Contact
	err := s.db.QueryRow(
		"SELECT id, name, email, created_at FROM contacts WHERE id = ?",
		id,
	).Scan(&c.ID, &c.Name, &c.Email, &c.CreatedAt)
	if err != nil {
		return models.Contact{}, fmt.Errorf("find contact: %w", err)
	}
	return c, nil
}

func (s *SQLiteStore) CountContacts() (int64, error) {
	var count int64
	err := s.db.QueryRow("SELECT COUNT(*) FROM contacts").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count contacts: %w", err)
	}
	return count, nil
}

func (s *SQLiteStore) FindUserByEmail(email string) (models.User, error) {
	var u models.User
	err := s.db.QueryRow(
		"SELECT id, email, password_hash, created_at FROM users WHERE email = ?",
		email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return models.User{}, fmt.Errorf("find user: %w", err)
	}
	return u, nil
}

func (s *SQLiteStore) CreateUser(email, passwordHash string) (int64, error) {
	result, err := s.db.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		email, passwordHash,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrEmailTaken
		}
		return 0, fmt.Errorf("create user: %w", err)
	}
	return result.LastInsertId()
}

func (s *SQLiteStore) Sessions() session.Store {
	return session.NewSQLiteStore(s.db.Raw())
}

func (s *SQLiteStore) Ping() error {
	return s.db.Raw().Ping()
}

func (s *SQLiteStore) DB() *sql.DB {
	return s.db.Raw()
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func mapNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
