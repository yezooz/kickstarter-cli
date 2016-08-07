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
	"github.com/epic-glue/common-cli/robot"
	"github.com/uber-go/zap"
)

var log = zap.New(zap.NewJSONEncoder(zap.NoTime()))

// https://github.com/markolson/kickscraper/issues/16#issuecomment-31409151

type KickstarterRobot struct {
	robot.CommonRobot
}

func NewKickstarterRobot() *KickstarterRobot {
	r := KickstarterRobot{}

	go r.Run()

	return &r
}

func (r *KickstarterRobot) Run() {
}
