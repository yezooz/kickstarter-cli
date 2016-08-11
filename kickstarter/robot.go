package kickstarter

import (
	"github.com/uber-go/zap"
)

var log = zap.New(zap.NewJSONEncoder(zap.NoTime()))

// https://github.com/markolson/kickscraper/issues/16#issuecomment-31409151

type KickstarterRobot struct {
}

func NewKickstarterRobot() *KickstarterRobot {
	r := KickstarterRobot{}

	go r.Run()

	return &r
}

func (r *KickstarterRobot) Run() {
}
