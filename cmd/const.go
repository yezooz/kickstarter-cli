package cmd

const (
	// category params
	ParamRawOutput      = "raw"
	ParamJSONOutput     = "json"
	ParamOnlyPointNum   = "only-point-num"
	ParamOnlyCommentNum = "only-comment-num"
	ParamFirstItem      = "first"
	ParamTopItems       = "top"
	ParamBottomItems    = "bottom"

	CategoryArt          = "art"
	CategoryComics       = "comics"
	CategoryDance        = "dance"
	CategoryDesign       = "design"
	CategoryFashion      = "fashion"
	CategoryFilmAndVideo = "film & video"
	CategoryFood         = "food"
	CategoryGames        = "games"
	CategoryHardware     = "hardware"
	CategoryJournalism   = "journalism"
	CategoryMusic        = "music"
	CategoryPhotography  = "photography"
	CategoryPublishing   = "publishing"
	CategoryTechnology   = "technology"
	CategoryTheatre      = "theatre"

	SortByMagic      = "magic"
	SortByPopularity = "popularity"
	SortByDate       = "newest"
	SortByEndDate    = "end_date"
	SortByMostFunded = "most_funded"

	StateLive       = "live"
	StateSuccessful = "successful"

	AmountLessThan1k        = 0
	AmountBetween1kAnd10k   = 1
	AmountBetween10kAnd100k = 2
	AmountBetween100kAnd1m  = 3
	AmountOver1m            = 4

	RaisedLessThan75      = 0
	RaisedBetween75And100 = 1
	RaisedOver100         = 2
)
