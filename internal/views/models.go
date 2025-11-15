package views

type App struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// Иконка приложения: small + large
	IconURL *AppIcon `json:"icon_url,omitempty"`

	// Галерея (скриншоты)
	Images []AppImage `json:"images,omitempty"`

	Category      AppCategory `json:"category"`
	Tags          []AppTag    `json:"tags"`
	DeveloperName string      `json:"developer_name"`
	AgeRating     int         `json:"age_rating"`
	APKURL        string      `json:"apk_url"`
	Rating        float64     `json:"rating"`

	// Embedding приложения
	Embedding map[AppCategory]float64 `json:"embedding"`
}

// AppImage изображение приложения
type AppImage struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

// AppCategory категории приложений
type AppCategory string

const (
	CategoryGame          AppCategory = "game"
	CategoryMusic         AppCategory = "music"
	CategoryProductivity  AppCategory = "productivity"
	CategorySocial        AppCategory = "social"
	CategoryEducation     AppCategory = "education"
	CategoryHealth        AppCategory = "health"
	CategoryFinance       AppCategory = "finance"
	CategoryNew           AppCategory = "new"
	CategoryEditorsChoice AppCategory = "editors_choice"
)

// AppTag теги приложений
type AppTag string

const (
	TagOffline      AppTag = "offline"
	TagAdFree       AppTag = "ad_free"
	TagOpenSource   AppTag = "open_source"
	TagAIPowered    AppTag = "ai_powered"
	TagEducation    AppTag = "education"
	TagProductivity AppTag = "productivity"
	TagTrending     AppTag = "trending"
	TagNew          AppTag = "new"
)

type Section struct {
	ID       string      `json:"id"`
	Header   string      `json:"header"`
	Category AppCategory `json:"category"`
	Apps     []App       `json:"apps"`
}

// UserEmbedding вектор предпочтений пользователя
type UserEmbedding struct {
	Values map[AppCategory]float64 `json:"values"`
}

// HomePageRequest запрос для главной страницы
type HomePageRequest struct {
	UserEmbedding   *UserEmbedding `json:"userEmbedding,omitempty"`
	LimitPerSection int            `json:"limitPerSection"`
}

// FilteredCatalogRequest запрос для фильтрованного каталога
type FilteredCatalogRequest struct {
	Filters       CatalogFilters `json:"filters"`
	UserEmbedding UserEmbedding  `json:"userEmbedding"`
	Limit         int            `json:"limit"`
}

// CatalogFilters фильтры для каталога
type CatalogFilters struct {
	Categories []AppCategory `json:"categories"`
	MinRating  float64       `json:"minRating"`
	MaxPrice   float64       `json:"maxPrice"`
	FreeOnly   bool          `json:"freeOnly"`
}

// User модель пользователя
type User struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Embedding UserEmbedding `json:"embedding"`
	CreatedAt int64         `json:"created_at"`
	UpdatedAt int64         `json:"updated_at"`
}

// AppIcon — иконки приложения (small / large)
type AppIcon struct {
	Small string `json:"small"`
	Large string `json:"large"`
}

type SWGError struct {
	Error string `json:"error" example:"error"`
}
