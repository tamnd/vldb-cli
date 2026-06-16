package vldb

// Paper is a paper from the VLDB Endowment proceedings.
type Paper struct {
	Rank    int    `json:"rank"`
	Vol     int    `json:"vol"`
	Issue   int    `json:"issue"`
	Title   string `json:"title"`
	Authors string `json:"authors"` // truncated to first 80 runes
	Page    string `json:"page"`    // e.g. "1-14"
	PDF     string `json:"pdf"`
}

// Volume describes a PVLDB volume (one per calendar year).
type Volume struct {
	Vol   int `json:"vol"`
	Year  int `json:"year"`
	Count int `json:"count"`
}

// AvailableVols lists all published PVLDB volumes, newest first.
// Vol 1 = VLDB 2007 (year = vol + 2006).
var AvailableVols = []int{20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}

// wire types decoded from __NEXT_DATA__

type wirePaper struct {
	Issue     int    `json:"issue"`
	Title     string `json:"title"`
	Authors   string `json:"authors"`
	PDF       string `json:"pdf"`
	StartPage int    `json:"start_page"`
	EndPage   int    `json:"end_page"`
}
