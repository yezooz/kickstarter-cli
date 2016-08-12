package kickstarter

import (
	"encoding/json"
	"github.com/epic-glue/self-control"
	"io/ioutil"
	"net/http"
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
	client := http.Client{
		Transport: &self_control.Transport{
			EnableLogging: true,
		},
	}

	req, err := http.NewRequest(http.MethodGet, BASE_URL+"&category_id="+category+"&sort="+sort, nil)
	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	return body, err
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
