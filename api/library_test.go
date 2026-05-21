package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestLibraryService_GetLibraries(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/exerciselibrary/v2/libraries", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"exerciseLibraryId": 1, "name": "Run Library"}]`)
	})

	ctx := context.Background()
	libraries, err := client.Library.GetLibraries(ctx)
	if err != nil {
		t.Fatalf("Library.GetLibraries returned error: %v", err)
	}

	if len(libraries) != 1 || libraries[0]["name"] != "Run Library" {
		t.Errorf("libraries = %#v, want one raw library", libraries)
	}
}

func TestLibraryService_GetLibraryItems(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/exerciselibrary/v2/libraries/1/items", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"exerciseLibraryItemId": 10, "itemName": "Easy Run"}]`)
	})

	ctx := context.Background()
	items, err := client.Library.GetLibraryItems(ctx, 1)
	if err != nil {
		t.Fatalf("Library.GetLibraryItems returned error: %v", err)
	}

	if len(items) != 1 || items[0]["itemName"] != "Easy Run" {
		t.Errorf("items = %#v, want one raw library item", items)
	}
}

func TestLibraryService_GetLibraryItem(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/exerciselibrary/v2/libraries/1/items", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
			{"exerciseLibraryItemId": 10, "itemName": "Easy Run"},
			{"exerciseLibraryItemId": 11, "itemName": "Long Run"}
		]`)
	})

	ctx := context.Background()
	item, err := client.Library.GetLibraryItem(ctx, 1, 11)
	if err != nil {
		t.Fatalf("Library.GetLibraryItem returned error: %v", err)
	}

	if item["itemName"] != "Long Run" {
		t.Errorf("itemName = %v, want Long Run", item["itemName"])
	}
}

func TestLibraryService_GetLibraryItem_NotFound(t *testing.T) {
	t.Parallel()
	client, mux, teardown := setup(t)
	defer teardown()

	mux.HandleFunc("/exerciselibrary/v2/libraries/1/items", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"exerciseLibraryItemId": 10, "itemName": "Easy Run"}]`)
	})

	ctx := context.Background()
	_, err := client.Library.GetLibraryItem(ctx, 1, 99)
	if !IsNotFound(err) {
		t.Fatalf("Library.GetLibraryItem error = %v, want not found", err)
	}
}
