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
