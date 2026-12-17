package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SupabaseStore is a reusable Supabase PostgREST client. Domain operations
// select their table and filters while sharing the same HTTP implementation.
type SupabaseStore struct {
	baseURL       string
	apiKey        string
	storageBucket string
	client        *http.Client
}

var ErrRecordNotFound = errors.New("record not found")
var ErrOptionAlreadyLinked = errors.New("option already leads to a story")

const (
	storyTable           = "Story"
	storyOptionTable     = "StoryOption"
	optionTable          = "Option"
	endingTable          = "Ending"
	achievementTable     = "Achievement"
	userAchievementTable = "UserAchievement"
	userTable            = "User"
)

var ErrUserAlreadyExists = errors.New("user already exists")

const defaultStorageBucket = "game-media"

type PostgRESTError struct {
	Code    string
	Message string
	Status  int `json:"-"`
}

func (e *PostgRESTError) Error() string {
	return e.Code + ": " + e.Message
}

// NewSupabaseStore creates a store using a Supabase project URL and a server-side
// secret key. Keep the key on the server; Supabase secret keys bypass RLS.
func NewSupabaseStore(projectURL, secretKey string) (*SupabaseStore, error) {
	return NewSupabaseStoreWithBucket(projectURL, secretKey, defaultStorageBucket)
}

// NewSupabaseStoreWithBucket creates a Supabase store with a media bucket for public assets.
func NewSupabaseStoreWithBucket(projectURL, secretKey, storageBucket string) (*SupabaseStore, error) {
	parsedURL, err := url.Parse(strings.TrimSpace(projectURL))
	if err != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") || parsedURL.Host == "" {
		return nil, fmt.Errorf("valid Supabase project URL is required")
	}
	if strings.TrimSpace(secretKey) == "" {
		return nil, fmt.Errorf("Supabase secret key is required")
	}
	storageBucket = strings.TrimSpace(storageBucket)
	if storageBucket == "" || strings.ContainsAny(storageBucket, "/?#") {
		return nil, fmt.Errorf("valid Supabase Storage bucket name is required")
	}

	return &SupabaseStore{
		baseURL:       strings.TrimRight(parsedURL.String(), "/"),
		apiKey:        strings.TrimSpace(secretKey),
		storageBucket: storageBucket,
		client:        &http.Client{Timeout: 15 * time.Second},
	}, nil
}

// mediaURL turns a bucket-relative object path into its public URL. Absolute
// HTTP URLs remain supported for media hosted outside this Supabase project.
func (s *SupabaseStore) mediaURL(objectPath string) string {
	objectPath = strings.TrimSpace(objectPath)
	if objectPath == "" {
		return ""
	}
	if parsed, err := url.Parse(objectPath); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
		return objectPath
	}

	objectPath = strings.Trim(objectPath, "/")
	if objectPath == "" {
		return ""
	}
	segments := strings.Split(objectPath, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return s.baseURL + "/storage/v1/object/public/" + url.PathEscape(s.storageBucket) + "/" + strings.Join(segments, "/")
}

// GetStory loads one story row by its numeric ID.
func (s *SupabaseStore) GetStory(ctx context.Context, id int16) (StoryNode, error) {
	if err := validateStoryID(id); err != nil {
		return StoryNode{}, err
	}
	query := url.Values{"id": {"eq." + strconv.FormatInt(int64(id), 10)}}
	responseBody, err := s.request(ctx, storyTable, http.MethodGet, query, nil)
	if err != nil {
		return StoryNode{}, err
	}
	var rows []StoryNode
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return StoryNode{}, fmt.Errorf("decode story %d: %w", id, err)
	}
	if len(rows) == 0 {
		return StoryNode{}, fmt.Errorf("%w: story %d", ErrRecordNotFound, id)
	}
	rows[0].Image = s.mediaURL(rows[0].Image)
	return rows[0], nil
}

