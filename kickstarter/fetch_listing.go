package kickstarter

import (
	"encoding/json"
	"github.com/epic-glue/self-limit"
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
	req := self_limit.NewGetRequest(BASE_URL + "&category_id=" + category + "&sort=" + sort)
	client := self_limit.NewClient()
	resp := client.Run(req)

	return resp.Data, resp.Error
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
