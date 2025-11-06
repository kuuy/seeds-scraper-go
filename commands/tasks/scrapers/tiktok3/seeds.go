package tiktok3

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "log"
  "strconv"
  "strings"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/nats-io/nats.go"
  "github.com/urfave/cli/v2"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/seeds/common"
  "scraper.local/seeds/config"
  scrapersRepositories "scraper.local/seeds/repositories/scrapers/tiktok3"
  mediaScrapersRepositories "scraper.local/seeds/repositories/scrapers/tiktok3/media"
  seedsRepositories "scraper.local/seeds/repositories/tiktok3"
  mediaRepositories "scraper.local/seeds/repositories/tiktok3/media"
)

type SeedsHandler struct {
  Db                      *gorm.DB
  Rdb                     *redis.Client
  Ctx                     context.Context
  Nats                    *nats.Conn
  SeedsRepository         *seedsRepositories.SeedsRepository
  PhotosRepository        *mediaRepositories.PhotosRepository
  ScraperRepository       *scrapersRepositories.SeedsRepository
  PhotosScraperRepository *mediaScrapersRepositories.PhotosRepository
}

func NewSeedsCommand() *cli.Command {
  var h SeedsHandler
  return &cli.Command{
    Name:  "seeds",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = SeedsHandler{
        Db:   common.NewDB(),
        Rdb:  common.NewRedis(),
        Ctx:  context.Background(),
        Nats: common.NewNats(),
      }
      h.SeedsRepository = &seedsRepositories.SeedsRepository{
        Db:   h.Db,
        Nats: h.Nats,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScraperRepository = &scrapersRepositories.SeedsRepository{
        Db: h.Db,
      }
      h.ScraperRepository.SeedsRepository = h.SeedsRepository
      h.ScraperRepository.PhotosRepository = h.PhotosRepository
      h.PhotosScraperRepository = &mediaScrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Detail(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Download(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Package(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Sync(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *SeedsHandler) Detail(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers tiktok3 seeds listing [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 0,
  }
  seeds := h.SeedsRepository.Ranking(
    []string{"source_id"},
    conditions,
    "source_id",
    1,
    limit,
  )
  for _, post := range seeds {
    post, err = h.SeedsRepository.Get(post.SourceId)
    if err != nil {
      continue
    }
    if post.Status != 0 {
      log.Println("post can not scraper detail now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_DETAIL, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("seeds clean [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Detail(post.SourceId)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("task", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *SeedsHandler) Download(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers tiktok3 seeds download [%v]...", limit))
  conditions := map[string]interface{}{
    "status": 2,
  }
  seeds := h.SeedsRepository.Ranking(
    []string{"id"},
    conditions,
    "",
    1,
    limit,
  )
  for _, post := range seeds {
    post, err = h.SeedsRepository.Find(post.ID)
    if err != nil {
      continue
    }
    if post.Status != 2 {
      log.Println("post can not download now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_DOWNLOAD, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("seeds clean [%v] has been locked...", post.SourceId))
      continue
    }

    isBreak := false
    isNotFound := false
    isScrapped := true

    var photos []string
    for _, url := range post.Photos {
      if url == "" {
        isNotFound = true
        continue
      }
      hash := sha1.Sum([]byte(url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(url, urlSha1) {
        err = h.PhotosScraperRepository.Download(url, urlSha1)
        if err != nil {
          if strings.Contains(err.Error(), "403 Forbidden") {
            isBreak = true
            h.SeedsRepository.Update(post, "status", 0)
            break
          } else if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
            isNotFound = true
          } else if strings.HasSuffix(err.Error(), "unknown format") {
            isBreak = true
            h.SeedsRepository.Update(post, "status", 10)
            break
          } else {
            log.Println("photo download err", url, err)
            isScrapped = false
          }
        } else {
          photos = append(photos, url)
        }
      } else {
        photos = append(photos, url)
      }
      log.Println("task", post.SourceId, url)
    }

    if isBreak {
      mutex.Unlock()
      continue
    }

    if isNotFound {
      h.SeedsRepository.Updates(post, map[string]interface{}{
        "photos": datatypes.NewJSONSlice(photos),
      })
    }

    if isScrapped {
      h.SeedsRepository.Updates(post, map[string]interface{}{
        "status": 3,
      })
    }

    log.Println("seeds download finished", post.SourceId, isScrapped, isNotFound)

    mutex.Unlock()
  }
  return
}

func (h *SeedsHandler) Package(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers tiktok3 seeds package [%v]...", limit))
  conditions := map[string]interface{}{
    "node":   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "status": 3,
  }
  seeds := h.SeedsRepository.Ranking(
    []string{"id"},
    conditions,
    "source_id",
    1,
    limit,
  )
  for _, post := range seeds {
    post, err = h.SeedsRepository.Find(post.ID)
    if err != nil {
      continue
    }
    if post.Status == 5 {
      log.Println("post has been packaged", post.SourceId, post.Status)
      continue
    }
    if post.Status != 3 {
      log.Println("post can not package now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_PACKAGE, post.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      err = errors.New(fmt.Sprintf("seeds package [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Package(post)
    if err != nil {
      log.Println("err", err)
    }
    log.Println("seeds package finished", post.SourceId)

    mutex.Unlock()
  }
  return
}

func (h *SeedsHandler) Sync(limit int) (err error) {
  log.Println(fmt.Sprintf("tasks scrapers tiktok3 seeds sync [%v]...", limit))
  conditions := map[string]interface{}{
    "node":   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
    "status": 5,
  }
  seeds := h.SeedsRepository.Ranking(
    []string{"id"},
    conditions,
    "source_id",
    1,
    limit,
  )
  for _, post := range seeds {
    post, err = h.SeedsRepository.Find(post.ID)
    if err != nil {
      continue
    }
    if post.Status == 6 {
      log.Println("post has been synced", post.SourceId, post.Status)
      continue
    }
    if post.Status != 5 {
      log.Println("post can not sync now", post.SourceId, post.Status)
      continue
    }

    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_SYNC, post.ID),
    )
    if !mutex.Lock(3 * time.Hour) {
      err = errors.New(fmt.Sprintf("seeds sync [%v] has been locked...", post.SourceId))
      continue
    }

    err = h.ScraperRepository.Sync(post)
    if err == nil {
      h.SeedsRepository.Update(post, "status", 6)
    }

    log.Println("seeds sync finished", post.SourceId)

    mutex.Unlock()
  }
  return
}