// GetEnding loads one ending row by its numeric ID.
func (s *SupabaseStore) GetEnding(ctx context.Context, id int16) (EndingNode, error) {
	if id <= 0 {
		return EndingNode{}, fmt.Errorf("ending ID must be positive")
	}
	query := url.Values{"id": {"eq." + strconv.FormatInt(int64(id), 10)}}
	responseBody, err := s.request(ctx, endingTable, http.MethodGet, query, nil)
	if err != nil {
		return EndingNode{}, err
	}
	var rows []EndingNode
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return EndingNode{}, fmt.Errorf("decode ending %d: %w", id, err)
	}
	if len(rows) == 0 {
		return EndingNode{}, fmt.Errorf("%w: ending %d", ErrRecordNotFound, id)
	}
	rows[0].Image = s.mediaURL(rows[0].Image)
	rows[0].Audio = s.mediaURL(rows[0].Audio)
	return rows[0], nil
}

// HasUserAchievement checks whether the user already earned the achievement.
func (s *SupabaseStore) HasUserAchievement(ctx context.Context, userID, achievementID int8) (bool, error) {
	if userID <= 0 || achievementID <= 0 {
		return false, fmt.Errorf("user ID and achievement ID must be positive")
	}
	query := url.Values{
		"select":        {"userID"},
		"userID":        {"eq." + strconv.FormatInt(int64(userID), 10)},
		"achievementID": {"eq." + strconv.FormatInt(int64(achievementID), 10)},
	}
	responseBody, err := s.request(ctx, userAchievementTable, http.MethodGet, query, nil)
	if err != nil {
		return false, err
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return false, fmt.Errorf("decode user achievement lookup: %w", err)
	}
	return len(rows) > 0, nil
}

// AddUserAchievement records a first-time achievement unlock.
func (s *SupabaseStore) AddUserAchievement(ctx context.Context, record UserAchievement) error {
	if record.UserID <= 0 || record.AchievementID <= 0 {
		return fmt.Errorf("user ID and achievement ID must be positive")
	}
	body, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode user achievement: %w", err)
	}
	query := url.Values{"on_conflict": {"userID,achievementID"}}
	_, err = s.requestWithPrefer(ctx, userAchievementTable, http.MethodPost, query, body, "resolution=ignore-duplicates,return=representation")
	return err
}

// GetUserAchievements loads the achievement records linked to a user's unlock rows.
func (s *SupabaseStore) GetUserAchievements(ctx context.Context, userID int8) ([]Achievement, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("user ID must be positive")
	}

	userQuery := url.Values{
		"select": {"achievementID"},
		"userID": {"eq." + strconv.FormatInt(int64(userID), 10)},
		"order":  {"achievementID.asc"},
	}
	userBody, err := s.request(ctx, userAchievementTable, http.MethodGet, userQuery, nil)
	if err != nil {
		return nil, err
	}
	var userRows []struct {
		AchievementID int8 `json:"achievementID"`
	}
	if err := json.Unmarshal(userBody, &userRows); err != nil {
		return nil, fmt.Errorf("decode user achievements for user %d: %w", userID, err)
	}
	if len(userRows) == 0 {
		return []Achievement{}, nil
	}

	ids := make([]string, 0, len(userRows))
	for _, row := range userRows {
		if row.AchievementID <= 0 {
			return nil, fmt.Errorf("user %d has invalid achievement ID %d", userID, row.AchievementID)
		}
		ids = append(ids, strconv.FormatInt(int64(row.AchievementID), 10))
	}
	achievementQuery := url.Values{
		"select": {"id,name,icon"},
		"id":     {"in.(" + strings.Join(ids, ",") + ")"},
		"order":  {"id.asc"},
	}
	achievementBody, err := s.request(ctx, achievementTable, http.MethodGet, achievementQuery, nil)
	if err != nil {
		return nil, err
	}
	var achievements []Achievement
	if err := json.Unmarshal(achievementBody, &achievements); err != nil {
		return nil, fmt.Errorf("decode achievements for user %d: %w", userID, err)
	}
	for i := range achievements {
		achievements[i].Icon = s.mediaURL(achievements[i].Icon)
	}
	return achievements, nil
}

