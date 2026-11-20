// Package member はチームのメンバーの情報を扱う。
package member

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

// ErrInvalid は入力の内容に問題があるときのエラー。メッセージはそのまま管理画面に出す。
var ErrInvalid = errors.New("invalid member")

// ErrNotFound は指定したメンバーがいないときのエラー。
var ErrNotFound = errors.New("member not found")

// ErrSlugTaken は URL 用の名前がほかのメンバーと重なっているときのエラー。
var ErrSlugTaken = errors.New("slug is already taken")

// Detail は「誕生日|6月7日」のような、見出しと内容の 1 行。
type Detail struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// リンクの種類。サイトではこの種類からアイコンを決める。
const (
	LinkYouTube = "youtube"
	LinkX       = "x"
	LinkRaidori = "raidori"
	LinkBooth   = "booth"
	LinkOther   = "other"
)

var linkKinds = map[string]bool{LinkYouTube: true, LinkX: true, LinkRaidori: true, LinkBooth: true, LinkOther: true}

// Link はメンバーの外部リンク。
type Link struct {
	Kind string `json:"kind"`
	// Label は表示名。Kind が other のときに使う。
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Member はチームのメンバー。JSON の形がそのまま API の返す形になる。
type Member struct {
	ID uint `gorm:"primaryKey" json:"id"`
	// Slug は URL に使う名前。/members/<slug>/
	Slug string `json:"slug"`
	Name string `json:"name"`
	// Title は二つ名(四字熟語)。
	Title   string `json:"title"`
	Profile string `json:"profile"`
	// Color はイメージカラー(#rrggbb)。
	Color string `json:"color"`
	// ImageURL は立ち絵の URL。未登録なら空。
	ImageURL string   `json:"image_url"`
	Details  []Detail `gorm:"serializer:json" json:"details"`
	Links    []Link   `gorm:"serializer:json" json:"links"`
	// SortOrder は一覧での並び順。小さいほうが先。
	SortOrder int `json:"sort_order"`
	// HeroOrder はトップの整列での並び順(左から)。小さいほうが左。
	HeroOrder int       `json:"hero_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Input は管理画面から編集できる項目。立ち絵は別の API で差し替える。
type Input struct {
	Slug      string   `json:"slug"`
	Name      string   `json:"name"`
	Title     string   `json:"title"`
	Profile   string   `json:"profile"`
	Color     string   `json:"color"`
	Details   []Detail `json:"details"`
	Links     []Link   `json:"links"`
	SortOrder int      `json:"sort_order"`
	HeroOrder int      `json:"hero_order"`
}

var (
	slugPattern  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

// normalize は前後の空白を落とし、内容を確かめる。空の行(見出しも内容もない詳細、URL のないリンク)は捨てる。
func (in Input) normalize() (Input, error) {
	in.Slug = strings.TrimSpace(in.Slug)
	in.Name = strings.TrimSpace(in.Name)
	in.Title = strings.TrimSpace(in.Title)
	in.Profile = strings.TrimSpace(in.Profile)
	in.Color = strings.TrimSpace(in.Color)

	if !slugPattern.MatchString(in.Slug) {
		return in, fmt.Errorf("%w: URL用の名前は半角の英小文字、数字、ハイフンで入力してください", ErrInvalid)
	}
	if in.Name == "" {
		return in, fmt.Errorf("%w: 名前を入力してください", ErrInvalid)
	}
	if in.Color != "" && !colorPattern.MatchString(in.Color) {
		return in, fmt.Errorf("%w: カラーは #E72323 の形で入力してください", ErrInvalid)
	}

	details := []Detail{}
	for _, d := range in.Details {
		d.Label, d.Value = strings.TrimSpace(d.Label), strings.TrimSpace(d.Value)
		if d.Label == "" && d.Value == "" {
			continue
		}
		details = append(details, d)
	}
	in.Details = details

	links := []Link{}
	for _, l := range in.Links {
		l.Kind, l.Label, l.URL = strings.TrimSpace(l.Kind), strings.TrimSpace(l.Label), strings.TrimSpace(l.URL)
		if l.URL == "" {
			continue
		}
		if !linkKinds[l.Kind] {
			return in, fmt.Errorf("%w: リンクの種類が正しくありません", ErrInvalid)
		}
		// javascript: などのリンクをサイトに出さないよう、http(s) だけ受け付ける
		if u, err := url.Parse(l.URL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return in, fmt.Errorf("%w: リンクは https:// から始まる URL で入力してください(%s)", ErrInvalid, l.URL)
		}
		links = append(links, l)
	}
	in.Links = links
	return in, nil
}

func (in Input) applyTo(m *Member) {
	m.Slug, m.Name, m.Title, m.Profile, m.Color = in.Slug, in.Name, in.Title, in.Profile, in.Color
	m.Details, m.Links = in.Details, in.Links
	m.SortOrder, m.HeroOrder = in.SortOrder, in.HeroOrder
}

// Store はメンバーを DB から読み書きする。
type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

// List はメンバーを一覧の並び順で返す。
func (s *Store) List(ctx context.Context) ([]Member, error) {
	members := []Member{}
	if err := s.db.WithContext(ctx).Order("sort_order, id").Find(&members).Error; err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	return members, nil
}

// Get は ID でメンバーを 1 人返す。
func (s *Store) Get(ctx context.Context, id uint) (Member, error) {
	var m Member
	err := s.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return m, ErrNotFound
	}
	if err != nil {
		return m, fmt.Errorf("get member %d: %w", id, err)
	}
	return m, nil
}

// Create はメンバーを追加する。
func (s *Store) Create(ctx context.Context, in Input) (Member, error) {
	in, err := in.normalize()
	if err != nil {
		return Member{}, err
	}
	var m Member
	in.applyTo(&m)
	if err := s.db.WithContext(ctx).Create(&m).Error; err != nil {
		return Member{}, saveError(err)
	}
	return m, nil
}

// Update はメンバーの内容を入力で置き換える。立ち絵はそのまま。
func (s *Store) Update(ctx context.Context, id uint, in Input) (Member, error) {
	in, err := in.normalize()
	if err != nil {
		return Member{}, err
	}
	m, err := s.Get(ctx, id)
	if err != nil {
		return Member{}, err
	}
	in.applyTo(&m)
	if err := s.db.WithContext(ctx).Save(&m).Error; err != nil {
		return Member{}, saveError(err)
	}
	return m, nil
}

// SetImage は立ち絵の URL を差し替え、差し替える前の URL を返す。
func (s *Store) SetImage(ctx context.Context, id uint, imageURL string) (m Member, previous string, err error) {
	m, err = s.Get(ctx, id)
	if err != nil {
		return Member{}, "", err
	}
	previous = m.ImageURL
	m.ImageURL = imageURL
	if err := s.db.WithContext(ctx).Model(&m).Update("image_url", imageURL).Error; err != nil {
		return Member{}, "", fmt.Errorf("set image of member %d: %w", id, err)
	}
	return m, previous, nil
}

// Delete はメンバーを消し、消したメンバーを返す。
func (s *Store) Delete(ctx context.Context, id uint) (Member, error) {
	m, err := s.Get(ctx, id)
	if err != nil {
		return Member{}, err
	}
	if err := s.db.WithContext(ctx).Delete(&m).Error; err != nil {
		return Member{}, fmt.Errorf("delete member %d: %w", id, err)
	}
	return m, nil
}

func saveError(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrSlugTaken
	}
	return fmt.Errorf("save member: %w", err)
}
