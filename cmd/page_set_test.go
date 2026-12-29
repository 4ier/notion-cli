package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestPageSetClearsProperties(t *testing.T) {
	const pageID = "31f4d69381a180629761e1f7c6dd6e7c"
	patched := make(chan map[string]interface{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			fmt.Fprint(w, `{"properties":{"Priority":{"type":"select"},"Tags":{"type":"multi_select"},"State":{"type":"status"},"Due":{"type":"date"},"Keep":{"type":"select"}}}`)
		case http.MethodPatch:
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			patched <- body
			fmt.Fprint(w, `{}`)
		default:
			http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()
	t.Setenv("NOTION_BASE_URL", server.URL)
	t.Setenv("NOTION_TOKEN", "test-token")

	_, _, err := executeCommand("page", "set", pageID, "Priority=", "Tags=", "State=", "Due=", "Keep=High")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"Priority": map[string]interface{}{"select": nil},
		"Tags":     map[string]interface{}{"multi_select": []interface{}{}},
		"State":    map[string]interface{}{"status": nil},
		"Due":      map[string]interface{}{"date": nil},
		"Keep":     map[string]interface{}{"select": map[string]interface{}{"name": "High"}},
	}
	select {
	case body := <-patched:
		if !reflect.DeepEqual(body["properties"], want) {
			t.Errorf("properties = %#v, want %#v", body["properties"], want)
		}
	default:
		t.Fatal("no page update sent")
	}
}