// GetUserByUsername loads a user record for authentication.
func (s *SupabaseStore) GetUserByUsername(ctx context.Context, username string) (User, error) {
	query := url.Values{
		"select":   {"id,username,password"},
		"username": {"eq." + username},
		"limit":    {"1"},
	}
	responseBody, err := s.request(ctx, userTable, http.MethodGet, query, nil)
	if err != nil {
		return User{}, err
	}
	var rows []User
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return User{}, fmt.Errorf("decode user record: %w", err)
	}
	if len(rows) == 0 {
		return User{}, ErrRecordNotFound
	}
	return rows[0], nil
}

// CreateUser stores a user with an already-hashed password and returns its ID.
func (s *SupabaseStore) CreateUser(ctx context.Context, username, passwordHash string) (User, error) {
	body, err := json.Marshal(struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{Username: username, Password: passwordHash})
	if err != nil {
		return User{}, fmt.Errorf("encode user record: %w", err)
	}
	responseBody, err := s.request(ctx, userTable, http.MethodPost, nil, body)
	if err != nil {
		var apiErr *PostgRESTError
		if errors.As(err, &apiErr) && apiErr.Code == "23505" {
			return User{}, ErrUserAlreadyExists
		}
		return User{}, err
	}
	var rows []User
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return User{}, fmt.Errorf("decode created user: %w", err)
	}
	if len(rows) == 0 {
		return User{}, fmt.Errorf("Supabase did not return the created user")
	}
	return rows[0], nil
}

// GetOptionsForStory follows StoryOption links and loads their Option rows.
func (s *SupabaseStore) GetOptionsForStory(ctx context.Context, storyID int16) ([]Option, error) {
	if err := validateStoryID(storyID); err != nil {
		return nil, err
	}

	linksQuery := url.Values{
		"select":  {"optionID"},
		"storyID": {"eq." + strconv.FormatInt(int64(storyID), 10)},
		"order":   {"optionID.asc"},
	}
	linksBody, err := s.request(ctx, storyOptionTable, http.MethodGet, linksQuery, nil)
	if err != nil {
		return nil, err
	}
	var links []StoryOption
	if err := json.Unmarshal(linksBody, &links); err != nil {
		return nil, fmt.Errorf("decode story option links for story %d: %w", storyID, err)
	}
	if len(links) == 0 {
		return []Option{}, nil
	}

	optionIDs := make([]string, 0, len(links))
	for _, link := range links {
		if link.OptionID <= 0 {
			return nil, fmt.Errorf("story %d has invalid option ID %d", storyID, link.OptionID)
		}
		optionIDs = append(optionIDs, strconv.FormatInt(int64(link.OptionID), 10))
	}
	optionsQuery := url.Values{
		"id":    {"in.(" + strings.Join(optionIDs, ",") + ")"},
		"order": {"id.asc"},
	}
	optionsBody, err := s.request(ctx, optionTable, http.MethodGet, optionsQuery, nil)
	if err != nil {
		return nil, err
	}
	var options []Option
	if err := json.Unmarshal(optionsBody, &options); err != nil {
		return nil, fmt.Errorf("decode options for story %d: %w", storyID, err)
	}
	return options, nil
}

func (s *SupabaseStore) AddOptionToStory(ctx context.Context, storyID int16, option Option) error {
	optionID, err := s.insertEditorRow(ctx, optionTable, map[string]any{
		"option": option.Opt, "next": nullableStoryID(option.NextNodeID), "ending": nullableStoryID(option.EndingID),
	})
	if err != nil {
		return err
	}
	body, err := json.Marshal(StoryOption{StoryID: storyID, OptionID: optionID})
	if err != nil {
		return s.discardEditorRow(ctx, optionTable, optionID, err)
	}
	query := url.Values{"on_conflict": {"storyID,optionID"}}
	const prefer = "resolution=ignore-duplicates,return=minimal"
	_, err = s.requestWithPrefer(ctx, storyOptionTable, http.MethodPost, query, body, prefer)
	if err == nil {
		return nil
	}
	if isRejectedWrite(err) {
		return s.discardEditorRow(ctx, optionTable, optionID, err)
	}
	// An interrupted response may have committed the link. Retry the same pair.
	retryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, retryErr := s.requestWithPrefer(retryCtx, storyOptionTable, http.MethodPost, query, body, prefer); retryErr != nil {
		return fmt.Errorf("could not confirm story link for option %d: %w", optionID, errors.Join(err, retryErr))
	}
	return nil
}

