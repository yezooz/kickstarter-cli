package kickstarter

import (
	"github.com/epic-glue/common-cli/robot"
	"github.com/uber-go/zap"
	"time"
)

var log = zap.NewJSON()

// https://api.producthunt.com/v1/docs

type KickstarterRobot struct {
	robot.CommonRobot

	rate <-chan time.Time
}

func NewKickstarterRobot() *KickstarterRobot {
	r := KickstarterRobot{
		rate: time.Tick(time.Minute * 5),
	}

	go r.Run()

	return &r
}

func (r *KickstarterRobot) Run() {
	for {
		<-r.rate

		// do
	}
}
