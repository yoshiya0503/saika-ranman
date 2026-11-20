package member

import (
	"context"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(Models()...); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("TRUNCATE members RESTART IDENTITY").Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func TestListReturnsMembersInSortOrder(t *testing.T) {
	db := openTestDB(t)
	for _, m := range []Member{
		{Slug: "second", Name: "二番目", SortOrder: 2},
		{Slug: "first", Name: "一番目", SortOrder: 1},
	} {
		if err := db.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}

	members, err := NewStore(db).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 2 || members[0].Slug != "first" || members[1].Slug != "second" {
		t.Errorf("members = %+v, want first then second", members)
	}
}

func TestListWithNoMembersIsEmptyNotNil(t *testing.T) {
	members, err := NewStore(openTestDB(t)).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if members == nil || len(members) != 0 {
		t.Errorf("members = %#v, want an empty non-nil slice so the API returns []", members)
	}
}

func TestSeedInitialKeepsEditedMembers(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	if err := SeedInitial(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&Member{}).Where("slug = ?", "miki").Update("profile", "編集済み").Error; err != nil {
		t.Fatal(err)
	}

	if err := SeedInitial(ctx, db); err != nil {
		t.Fatal(err)
	}

	members, err := NewStore(db).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != len(initialMembers) {
		t.Fatalf("members = %d, want %d (no duplicates)", len(members), len(initialMembers))
	}
	if members[0].Slug != "miki" || members[0].Profile != "編集済み" {
		t.Errorf("first member = %+v, want miki with the edited profile kept", members[0])
	}
}
