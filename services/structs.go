package services

import "time"

// --- ServiceType ---

// ServiceType represents a Planning Center service type (e.g. "Sunday Morning").
type ServiceType struct {
	ID                         string
	Name                       string
	Sequence                   int
	Frequency                  string
	Permissions                string
	BackgroundCheckPermissions string
	AttachmentTypesEnabled     bool
	ScheduledPublish           bool
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	ArchivedAt                 *time.Time
	DeletedAt                  *time.Time
}

// CreateServiceTypeRequest contains fields for creating a service type.
type CreateServiceTypeRequest struct {
	Name     string `json:"name"`
	ParentID string `json:"parent_id,omitempty"`
}

// UpdateServiceTypeRequest contains fields for updating a service type.
type UpdateServiceTypeRequest struct {
	Name string `json:"name,omitempty"`
}

// --- Plan ---

// Plan represents a service plan within a service type.
type Plan struct {
	ID                   string
	Title                string
	SeriesTitle          string
	Dates                string
	ShortDates           string
	SortDate             time.Time
	TotalLength          int
	ItemsCount           int
	PlanPeopleCount      int
	PlanNotesCount       int
	NeededPositionsCount int
	ServiceTimeCount     int
	RehearsalTimeCount   int
	OtherTimeCount       int
	Public               bool
	MultiDay             bool
	RemindersDisabled    bool
	Rehearsable          bool
	PlanningCenterURL    string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	LastTimeAt           *time.Time
	FilesExpireAt        *time.Time
}

// CreatePlanRequest contains fields for creating a plan.
type CreatePlanRequest struct {
	Title       string `json:"title,omitempty"`
	Public      *bool  `json:"public,omitempty"`
	SeriesTitle string `json:"series_title,omitempty"`
}

// UpdatePlanRequest contains fields for updating a plan.
type UpdatePlanRequest struct {
	Title             string `json:"title,omitempty"`
	Public            *bool  `json:"public,omitempty"`
	SeriesTitle       string `json:"series_title,omitempty"`
	RemindersDisabled *bool  `json:"reminders_disabled,omitempty"`
}

// --- Item ---

// Item represents an item within a plan (song, header, media, or generic item).
type Item struct {
	ID              string
	Title           string
	Description     string
	HTMLDetails     string
	ItemType        string // "song", "header", "media", or "item"
	ServicePosition string // "pre", "post", or "during"
	Sequence        int
	Length          int
	KeyName         string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// CreateItemRequest contains fields for creating a plan item.
type CreateItemRequest struct {
	Title           string `json:"title,omitempty"`
	Description     string `json:"description,omitempty"`
	HTMLDetails     string `json:"html_details,omitempty"`
	ItemType        string `json:"item_type,omitempty"`
	ServicePosition string `json:"service_position,omitempty"`
	Sequence        *int   `json:"sequence,omitempty"`
	Length          *int   `json:"length,omitempty"`
	SongID          string `json:"song_id,omitempty"`
	ArrangementID   string `json:"arrangement_id,omitempty"`
	KeyID           string `json:"key_id,omitempty"`
}

// UpdateItemRequest contains fields for updating a plan item.
type UpdateItemRequest struct {
	Title           string `json:"title,omitempty"`
	Description     string `json:"description,omitempty"`
	HTMLDetails     string `json:"html_details,omitempty"`
	ServicePosition string `json:"service_position,omitempty"`
	Sequence        *int   `json:"sequence,omitempty"`
	Length          *int   `json:"length,omitempty"`
	SongID          string `json:"song_id,omitempty"`
	ArrangementID   string `json:"arrangement_id,omitempty"`
	KeyID           string `json:"key_id,omitempty"`
}

// --- Song ---

// Song represents a song in the Planning Center song library.
type Song struct {
	ID                      string
	Title                   string
	Author                  string
	Admin                   string
	Copyright               string
	CCLINumber              int
	Hidden                  bool
	Themes                  string
	Notes                   string
	LastScheduledShortDates string
	CreatedAt               time.Time
	UpdatedAt               time.Time
	LastScheduledAt         *time.Time
}

// CreateSongRequest contains fields for creating a song.
type CreateSongRequest struct {
	Title      string `json:"title"`
	Author     string `json:"author,omitempty"`
	Admin      string `json:"admin,omitempty"`
	Copyright  string `json:"copyright,omitempty"`
	CCLINumber *int   `json:"ccli_number,omitempty"`
	Hidden     *bool  `json:"hidden,omitempty"`
	Themes     string `json:"themes,omitempty"`
}

// UpdateSongRequest contains fields for updating a song.
type UpdateSongRequest struct {
	Title      string `json:"title,omitempty"`
	Author     string `json:"author,omitempty"`
	Admin      string `json:"admin,omitempty"`
	Copyright  string `json:"copyright,omitempty"`
	CCLINumber *int   `json:"ccli_number,omitempty"`
	Hidden     *bool  `json:"hidden,omitempty"`
	Themes     string `json:"themes,omitempty"`
}

// --- Team ---

// Team represents a volunteer team within a service type.
type Team struct {
	ID                          string
	Name                        string
	Sequence                    int
	StageColor                  string
	StageVariant                string
	DefaultStatus               string
	DefaultPrepareNotifications bool
	RehearsalTeam               bool
	SecureTeam                  bool
	AssignedDirectly            bool
	ScheduleTo                  string
	LastPlanFrom                string
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
	ArchivedAt                  *time.Time
	DeletedAt                   *time.Time
}

// --- Person ---

// Person represents a person in Planning Center Services.
type Person struct {
	ID                      string
	FirstName               string
	LastName                string
	FullName                string
	Permissions             string
	MaxPermissions          string
	Status                  string
	PhotoURL                string
	PhotoThumbnailURL       string
	Archived                bool
	CanEditAllPeople        bool
	CanViewAllPeople        bool
	SiteAdministrator       bool
	AssignedToRehearsalTeam bool
	PreferredApp            string
	CreatedAt               time.Time
	UpdatedAt               time.Time
	ArchivedAt              *time.Time
	Birthdate               *time.Time
	Anniversary             *time.Time
	LoggedInAt              *time.Time
}

// --- Folder ---

// Folder represents a folder that organizes service types.
type Folder struct {
	ID        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateFolderRequest contains fields for creating a folder.
type CreateFolderRequest struct {
	Name     string `json:"name"`
	ParentID string `json:"parent_id,omitempty"`
}

// UpdateFolderRequest contains fields for updating a folder.
type UpdateFolderRequest struct {
	Name string `json:"name,omitempty"`
}
