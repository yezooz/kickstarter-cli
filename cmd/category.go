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

import (
	"fmt"

	"github.com/epic-glue/common-cli"
	"github.com/epic-glue/common-cli/output"
	"github.com/epic-glue/kickstarter-cli/kickstarter"
	"github.com/spf13/cobra"
)

// categoryCmd represents the category command
var categoryCmd = &cobra.Command{
	Use:   "category",
	Short: "Category name to fetch",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		// TODO: use new Item model
		// TODO: do not store here, just return JSON

		if len(args) == 0 {
			fmt.Println("Category name is required")
			return
		}

		categoryName := args[0]

		if !isCategoryValid(categoryName) {
			fmt.Println(categoryName + " is not a valid category name")
			return
		}

		f := kickstarter.FetchItems{}
		latestItems, err := f.Category(categoryName)
		if err != nil {
			log.Error(err.Error())
		}

		onlyFirst, _ := cmd.PersistentFlags().GetBool(ParamFirstItem)
		topResults, _ := cmd.PersistentFlags().GetInt(ParamTopItems)
		bottomResults, _ := cmd.PersistentFlags().GetInt(ParamBottomItems)
		outputRaw, _ := cmd.PersistentFlags().GetBool(ParamRawOutput)
		outputJSON, _ := cmd.PersistentFlags().GetBool(ParamJSONOutput)

		items := make([]*common_cli.Item, 0)

		for i, item := range latestItems.Items {
			if topResults > 0 && i >= topResults {
				continue
			}
			if bottomResults > 0 && i < len(latestItems.Items)-bottomResults {
				continue
			}

			items = append(items, item.AsModelItem())

			if onlyFirst {
				break
			}
		}

		var out output.Output = nil
		if outputRaw {
			out = output.NewRawOutput()
		} else if outputJSON {
			out = output.NewJSONOuput()
		}

		if out == nil {
			fmt.Println(items)
		} else {
			fmt.Println(out.Items(items))
		}
	},
}

func isCategoryValid(category string) bool {
	switch category {
	case CategoryArt,
		CategoryComics,
		CategoryDance,
		CategoryDesign,
		CategoryFashion,
		CategoryFilmAndVideo,
		CategoryFood,
		CategoryGames,
		CategoryHardware,
		CategoryJournalism,
		CategoryMusic,
		CategoryPhotography,
		CategoryPublishing,
		CategoryTechnology,
		CategoryTheatre:
		return true
	}

	return false
}

func init() {
	RootCmd.AddCommand(categoryCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// categoryCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// categoryCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	categoryCmd.PersistentFlags().Bool(ParamRawOutput, false, "Unformatted output")
	categoryCmd.PersistentFlags().Bool(ParamJSONOutput, true, "JSON output")

	//categoryCmd.PersistentFlags().Bool(ParamOnlyPointNum, false, "Return number of points")
	//categoryCmd.PersistentFlags().Bool(ParamOnlyCommentNum, false, "Return number of comments")

	categoryCmd.PersistentFlags().Bool(ParamFirstItem, false, "Return only first item")

	categoryCmd.PersistentFlags().Int(ParamTopItems, 0, "Return first X results")
	categoryCmd.PersistentFlags().Int(ParamBottomItems, 0, "Return last X results")
}
