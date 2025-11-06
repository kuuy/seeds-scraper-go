package tasks

import (
  "github.com/urfave/cli/v2"
  "scraper.local/seeds/commands/tasks/scrapers"
)

func NewScrapersCommand() *cli.Command {
  return &cli.Command{
    Name:  "scrapers",
    Usage: "",
    Subcommands: []*cli.Command{
      scrapers.NewTiktok3Command(),
    },
  }
}
