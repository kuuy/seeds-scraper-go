package tasks

import (
  "github.com/urfave/cli/v2"
  "scraper.local/seeds/commands/tasks/clouds"
)

func NewCloudsCommand() *cli.Command {
  return &cli.Command{
    Name:  "clouds",
    Usage: "",
    Subcommands: []*cli.Command{
      clouds.NewTiktok3Command(),
    },
  }
}
