package overdrive



// Library represents a public library entity in OverDrive.
type Library struct {
	ID               string           `json:"id"`
	PreferredKey     string           `json:"preferredKey"`
	VisitorKey       string           `json:"visitorKey"`
	FulfillmentID    string           `json:"fulfillmentId"`
	WebsiteID        int              `json:"websiteId"`
	AccessID         int              `json:"accessId"`
	ParentCRAccessID int              `json:"parentCRAccessId,omitempty"`
	Name             string           `json:"name"`
	Status           string           `json:"status"`
	Type             string           `json:"type"`
	IsConsortium     bool             `json:"isConsortium"`
	Accounts         []int            `json:"accounts"`
	Settings         LibrarySettings  `json:"settings"`
	Links            map[string]Link  `json:"links"`
	Formats          []LibraryFormat  `json:"formats,omitempty"`
	PrimaryPlatform  string           `json:"primaryPlatform"`
	EnabledPlatforms []string         `json:"enabledPlatforms"`
}

type LibrarySettings struct {
	PrimaryColor   ColorSetting `json:"primaryColor"`
	SecondaryColor ColorSetting `json:"secondaryColor"`
	Logo140X60     Link         `json:"logo140X60"`
	CookieSetting  string       `json:"cookieSetting"`
}

type ColorSetting struct {
	Hex string `json:"hex"`
	RGB struct {
		Red   int `json:"red"`
		Green int `json:"green"`
		Blue  int `json:"blue"`
	} `json:"rgb"`
}

type Link struct {
	Href string `json:"href"`
}

type LibraryFormat struct {
	MediaType string `json:"mediaType"`
	ID        string `json:"id"`
	Name      string `json:"name"`
}

// SearchResponse represents the result of a media search query.
type SearchResponse struct {
	TotalItems     int              `json:"totalItems"`
	TotalItemsText string           `json:"totalItemsText"`
	Items          []MediaItem      `json:"items"`
	Facets         map[string]Facet `json:"facets,omitempty"`
	Links          map[string]Link  `json:"links,omitempty"`
}

type Facet struct {
	Name  string       `json:"name"`
	Items []FacetItem  `json:"items"`
}

type FacetItem struct {
	IsApplied       bool   `json:"isApplied"`
	TotalItems      int    `json:"totalItems"`
	TotalItemsText  string `json:"totalItemsText"`
	ID              string `json:"id"`
	Name            string `json:"name"`
}

type MediaItem struct {
	ID                 string          `json:"id"`
	ReserveID          string          `json:"reserveId,omitempty"`
	Title              string          `json:"title"`
	SortTitle          string          `json:"sortTitle"`
	FirstCreatorName   string          `json:"firstCreatorName"`
	FirstCreatorID     int             `json:"firstCreatorId"`
	Type               MediaType       `json:"type"`
	IsAvailable        bool            `json:"isAvailable"`
	AvailableCopies    int             `json:"availableCopies"`
	OwnedCopies        int             `json:"ownedCopies"`
	HoldsCount         int             `json:"holdsCount"`
	StarRating         float64         `json:"starRating"`
	PublishDate        string          `json:"publishDate"`
	PublishDateText    string          `json:"publishDateText"`
	Covers             Covers          `json:"covers"`
	Formats            []MediaFormat   `json:"formats"`
	EstimatedWaitDays  int             `json:"estimatedWaitDays,omitempty"`
	AvailabilityType   string          `json:"availabilityType,omitempty"`
	IsOwned            bool            `json:"isOwned"`
	IsHoldable         bool            `json:"isHoldable"`
}

type MediaType struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Covers struct {
	Cover150Wide CoverInfo `json:"cover150Wide,omitempty"`
	Cover300Wide CoverInfo `json:"cover300Wide,omitempty"`
	Cover510Wide CoverInfo `json:"cover510Wide,omitempty"`
}

type CoverInfo struct {
	Href string `json:"href"`
}

type MediaFormat struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	FulfillmentType   string `json:"fulfillmentType,omitempty"`
	ISBN              string `json:"isbn,omitempty"`
	Duration          string `json:"duration,omitempty"`
}

// Availability represents title availability details from batch lookup.
type Availability struct {
	ID                string        `json:"id"`
	IsAvailable       bool          `json:"isAvailable"`
	AvailableCopies   int           `json:"availableCopies"`
	OwnedCopies       int           `json:"ownedCopies"`
	HoldsCount        int           `json:"holdsCount"`
	EstimatedWaitDays int           `json:"estimatedWaitDays"`
	AvailabilityType  string        `json:"availabilityType"`
	IsOwned           bool          `json:"isOwned"`
	IsHoldable        bool          `json:"isHoldable"`
	Formats           []MediaFormat `json:"formats,omitempty"`
}

type AvailabilityResponse struct {
	Items []Availability `json:"items"`
}