func (s *SupabaseStore) AddStoryToOption(ctx context.Context, storyID, optionID int16, story StoryNode) (int16, error) {
	options, err := s.GetOptionsForStory(ctx, storyID)
	if err != nil {
		return 0, err
	}
	index := slices.IndexFunc(options, func(option Option) bool { return option.ID == optionID })
	if index == -1 {
		return 0, fmt.Errorf("%w: option %d on story %d", ErrRecordNotFound, optionID, storyID)
	}
	if options[index].NextNodeID > 0 {
		return 0, ErrOptionAlreadyLinked
	}
	newStoryID, err := s.insertEditorRow(ctx, storyTable, map[string]any{
		"description": story.Description, "image": story.Image,
	})
	if err != nil {
		return 0, err
	}
	body, err := json.Marshal(map[string]any{"next": newStoryID, "ending": nil})
	if err != nil {
		return 0, s.discardEditorRow(ctx, storyTable, newStoryID, err)
	}
	query := url.Values{"id": {"eq." + strconv.Itoa(int(optionID))}, "next": {"is.null"}, "select": {"id"}}
	response, err := s.request(ctx, optionTable, http.MethodPatch, query, body)
	if err == nil {
		err = requireReturnedRow(response, optionID)
		if err == nil {
			return newStoryID, nil
		}
		if errors.Is(err, ErrRecordNotFound) {
			return 0, s.discardEditorRow(ctx, storyTable, newStoryID, ErrOptionAlreadyLinked)
		}
	}
	if isRejectedWrite(err) {
		return 0, s.discardEditorRow(ctx, storyTable, newStoryID, err)
	}
	// Check an uncertain update before reporting failure. It may already be visible.
	checkCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	options, checkErr := s.GetOptionsForStory(checkCtx, storyID)
	for _, option := range options {
		if option.ID == optionID && option.NextNodeID == newStoryID {
			return newStoryID, nil
		}
	}
	return 0, fmt.Errorf("could not confirm option link for story %d: %w", newStoryID, errors.Join(err, checkErr))
}

func nullableStoryID(id int16) *int16 {
	if id == 0 {
		return nil
	}
	return &id
}

func (s *SupabaseStore) insertEditorRow(ctx context.Context, table string, fields map[string]any) (int16, error) {
	body, err := json.Marshal(fields)
	if err != nil {
		return 0, fmt.Errorf("encode %s row: %w", table, err)
	}
	response, err := s.request(ctx, table, http.MethodPost, url.Values{"select": {"id"}}, body)
	if err != nil {
		return 0, err
	}
	var rows []struct{ ID int16 }
	if err := json.Unmarshal(response, &rows); err != nil {
		return 0, fmt.Errorf("decode inserted %s row: %w", table, err)
	}
	if len(rows) != 1 || rows[0].ID <= 0 {
		return 0, fmt.Errorf("insert into %s did not return a valid ID", table)
	}
	return rows[0].ID, nil
}

func isRejectedWrite(err error) bool {
	var apiErr *PostgRESTError
	return errors.As(err, &apiErr) && apiErr.Status >= 400 && apiErr.Status < 500
}

func (s *SupabaseStore) discardEditorRow(ctx context.Context, table string, id int16, cause error) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	query := url.Values{"id": {"eq." + strconv.Itoa(int(id))}}
	if _, err := s.requestWithPrefer(cleanupCtx, table, http.MethodDelete, query, nil, "return=minimal"); err != nil {
		return errors.Join(cause, fmt.Errorf("remove unlinked %s row %d: %w", table, id, err))
	}
	return cause
}

