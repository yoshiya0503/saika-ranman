package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yoshiya0503/saika-ranman/apps/server/internal/dbtest"
)

var ctx = context.Background()

const ownerID = "111"

func newStore(t *testing.T) *Store {
	t.Helper()
	return NewStore(dbtest.Open(t), []string{ownerID})
}

// activeUser は承認済みの editor を作る。
func activeUser(t *testing.T, store *Store, owner User, discordID string) User {
	t.Helper()
	user, err := store.SignIn(ctx, Profile{DiscordID: discordID, Name: "編集者" + discordID})
	if err != nil {
		t.Fatal(err)
	}
	user, err = store.SetAccess(ctx, owner.ID, user.ID, RoleEditor, StatusActive)
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func signInOwner(t *testing.T, store *Store) User {
	t.Helper()
	owner, err := store.SignIn(ctx, Profile{DiscordID: ownerID, Name: "オーナー"})
	if err != nil {
		t.Fatal(err)
	}
	return owner
}

func TestStrangerSignsInAsPending(t *testing.T) {
	store := newStore(t)
	user, err := store.SignIn(ctx, Profile{DiscordID: "999", Name: "部外者", AvatarURL: "https://cdn.example/a.png"})
	if err != nil {
		t.Fatal(err)
	}
	if user.Status != StatusPending || user.Role != RoleEditor {
		t.Errorf("stranger = %s/%s, want editor/pending", user.Role, user.Status)
	}
	if user.Name != "部外者" || user.AvatarURL != "https://cdn.example/a.png" || user.LoginAt == nil {
		t.Errorf("stranger = %+v, want the Discord name, avatar and login time recorded", user)
	}
}

func TestConfiguredOwnerSignsInAsActiveOwner(t *testing.T) {
	owner := signInOwner(t, newStore(t))
	if owner.Role != RoleOwner || owner.Status != StatusActive {
		t.Errorf("owner = %s/%s, want owner/active", owner.Role, owner.Status)
	}
}

func TestOwnerAddedToTheConfigLaterIsPromotedOnNextSignIn(t *testing.T) {
	db := dbtest.Open(t)
	if _, err := NewStore(db, nil).SignIn(ctx, Profile{DiscordID: ownerID, Name: "あとからオーナー"}); err != nil {
		t.Fatal(err)
	}
	user, err := NewStore(db, []string{ownerID}).SignIn(ctx, Profile{DiscordID: ownerID, Name: "あとからオーナー"})
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != RoleOwner || user.Status != StatusActive {
		t.Errorf("user = %s/%s, want owner/active", user.Role, user.Status)
	}
}

func TestSigningInAgainKeepsAccessAndRefreshesTheProfile(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	first := activeUser(t, store, owner, "222")
	if _, err := store.SetAccess(ctx, owner.ID, first.ID, RoleEditor, StatusSuspended); err != nil {
		t.Fatal(err)
	}

	again, err := store.SignIn(ctx, Profile{DiscordID: "222", Name: "改名した"})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID || again.Name != "改名した" {
		t.Errorf("user = %+v, want the same row (id %d) with the new name", again, first.ID)
	}
	if again.Status != StatusSuspended {
		t.Errorf("status = %s, want suspended kept: signing in again must not restore access", again.Status)
	}
	if users, _ := store.List(ctx); len(users) != 2 {
		t.Errorf("users = %d, want 2 (owner and one editor, no duplicate)", len(users))
	}
}

func TestSessionFindsItsActiveUser(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	token, err := store.CreateSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}

	user, err := store.UserBySession(ctx, token)
	if err != nil || user.ID != owner.ID {
		t.Errorf("user = %+v, err = %v; want the owner", user, err)
	}
	for name, bad := range map[string]string{"empty": "", "unknown": "nope", "hash of the token": hashToken(token)} {
		if _, err := store.UserBySession(ctx, bad); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s token: err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestSessionExpires(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	token, err := store.CreateSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}

	store.now = func() time.Time { return time.Now().Add(SessionLifetime - time.Minute) }
	if _, err := store.UserBySession(ctx, token); err != nil {
		t.Errorf("just before expiry: err = %v, want the session still valid", err)
	}
	store.now = func() time.Time { return time.Now().Add(SessionLifetime + time.Minute) }
	if _, err := store.UserBySession(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Errorf("after expiry: err = %v, want ErrNotFound", err)
	}
}

func TestSuspendingAUserCutsOffTheirSessions(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	editor := activeUser(t, store, owner, "222")
	token, err := store.CreateSession(ctx, editor.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.SetAccess(ctx, owner.ID, editor.ID, RoleEditor, StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UserBySession(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Errorf("suspended user's session: err = %v, want ErrNotFound", err)
	}
}

func TestDeleteSessionLogsOutOnlyThatSession(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	phone, _ := store.CreateSession(ctx, owner.ID)
	laptop, _ := store.CreateSession(ctx, owner.ID)

	if err := store.DeleteSession(ctx, phone); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UserBySession(ctx, phone); !errors.Is(err, ErrNotFound) {
		t.Errorf("logged-out session: err = %v, want ErrNotFound", err)
	}
	if _, err := store.UserBySession(ctx, laptop); err != nil {
		t.Errorf("other session: err = %v, want it still valid", err)
	}
}

func TestSetAccessRejectsSelfChangeAndBadValues(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	editor := activeUser(t, store, owner, "222")

	if _, err := store.SetAccess(ctx, owner.ID, owner.ID, RoleEditor, StatusActive); !errors.Is(err, ErrSelfChange) {
		t.Errorf("demoting yourself: err = %v, want ErrSelfChange", err)
	}
	if _, err := store.SetAccess(ctx, owner.ID, editor.ID, "god", StatusActive); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown role: err = %v, want ErrInvalid", err)
	}
	if _, err := store.SetAccess(ctx, owner.ID, editor.ID, RoleEditor, "banned"); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown status: err = %v, want ErrInvalid", err)
	}
	if _, err := store.SetAccess(ctx, owner.ID, 99, RoleEditor, StatusActive); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing user: err = %v, want ErrNotFound", err)
	}
	got, _ := store.Get(ctx, owner.ID)
	if got.Role != RoleOwner || got.Status != StatusActive {
		t.Errorf("owner after rejected changes = %s/%s, want owner/active", got.Role, got.Status)
	}
}

func TestDeleteRemovesTheUserAndTheirSessions(t *testing.T) {
	store := newStore(t)
	owner := signInOwner(t, store)
	editor := activeUser(t, store, owner, "222")
	token, _ := store.CreateSession(ctx, editor.ID)

	if err := store.Delete(ctx, owner.ID, owner.ID); !errors.Is(err, ErrSelfChange) {
		t.Errorf("deleting yourself: err = %v, want ErrSelfChange", err)
	}
	if err := store.Delete(ctx, owner.ID, editor.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.UserBySession(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleted user's session: err = %v, want ErrNotFound", err)
	}
	if err := store.Delete(ctx, owner.ID, editor.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting twice: err = %v, want ErrNotFound", err)
	}
}
