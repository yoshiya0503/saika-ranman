package member

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/dbtest"
)

var ctx = context.Background()

func validInput() Input {
	return Input{Slug: "miki", Name: "紬華ミキ"}
}

func TestListReturnsMembersInSortOrder(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	for _, in := range []Input{
		{Slug: "second", Name: "二番目", SortOrder: 2},
		{Slug: "first", Name: "一番目", SortOrder: 1},
	} {
		if _, err := store.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
	}

	members, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 2 || members[0].Slug != "first" || members[1].Slug != "second" {
		t.Errorf("members = %+v, want first then second", members)
	}
}

func TestListWithNoMembersIsEmptyNotNil(t *testing.T) {
	members, err := NewStore(dbtest.Open(t)).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if members == nil || len(members) != 0 {
		t.Errorf("members = %#v, want an empty non-nil slice so the API returns []", members)
	}
}

func TestCreateStoresDetailsAndLinksAndDropsEmptyRows(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	created, err := store.Create(ctx, Input{
		Slug: " miki ", Name: " 紬華ミキ ", Title: "明月之珠", Profile: "リーダーです。\n全力で挑みます！", Color: "#E72323",
		Details: []Detail{{Label: " 誕生日 ", Value: " 6月7日 "}, {Label: "", Value: ""}, {Label: "FAタグ", Value: "#miki_art"}},
		Links: []Link{
			{Kind: LinkYouTube, URL: " https://www.youtube.com/@mikichandesu "},
			{Kind: LinkBooth, URL: ""},
			{Kind: LinkOther, Label: "ライドリ", URL: "https://raidori.com/@mikichanLV1"},
		},
		SortOrder: 1, HeroOrder: 3,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Slug != "miki" || got.Name != "紬華ミキ" || got.Profile != "リーダーです。\n全力で挑みます！" || got.Color != "#E72323" {
		t.Errorf("member = %+v, want trimmed slug and name with the profile and color kept", got)
	}
	wantDetails := []Detail{{Label: "誕生日", Value: "6月7日"}, {Label: "FAタグ", Value: "#miki_art"}}
	if !reflect.DeepEqual(got.Details, wantDetails) {
		t.Errorf("details = %+v, want %+v", got.Details, wantDetails)
	}
	wantLinks := []Link{
		{Kind: LinkYouTube, URL: "https://www.youtube.com/@mikichandesu"},
		{Kind: LinkOther, Label: "ライドリ", URL: "https://raidori.com/@mikichanLV1"},
	}
	if !reflect.DeepEqual(got.Links, wantLinks) {
		t.Errorf("links = %+v, want %+v", got.Links, wantLinks)
	}
}

func TestCreateWithoutDetailsOrLinksStoresEmptyLists(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	created, err := store.Create(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Details == nil || got.Links == nil {
		t.Errorf("details = %#v, links = %#v; want empty non-nil lists so the API returns []", got.Details, got.Links)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	tests := map[string]func(*Input){
		"empty slug":             func(in *Input) { in.Slug = "" },
		"slug with upper case":   func(in *Input) { in.Slug = "Miki" },
		"slug with a slash":      func(in *Input) { in.Slug = "a/b" },
		"slug ending in hyphen":  func(in *Input) { in.Slug = "miki-" },
		"blank name":             func(in *Input) { in.Name = "  " },
		"color without hash":     func(in *Input) { in.Color = "E72323" },
		"color name":             func(in *Input) { in.Color = "red" },
		"javascript link":        func(in *Input) { in.Links = []Link{{Kind: LinkOther, URL: "javascript:alert(1)"}} },
		"link without a host":    func(in *Input) { in.Links = []Link{{Kind: LinkX, URL: "https://"}} },
		"link with unknown kind": func(in *Input) { in.Links = []Link{{Kind: "tiktok", URL: "https://example.com"}} },
	}
	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			in := validInput()
			breakIt(&in)
			if _, err := store.Create(ctx, in); !errors.Is(err, ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
	if members, _ := store.List(ctx); len(members) != 0 {
		t.Errorf("rejected inputs created %d members", len(members))
	}
}

func TestSlugMustBeUnique(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	if _, err := store.Create(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	other, err := store.Create(ctx, Input{Slug: "yura", Name: "珠恋狗ゆら"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.Create(ctx, validInput()); !errors.Is(err, ErrSlugTaken) {
		t.Errorf("creating a second miki: err = %v, want ErrSlugTaken", err)
	}
	if _, err := store.Update(ctx, other.ID, validInput()); !errors.Is(err, ErrSlugTaken) {
		t.Errorf("renaming yura to miki: err = %v, want ErrSlugTaken", err)
	}
}

func TestUpdateReplacesTheContentButKeepsTheImage(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	created, err := store.Create(ctx, Input{
		Slug: "miki", Name: "旧", Title: "旧二つ名", Details: []Detail{{Label: "誕生日", Value: "6月7日"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.SetImage(ctx, created.ID, "/uploads/members/miki-1.webp"); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Update(ctx, created.ID, Input{Slug: "miki", Name: "紬華ミキ", SortOrder: 4}); err != nil {
		t.Fatal(err)
	}

	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "紬華ミキ" || got.Title != "" || len(got.Details) != 0 || got.SortOrder != 4 {
		t.Errorf("member = %+v, want every editable field replaced (title and details cleared)", got)
	}
	if got.ImageURL != "/uploads/members/miki-1.webp" {
		t.Errorf("image = %q, want it untouched by Update", got.ImageURL)
	}
}

func TestSetImageReturnsThePreviousImage(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	created, err := store.Create(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}

	_, previous, err := store.SetImage(ctx, created.ID, "/uploads/a.png")
	if err != nil || previous != "" {
		t.Fatalf("first image: previous = %q, err = %v; want no previous image", previous, err)
	}
	m, previous, err := store.SetImage(ctx, created.ID, "/uploads/b.png")
	if err != nil || previous != "/uploads/a.png" || m.ImageURL != "/uploads/b.png" {
		t.Errorf("second image: member image = %q, previous = %q, err = %v", m.ImageURL, previous, err)
	}
}

func TestMissingMemberIsNotFound(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	if _, err := store.Get(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: err = %v, want ErrNotFound", err)
	}
	if _, err := store.Update(ctx, 99, validInput()); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update: err = %v, want ErrNotFound", err)
	}
	if _, _, err := store.SetImage(ctx, 99, "/uploads/a.png"); !errors.Is(err, ErrNotFound) {
		t.Errorf("SetImage: err = %v, want ErrNotFound", err)
	}
	if _, err := store.Delete(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete: err = %v, want ErrNotFound", err)
	}
}

func TestDeleteRemovesTheMember(t *testing.T) {
	store := NewStore(dbtest.Open(t))
	created, err := store.Create(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if members, _ := store.List(ctx); len(members) != 0 {
		t.Errorf("members after delete = %+v, want none", members)
	}
}

func TestSeedInitialKeepsEditedMembers(t *testing.T) {
	db := dbtest.Open(t)
	store := NewStore(db)
	if err := SeedInitial(ctx, db); err != nil {
		t.Fatal(err)
	}
	before, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	edited := Input{Slug: "miki", Name: "紬華ミキ", Profile: "編集済み", SortOrder: 1}
	if _, err := store.Update(ctx, before[0].ID, edited); err != nil {
		t.Fatal(err)
	}

	if err := SeedInitial(ctx, db); err != nil {
		t.Fatal(err)
	}

	members, err := store.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != len(initialMembers) {
		t.Fatalf("members = %d, want %d (no duplicates)", len(members), len(initialMembers))
	}
	if members[0].Slug != "miki" || members[0].Profile != "編集済み" || len(members[0].Links) != 0 {
		t.Errorf("first member = %+v, want miki with the edit kept (profile set, links cleared)", members[0])
	}
	if len(members[1].Links) != 2 || members[1].Links[0].Kind != LinkYouTube {
		t.Errorf("second member links = %+v, want the seeded YouTube and X links", members[1].Links)
	}
}
