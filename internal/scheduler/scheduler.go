package scheduler

import (
	"bank-api-go/internal/service"
	"context"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

func Start(svc *service.Service, log *logrus.Logger) *cron.Cron {
	c := cron.New()
	_, _ = c.AddFunc("@every 12h", func() {
		if err := svc.ProcessOverdue(context.Background()); err != nil {
			log.WithError(err).Error("scheduler failed")
		}
	})
	c.Start()
	return c
}
