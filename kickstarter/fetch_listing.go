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

package kickstarter

import (
	"encoding/json"
	"errors"
	"github.com/epic-glue/common-cli/fetch"
)

const (
	BASE_URL string = "http://www.kickstarter.com/discover/advanced?format=json"
)

type FetchItems struct {
}

func (f FetchItems) Category(category string) (*Items, error) {
	log.Info(category)

	return f.itemsByCategory(category)
}

func (f FetchItems) fetchJSON(category string, sort string) ([]byte, error) {
	json := fetch.NewFetchJSON()

	result, err := json.Get(BASE_URL + "&category_id=" + category + "&sort=" + sort)

	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	var data interface{} = result.Response
	var jsonResponse []byte

	switch data.(type) {
	case string:
		jsonResponse = []byte(data.(string))
	case []byte:
		jsonResponse = data.([]byte)
	default:
		log.Error("UNKNOWN TYPE")
		return nil, errors.New("Failed to parse response")
	}

	return jsonResponse, nil
}

func (f FetchItems) itemsByCategory(category string) (*Items, error) {
	jsonResponse, err := f.fetchJSON(category, "magic")

	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	items := Items{}
	if err := json.Unmarshal(jsonResponse, &items); err != nil {
		log.Error(err.Error())
		return nil, err
	}

	return &items, nil
}
