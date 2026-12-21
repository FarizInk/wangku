package categories_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"

	"app/categories"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// setup seeds the default global categories, as a fresh install has.
func setup(t *testing.T) (*laraveltest.Client, context.Context, models.User) {
	t.Helper()
	tests.QuietSeeders(t)
	client := tests.New(t).Seed("bootstrap")

	return client, client.Context(), client.Create(factories.User)
}

func ptr[T any](v T) *T { return &v }

func list(t *testing.T, ctx context.Context, userID string, arah *string) []categories.Category {
	t.Helper()
	cats, err := categories.List(ctx, userID, arah)
	if err != nil {
		t.Fatal(err)
	}

	return cats
}

func names(cats []categories.Category) []string {
	out := []string{}
	for _, c := range cats {
		out = append(out, c.Nama)
	}

	return out
}

func find(cats []categories.Category, nama string) *categories.Category {
	for i := range cats {
		if cats[i].Nama == nama {
			return &cats[i]
		}
	}

	return nil
}

func create(t *testing.T, ctx context.Context, userID, arah, nama string) categories.Category {
	t.Helper()
	c, err := categories.CreateForUser(ctx, userID, arah, nama)
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestListMergesGlobalAndOwnSortedByName(t *testing.T) {
	_, ctx, u := setup(t)
	create(t, ctx, u.ID, "out", "Zalora")
	create(t, ctx, u.ID, "out", "Arsip")

	out := list(t, ctx, u.ID, ptr("out"))
	if want := []string{"Arsip", "Bills", "Entertainment", "Food", "Health", "Other", "Shopping", "Transport", "Zalora"}; !slices.Equal(names(out), want) {
		t.Errorf("out = %v", names(out))
	}
	if find(out, "Food").Mine || !find(out, "Zalora").Mine {
		t.Errorf("mine flags wrong: %+v", out)
	}
	if got := names(list(t, ctx, u.ID, ptr("in"))); !slices.Equal(got, []string{"Freelance", "Gifts", "Other", "Salary"}) {
		t.Errorf("in = %v", got)
	}
	// Without a direction: incoming first, then outgoing, each by name.
	if got := names(list(t, ctx, u.ID, nil)); !slices.Equal(got, []string{"Freelance", "Gifts", "Other", "Salary", "Arsip", "Bills", "Entertainment", "Food", "Health", "Other", "Shopping", "Transport", "Zalora"}) {
		t.Errorf("all = %v", got)
	}
}

func TestListHidesOtherUsersCategories(t *testing.T) {
	client, ctx, u := setup(t)
	create(t, ctx, client.Create(factories.User).ID, "out", "Rahasia")

	if find(list(t, ctx, u.ID, ptr("out")), "Rahasia") != nil {
		t.Error("another user's category is listed")
	}
	// The same name is free for this user.
	create(t, ctx, u.ID, "out", "Rahasia")
}

func TestCreateForUserReturnsMineWithNullIcon(t *testing.T) {
	_, ctx, u := setup(t)

	c := create(t, ctx, u.ID, "out", "Hobi")
	if c.ID == "" || c.Arah != "out" || c.Nama != "Hobi" || c.Icon != nil || !c.Mine {
		t.Errorf("category = %+v", c)
	}
}

func TestCreateForUserRejectsDuplicates(t *testing.T) {
	_, ctx, u := setup(t)

	if _, err := categories.CreateForUser(ctx, u.ID, "out", "Food"); err == nil || err.Error() != `category "Food" already exists` {
		t.Errorf("global duplicate: err = %v", err)
	}
	create(t, ctx, u.ID, "out", "unik-1")
	if _, err := categories.CreateForUser(ctx, u.ID, "out", "unik-1"); err == nil {
		t.Error("own duplicate accepted")
	}
	// Another direction is another category.
	create(t, ctx, u.ID, "in", "unik-1")
}

func TestRenameGlobalUpdatesList(t *testing.T) {
	_, ctx, u := setup(t)
	food := find(list(t, ctx, u.ID, ptr("out")), "Food")

	if err := categories.RenameGlobal(ctx, food.ID, "Kuliner"); err != nil {
		t.Fatal(err)
	}
	if got := names(list(t, ctx, u.ID, ptr("out"))); !slices.Contains(got, "Kuliner") || slices.Contains(got, "Food") {
		t.Errorf("out = %v", got)
	}
}

func TestRenameGlobalRejectsUserCategory(t *testing.T) {
	_, ctx, u := setup(t)
	mine := create(t, ctx, u.ID, "out", "milik-1")

	if err := categories.RenameGlobal(ctx, mine.ID, "baru"); err == nil || err.Error() != "only global categories can be renamed" {
		t.Errorf("err = %v", err)
	}
	if err := categories.RenameGlobal(ctx, "missing", "baru"); err == nil {
		t.Error("renamed a missing category")
	}
}

func TestRenameGlobalRejectsNameOfAnotherGlobal(t *testing.T) {
	_, ctx, u := setup(t)
	food := find(list(t, ctx, u.ID, ptr("out")), "Food")

	if err := categories.RenameGlobal(ctx, food.ID, "Transport"); err == nil || err.Error() != `category "Transport" already exists` {
		t.Errorf("err = %v", err)
	}
	if err := categories.RenameGlobal(ctx, food.ID, "Food"); err != nil {
		t.Errorf("rename to its own name: %v", err)
	}
	if err := categories.RenameGlobal(ctx, food.ID, "Food & drinks"); err != nil {
		t.Fatal(err)
	}
	if got := names(list(t, ctx, u.ID, ptr("out"))); !slices.Contains(got, "Food & drinks") {
		t.Errorf("out = %v", got)
	}
}

// The seven seeded expense categories take the seven slots, one each; a later
// category wraps around and moves nobody, and neither does a rename.
func TestHuesAreDistinctAndStable(t *testing.T) {
	_, ctx, u := setup(t)
	hues := func() map[string]int {
		t.Helper()
		got, err := categories.Hues(ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}

		return got
	}

	before := hues()
	for arah, want := range map[string]int{"out": 7, "in": 4} {
		seen := map[int]string{}
		for _, c := range list(t, ctx, u.ID, &arah) {
			hue, ok := before[c.ID]
			if !ok || hue < 0 || hue >= categories.HueCount {
				t.Fatalf("%s %s: hue %d, %v", arah, c.Nama, hue, ok)
			}
			if other, taken := seen[hue]; taken {
				t.Errorf("%s: %s and %s share hue %d", arah, other, c.Nama, hue)
			}
			seen[hue] = c.Nama
		}
		if len(seen) != want {
			t.Errorf("%s: %d hues, want %d", arah, len(seen), want)
		}
	}

	created := create(t, ctx, u.ID, "out", "Arsip")
	food := find(list(t, ctx, u.ID, ptr("out")), "Food")
	if err := categories.RenameGlobal(ctx, food.ID, "Zucchini"); err != nil {
		t.Fatal(err)
	}
	after := hues()
	for id, hue := range before {
		if after[id] != hue {
			t.Errorf("%s moved from hue %d to %d", id, hue, after[id])
		}
	}
	if got, ok := after[created.ID]; !ok || got < 0 || got >= categories.HueCount {
		t.Errorf("new category's hue = %d, %v", got, ok)
	}
}