// AddStory inserts a new story row. Duplicate IDs are returned as an error.
func (s *SupabaseStore) AddStory(ctx context.Context, story StoryNode) error {
	if err := validateStoryID(story.ID); err != nil {
		return err
	}
	body, err := json.Marshal(story)
	if err != nil {
		return fmt.Errorf("encode story %d: %w", story.ID, err)
	}
	_, err = s.request(ctx, storyTable, http.MethodPost, nil, body)
	return err
}

// UpdateStory replaces the editable fields of an existing story row.
func (s *SupabaseStore) UpdateStory(ctx context.Context, story StoryNode) error {
	if err := validateStoryID(story.ID); err != nil {
		return err
	}
	body, err := json.Marshal(struct {
		Description string `json:"description"`
		Image       string `json:"image"`
	}{Description: story.Description, Image: story.Image})
	if err != nil {
		return fmt.Errorf("encode story %d: %w", story.ID, err)
	}
	query := url.Values{"id": {"eq." + strconv.FormatInt(int64(story.ID), 10)}}
	responseBody, err := s.request(ctx, storyTable, http.MethodPatch, query, body)
	if err != nil {
		return err
	}
	return requireReturnedRow(responseBody, story.ID)
}

// DeleteStory removes a story row by ID.
func (s *SupabaseStore) DeleteStory(ctx context.Context, id int16) error {
	if err := validateStoryID(id); err != nil {
		return err
	}
	query := url.Values{"id": {"eq." + strconv.FormatInt(int64(id), 10)}}
	responseBody, err := s.request(ctx, storyTable, http.MethodDelete, query, nil)
	if err != nil {
		return err
	}
	return requireReturnedRow(responseBody, id)
}

func validateStoryID(id int16) error {
	if id <= 0 {
		return fmt.Errorf("story ID must be positive")
	}
	return nil
}

func requireReturnedRow(responseBody []byte, id int16) error {
	var rows []json.RawMessage
	if err := json.Unmarshal(responseBody, &rows); err != nil {
		return fmt.Errorf("decode Supabase response for row %d: %w", id, err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("%w: row %d", ErrRecordNotFound, id)
	}
	return nil
}

// request sends a PostgREST request to any table and returns its response body.
func (s *SupabaseStore) request(ctx context.Context, table, method string, query url.Values, body []byte) ([]byte, error) {
	return s.requestWithPrefer(ctx, table, method, query, body, "return=representation")
}

func (s *SupabaseStore) requestWithPrefer(ctx context.Context, table, method string, query url.Values, body []byte, prefer string) ([]byte, error) {
	if strings.TrimSpace(table) == "" || strings.ContainsAny(table, "/?#") {
		return nil, fmt.Errorf("invalid Supabase table name")
	}
	endpoint, err := url.Parse(s.baseURL + "/rest/v1/" + url.PathEscape(table))
	if err != nil {
		return nil, fmt.Errorf("build Supabase request URL: %w", err)
	}
	endpoint.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build Supabase request: %w", err)
	}
	request.Header.Set("apikey", s.apiKey)
	// Legacy service_role keys are JWTs and need the standard bearer header.
	// New Supabase secret keys are not JWTs and are sent only as apikey.
	if strings.Count(s.apiKey, ".") == 2 {
		request.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Prefer", prefer)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send Supabase request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read Supabase response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		var apiErr PostgRESTError
		if err := json.Unmarshal(responseBody, &apiErr); err == nil && apiErr.Code != "" {
			apiErr.Status = response.StatusCode
			return nil, fmt.Errorf("Supabase request failed (%s): %w", response.Status, &apiErr)
		}
		return nil, fmt.Errorf("Supabase request failed (%s): %s", response.Status, strings.TrimSpace(string(responseBody)))
	}
	return responseBody, nil
}
