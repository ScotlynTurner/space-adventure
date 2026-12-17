package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ScotlynTurner/space-adventure/internal/session"
	"github.com/ScotlynTurner/space-adventure/internal/store"
)

func TestStoryEditorAccessAndWrites(t *testing.T) {
	var deletedOption, deletedStory atomic.Bool
	supabase := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		readFields := func() map[string]any {
			var fields map[string]any
			if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
				t.Errorf("decode request body: %v", err)
			}
			return fields
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /rest/v1/User":
			fmt.Fprint(w, `[{"id":1,"username":"admin"}]`)
		case "GET /rest/v1/Story":
			fmt.Fprint(w, `[{"id":140,"description":"A signal arrives"}]`)
		case "GET /rest/v1/Ending":
			fmt.Fprint(w, `[{"id":1,"name":"Signal found"}]`)
		case "GET /rest/v1/StoryOption":
			fmt.Fprint(w, `[{"optionID":141},{"optionID":142}]`)
		case "GET /rest/v1/Option":
			fmt.Fprint(w, `[{"id":141,"option":"Investigate","ending":1},{"id":142,"option":"Leave","next":143}]`)
		case "POST /rest/v1/Option":
			fields := readFields()
			if len(fields) != 3 || fields["next"] != nil || fields["ending"] != nil {
				t.Errorf("unexpected option fields: %v", fields)
			}
			switch fields["option"] {
			case "Wait":
				fmt.Fprint(w, `[{"id":150}]`)
			case "Missing parent":
				fmt.Fprint(w, `[{"id":151}]`)
			default:
				t.Errorf("unexpected option text: %v", fields)
			}
		case "POST /rest/v1/StoryOption":
			fields := readFields()
			if fields["storyID"] != float64(140) || r.URL.Query().Get("on_conflict") != "storyID,optionID" {
				t.Errorf("unexpected story-option link: %v", fields)
			}
			switch fields["optionID"] {
			case float64(150):
				w.WriteHeader(http.StatusCreated)
			case float64(151):
				w.WriteHeader(http.StatusConflict)
				fmt.Fprint(w, `{"code":"23503","message":"story omitted"}`)
			default:
				t.Errorf("unexpected linked option: %v", fields)
			}
		case "POST /rest/v1/Story":
			fields := readFields()
			switch fields["description"] {
			case "New scene\nSecond line":
				if fields["image"] != "scene.png" {
					t.Errorf("unexpected story image: %v", fields)
				}
				fmt.Fprint(w, `[{"id":144}]`)
			case "Lost race":
				fmt.Fprint(w, `[{"id":145}]`)
			default:
				t.Errorf("unexpected story fields: %v", fields)
			}
		case "PATCH /rest/v1/Option":
			fields := readFields()
			ending, hasEnding := fields["ending"]
			if r.URL.Query().Get("id") != "eq.141" || r.URL.Query().Get("next") != "is.null" || !hasEnding || ending != nil {
				t.Errorf("unexpected option update: %s with %v", r.URL.RawQuery, fields)
			}
			switch fields["next"] {
			case float64(144):
				fmt.Fprint(w, `[{"id":141}]`)
			case float64(145):
				fmt.Fprint(w, `[]`)
			default:
				t.Errorf("unexpected next story: %v", fields)
			}
		case "DELETE /rest/v1/Option", "DELETE /rest/v1/Story":
			want := "eq.151"
			if r.URL.Path == "/rest/v1/Story" {
				want = "eq.145"
			}
			if id := r.URL.Query().Get("id"); id != want {
				t.Errorf("cleanup deleted %s, want %s", id, want)
			}
			if r.URL.Path == "/rest/v1/Story" {
				deletedStory.Store(true)
			} else {
				deletedOption.Store(true)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected Supabase request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer supabase.Close()

	db, err := store.NewSupabaseStore(supabase.URL, "test-key")
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := session.NewManager("test-session")
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(ServerDeps{StoryStore: db, AchievementStore: db, AuthStore: db, Sessions: sessions})
	const storyURL = "/story/AIw"
	const editorURL = "/admin/story/AIw"
	const optionsPath = editorURL + "/options"
	const storyPath = optionsPath + "/story"
	for _, tc := range []struct {
		name, method, path, form, location string
		userID                             int8
		code                               int
		crossSite                          bool
	}{
		{name: "guest story", method: "GET", path: storyURL, code: 200},
		{name: "regular story", method: "GET", path: storyURL, userID: 2, code: 200},
		{name: "admin story", method: "GET", path: storyURL, userID: 1, code: 200},
		{name: "legacy story", method: "GET", path: "/story/140", code: 302, location: storyURL},
		{name: "legacy ending", method: "GET", path: "/ending/1", code: 302, location: "/ending/AAE"},
		{name: "choose next story", method: "POST", path: storyURL, form: "optionID=142", code: 303, location: "/story/AI8"},
		{name: "choose ending", method: "POST", path: storyURL, form: "optionID=141", code: 303, location: "/ending/AAE"},
		{name: "new ending link", method: "GET", path: "/ending/AAE", code: 200},
		{name: "achievement list", method: "GET", path: "/achievements", code: 200},
		{name: "guest editor", method: "GET", path: "/admin", code: 403},
		{name: "regular editor", method: "GET", path: editorURL, userID: 2, code: 403},
		{name: "admin editor", method: "GET", path: editorURL, userID: 1, code: 200},
		{name: "guest option POST", method: "POST", path: optionsPath, form: "option=Wait", code: 403},
		{name: "regular story POST", method: "POST", path: storyPath, form: "optionID=141&description=New+scene", userID: 2, code: 403},
		{name: "cross-site admin POST", method: "POST", path: optionsPath, form: "option=Wait", userID: 1, code: 403, crossSite: true},
		{name: "two destinations", method: "POST", path: optionsPath, form: "option=Wait&next=140&ending=1", userID: 1, code: 400},
		{name: "add option", method: "POST", path: optionsPath, form: "option=Wait", userID: 1, code: 303, location: editorURL},
		{name: "rejected option link", method: "POST", path: optionsPath, form: "option=Missing+parent", userID: 1, code: 400},
		{name: "add linked story", method: "POST", path: storyPath, form: "optionID=141&description=New+scene%0ASecond+line&image=scene.png", userID: 1, code: 303, location: "/admin/story/AJA"},
		{name: "concurrent story update", method: "POST", path: storyPath, form: "optionID=141&description=Lost+race", userID: 1, code: 409},
		{name: "unrelated option", method: "POST", path: storyPath, form: "optionID=148&description=Unrelated", userID: 1, code: 404},
		{name: "reserve admin username", method: "POST", path: "/register", form: "username=Admin&password=test-password", code: 409},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.form))
			if tc.method == "POST" {
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			if tc.crossSite {
				r.Header.Set("Sec-Fetch-Site", "cross-site")
			}
			if tc.userID != 0 {
				login := httptest.NewRecorder()
				sessions.SetUserID(login, r, tc.userID)
				r.AddCookie(login.Result().Cookies()[0])
			}
			response := httptest.NewRecorder()
			app.ServeHTTP(response, r)
			if response.Code != tc.code || response.Header().Get("Location") != tc.location {
				t.Fatalf("got %d redirecting to %q, want %d redirecting to %q", response.Code, response.Header().Get("Location"), tc.code, tc.location)
			}
			if tc.method == "GET" && tc.code == http.StatusOK && (tc.path == storyURL || tc.path == editorURL) {
				body := response.Body.String()
				for _, marker := range []string{`data-open-dialog="add-option"`, `data-open-dialog="add-story-141"`} {
					if strings.Contains(body, marker) != (tc.userID == 1) {
						t.Errorf("unexpected visibility of %s for user %d", marker, tc.userID)
					}
				}
				if strings.Contains(body, `data-open-dialog="add-story-142"`) {
					t.Error("Add story appeared for an option with a next node")
				}
				if tc.userID == 1 {
					addOption := strings.Index(body, `data-open-dialog="add-option"`)
					lastOption := strings.Index(body, `Edit story 143`)
					if addOption <= lastOption || lastOption < 0 || strings.Contains(body, ">Submit</button>") {
						t.Error("expected Add option below the choices in place of Submit")
					}
					if !strings.Contains(body, `action="`+storyPath+`"`) || !strings.Contains(body, `name="optionID" value="141"`) {
						t.Error("expected the option ID in the form body and a reference in its action")
					}
				} else if !strings.Contains(body, `action="`+storyURL+`"`) || !strings.Contains(body, ">Submit</button>") {
					t.Error("expected players to submit choices using the story reference")
				}
			}
		})
	}
	if !deletedOption.Load() || !deletedStory.Load() {
		t.Error("expected both rejected edits to clean up their inserted rows")
	}
}
