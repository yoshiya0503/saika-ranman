package admin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SessionLifetime はログインしたままでいられる期間。
const SessionLifetime = 30 * 24 * time.Hour

var (
	ErrNotFound = errors.New("admin user not found")
	// ErrInvalid は入力の内容に問題があるときのエラー。
	ErrInvalid = errors.New("invalid admin user")
	// ErrSelfChange は、自分自身の権限や状態を変えようとしたときのエラー。
	// 管理者を承認できる人が誰もいなくなるのを防ぐ。
	ErrSelfChange = errors.New("cannot change own role or status")
)

// Store は管理者とログイン状態を DB から読み書きする。
type Store struct {
	db *gorm.DB
	// ownerDiscordIDs の Discord アカウントは、承認なしで owner として入れる。
	ownerDiscordIDs []string
	now             func() time.Time
}

func NewStore(db *gorm.DB, ownerDiscordIDs []string) *Store {
	return &Store{db: db, ownerDiscordIDs: ownerDiscordIDs, now: time.Now}
}

// Profile は Discord から受け取ったアカウントの情報。
type Profile struct {
	DiscordID string
	Name      string
	AvatarURL string
}

// SignIn は Discord でログインしてきた人を記録して返す。
//
// 初めての人は pending で登録するだけで、管理画面には入れない。owner が承認すると入れるようになる。
// ownerDiscordIDs に入っている人だけは、最初から owner として入れる。
func (s *Store) SignIn(ctx context.Context, p Profile) (User, error) {
	now := s.now()
	user := User{DiscordID: p.DiscordID, Name: p.Name, AvatarURL: p.AvatarURL, Role: RoleEditor, Status: StatusPending, LoginAt: &now}
	if slices.Contains(s.ownerDiscordIDs, p.DiscordID) {
		user.Role, user.Status = RoleOwner, StatusActive
	}

	// すでにいる人は、名前とアイコンと最終ログインだけ更新する(権限と状態は変えない)
	update := clause.OnConflict{
		Columns:   []clause.Column{{Name: "discord_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "avatar_url", "login_at", "updated_at"}),
	}
	if err := s.db.WithContext(ctx).Clauses(update).Create(&user).Error; err != nil {
		return User{}, fmt.Errorf("sign in %s: %w", p.DiscordID, err)
	}
	if err := s.db.WithContext(ctx).Where("discord_id = ?", p.DiscordID).First(&user).Error; err != nil {
		return User{}, fmt.Errorf("sign in %s: %w", p.DiscordID, err)
	}

	// 設定で owner に指定された人は、登録済みでも owner として入れるようにする
	if slices.Contains(s.ownerDiscordIDs, p.DiscordID) && (user.Role != RoleOwner || user.Status != StatusActive) {
		user.Role, user.Status = RoleOwner, StatusActive
		if err := s.db.WithContext(ctx).Model(&user).Updates(User{Role: RoleOwner, Status: StatusActive}).Error; err != nil {
			return User{}, fmt.Errorf("promote owner %s: %w", p.DiscordID, err)
		}
	}
	return user, nil
}

// CreateSession はログイン状態を作り、Cookie に入れるトークンを返す。
func (s *Store) CreateSession(ctx context.Context, userID uint) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	session := Session{TokenHash: hashToken(token), AdminUserID: userID, ExpiresAt: s.now().Add(SessionLifetime)}
	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return token, nil
}

// UserBySession はトークンからログイン中の管理者を返す。
// 期限切れのとき、管理者が active でないときは ErrNotFound。
func (s *Store) UserBySession(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrNotFound
	}
	var user User
	err := s.db.WithContext(ctx).
		Joins("JOIN admin_sessions ON admin_sessions.admin_user_id = admin_users.id").
		Where("admin_sessions.token_hash = ? AND admin_sessions.expires_at > ?", hashToken(token), s.now()).
		Where("admin_users.status = ?", StatusActive).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find session: %w", err)
	}
	return user, nil
}

// DeleteSession はログイン状態を消す(ログアウト)。
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	if err := s.db.WithContext(ctx).Where("token_hash = ?", hashToken(token)).Delete(&Session{}).Error; err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// List は管理者を登録順で返す。
func (s *Store) List(ctx context.Context) ([]User, error) {
	users := []User{}
	if err := s.db.WithContext(ctx).Order("id").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("list admin users: %w", err)
	}
	return users, nil
}

func (s *Store) Get(ctx context.Context, id uint) (User, error) {
	var user User
	err := s.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get admin user %d: %w", id, err)
	}
	return user, nil
}

// SetAccess は管理者の権限と状態を変える。actorID は操作している管理者で、自分自身は変えられない。
func (s *Store) SetAccess(ctx context.Context, actorID, id uint, role, status string) (User, error) {
	if !slices.Contains([]string{RoleOwner, RoleEditor}, role) || !slices.Contains([]string{StatusPending, StatusActive, StatusSuspended}, status) {
		return User{}, ErrInvalid
	}
	if actorID == id {
		return User{}, ErrSelfChange
	}
	user, err := s.Get(ctx, id)
	if err != nil {
		return User{}, err
	}
	user.Role, user.Status = role, status
	if err := s.db.WithContext(ctx).Model(&user).Select("role", "status").Updates(&user).Error; err != nil {
		return User{}, fmt.Errorf("update admin user %d: %w", id, err)
	}
	return user, nil
}

// Delete は管理者を消す。ログイン状態も一緒に消える。自分自身は消せない。
func (s *Store) Delete(ctx context.Context, actorID, id uint) error {
	if actorID == id {
		return ErrSelfChange
	}
	result := s.db.WithContext(ctx).Delete(&User{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete admin user %d: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
