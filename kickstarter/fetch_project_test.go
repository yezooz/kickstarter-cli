package kickstarter_test

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/epic-glue/kickstarter-cli/kickstarter"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

func testProjectPage(t *testing.T, filename string) (float64, float64, string) {
	projectFile, err := os.Open("./test_data/" + filename)
	if err != nil {
		t.Fatal(err)
	}

	doc, err := goquery.NewDocumentFromReader(projectFile)
	if err != nil {
		t.Fatal(err)
	}

	var (
		goal    string
		pledged string
		state   string
	)

	doc.Find("div[data-goal]").Each(func(i int, s *goquery.Selection) {
		goal, _ = s.Attr("data-goal")
		pledged, _ = s.Attr("data-pledged")
	})

	doc.Find("section[data-project-state]").Each(func(i int, s *goquery.Selection) {
		state, _ = s.Attr("data-project-state")
	})

	return cast.ToFloat64(goal), cast.ToFloat64(pledged), state
}

func TestProjectPageActiveRaising(t *testing.T) {
	goal, pledged, state := testProjectPage(t, "project_active_raising.html")

	assert.Equal(t, 2790.0, pledged)
	assert.Equal(t, 10000.0, goal)
	assert.Equal(t, kickstarter.StateLive, state)
}

func TestProjectPageActiveNotRaisedYet(t *testing.T) {
	goal, pledged, state := testProjectPage(t, "project_active_not_raised.html")

	assert.Equal(t, 0.0, pledged)
	assert.Equal(t, 180000.0, goal)
	assert.Equal(t, kickstarter.StateLive, state)
}

func TestProjectPageActiveRaised(t *testing.T) {
	goal, pledged, state := testProjectPage(t, "project_active_raised.html")

	assert.Equal(t, 142379.21, pledged)
	assert.Equal(t, 30000.0, goal)
	assert.Equal(t, kickstarter.StateLive, state)
}

func TestProjectPageSuccessful(t *testing.T) {
	goal, pledged, state := testProjectPage(t, "project_successful.html")

	assert.Equal(t, 0.0, pledged)
	assert.Equal(t, 0.0, goal)
	assert.Equal(t, kickstarter.StateSuccessful, state)
}

func TestProjectPageFailed(t *testing.T) {
	goal, pledged, state := testProjectPage(t, "project_failed.html")

	assert.Equal(t, 0.0, pledged)
	assert.Equal(t, 2000.0, goal)
	assert.Equal(t, kickstarter.StateFailed, state)
}
