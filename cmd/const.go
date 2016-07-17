// Copyright © 2016 EpicGlue <hello@epicglue.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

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
