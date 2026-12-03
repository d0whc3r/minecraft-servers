package catalog

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSyncReplacesCacheOnlyAfterVerification(t *testing.T) {
	workspace := t.TempDir()
	initial, err := Open(workspace, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := initial.Resolve("official:vanilla"); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name     string
		tag      string
		revision string
		damage   bool
		wantErr  string
	}{
		{name: "first sync", tag: "v1.0.0", revision: "v1.0.0"},
		{name: "corrupt asset", tag: "v1.1.0", revision: "v1.1.0", damage: true, wantErr: "checksum mismatch"},
		{name: "mismatched revision", tag: "v1.1.0", revision: "v1.0.0", wantErr: "differs from release tag"},
		{name: "invalid pointer", tag: "../v1.1.0", revision: "v1.1.0", wantErr: "invalid release tag"},
		{name: "next valid sync", tag: "v1.2.0", revision: "v1.2.0"},
	} {
		t.Run(test.name, func(t *testing.T) {
			payload, err := json.Marshal(bundle{
				SchemaVersion: bundleSchemaVersion,
				Revision:      test.revision,
				Profiles:      map[string]string{"release-profile": sampleProfile},
			})
			if err != nil {
				t.Fatal(err)
			}
			checksum := sha256.Sum256(payload)
			if test.damage {
				payload = append(payload, '!')
			}
			base := "/download/" + test.tag + "/"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/latest/download/mcservers-version.txt":
					fmt.Fprintln(w, test.tag)
				case base + "SHA256SUMS":
					fmt.Fprintf(w, "%x  %s\n", checksum, bundleAsset)
				case base + bundleAsset:
					w.Write(payload)
				default:
					t.Errorf("unexpected asset path %q", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)

			got, err := syncCatalog(t.Context(), server.Client(), server.URL, workspace)
			wantRevision := test.tag
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("syncCatalog error = %v, want %q", err, test.wantErr)
				}
				wantRevision = "v1.0.0"
			} else if err != nil || got != test.tag {
				t.Fatalf("syncCatalog = %q, %v, want %q", got, err, test.tag)
			}

			cached, err := Open(workspace, "dev")
			if err != nil {
				t.Fatal(err)
			}
			profile, err := cached.Resolve("release-profile")
			if err != nil || profile.Revision != wantRevision {
				t.Fatalf("cached revision = %q, error = %v, want %q", profile.Revision, err, wantRevision)
			}
		})
	}
}
