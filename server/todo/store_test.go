package todo

import (
	"errors"
	"testing"
)

func TestStoreCreateListUpdateDelete(t *testing.T) {
	store := NewStore()

	first := store.Create("first", "one", false)
	second := store.Create("second", "two", true)

	if first.ID != 1 || second.ID != 2 {
		t.Fatalf("ids = %d, %d; want 1, 2", first.ID, second.ID)
	}
	if first.CreatedAt.IsZero() || second.UpdatedAt.Before(second.CreatedAt) {
		t.Fatal("timestamps were not set")
	}

	list := store.List()
	if len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Fatalf("list order = %+v; want newest first", list)
	}

	updated, err := store.Update(first.ID, "first edited", "changed", true)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "first edited" || updated.Description != "changed" || !updated.Completed {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.CreatedAt != first.CreatedAt {
		t.Fatal("update changed CreatedAt")
	}
	if updated.UpdatedAt.Before(first.UpdatedAt) {
		t.Fatal("update did not move UpdatedAt forward")
	}

	list = store.List()
	if list[1].Title != "first edited" || list[0].ID != second.ID {
		t.Fatalf("update reordered or missed the item: %+v", list)
	}

	if _, err := store.Update(99, "missing", "", false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing err = %v", err)
	}
	if err := store.Delete(99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing err = %v", err)
	}

	if err := store.Delete(second.ID); err != nil {
		t.Fatal(err)
	}
	list = store.List()
	if len(list) != 1 || list[0].ID != first.ID {
		t.Fatalf("after delete = %+v", list)
	}

	empty := NewStore().List()
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty list = %#v; want non-nil empty slice", empty)
	}
}
