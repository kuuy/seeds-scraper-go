package workers

import (
  "scraper.local/seeds/common"
)

type Scrapers struct {
  AnsqContext *common.AnsqServerContext
}

func NewScrapers(ansqContext *common.AnsqServerContext) *Scrapers {
  return &Scrapers{
    AnsqContext: ansqContext,
  }
}

func (h *Scrapers) Register() error {
  return nil
}
