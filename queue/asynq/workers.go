package asynq

import (
  "scraper.local/seeds/common"
  "scraper.local/seeds/queue/asynq/workers"
)

type Workers struct {
  AnsqContext *common.AnsqServerContext
}

func NewWorkers(ansqContext *common.AnsqServerContext) *Workers {
  return &Workers{
    AnsqContext: ansqContext,
  }
}

func (h *Workers) Register() error {
  workers.NewScrapers(h.AnsqContext).Register()
  return nil
}
