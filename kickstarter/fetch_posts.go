package kickstarter

func (f FetchItems) Category(category string) (*Items, error) {
	log.Info(category)

	return f.itemsByCategory(category)
}
