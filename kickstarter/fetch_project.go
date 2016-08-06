package kickstarter

import "github.com/PuerkitoBio/goquery"

func (f FetchItems) itemByUrl(url string) (*Item, error) {
	_, err := goquery.NewDocument(url)
	if err != nil {
		log.Fatal(err.Error())
		return nil, err
	}

	// TODO

	return nil, nil
}
