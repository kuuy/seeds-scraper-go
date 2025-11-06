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
        Name:  "listings",
        Usage: "",
        Action: func(c *cli.Context) (err error) {
          var feedId int64
          if c.Args().Get(0) == "" {
            err = errors.New("user feed id is empty")
            return
          }
          feedId, err = strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            return
          }
          current := 1
          last := 130
          if c.Args().Get(1) != "" {
            current, _ = strconv.Atoi(c.Args().Get(1))
          }
          if c.Args().Get(2) != "" {
            last, _ = strconv.Atoi(c.Args().Get(2))
          }
          if current < 1 {
            log.Fatal("current is less than 1")
            return nil
          }
          if current > last {
            log.Fatal("current is big than last")
            return nil
          }
          if err := h.Listings(feedId, current, last); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "detail",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Detail(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "download",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Download(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "package",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Package(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "clean",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Clean(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
      {
        Name:  "sync",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("source id is empty")
            return nil
          }
          sourceID, err := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err != nil {
            cli.Exit(err.Error(), 1)
          }
          if err = h.Sync(sourceID); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *SeedsHandler) Listings(feedId int64, current int, last int) (err error) {
  log.Println(fmt.Sprintf("seeds listings [%v] [%d] [%d] scrapping...", feedId, current, last))
  for i := current; i <= last; i++ {
    err = h.ScraperRepository.Listings(feedId, i)
    if err != nil {
      return
    }
    log.Println("seeds listings scraper", i)
  }
  return
}

func (h *SeedsHandler) Detail(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("seeds detail [%v] scrapping...", sourceID))
  err = h.ScraperRepository.Detail(sourceID)
  log.Println("seeds detail scraper")
  return
}

func (h *SeedsHandler) Download(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("seeds download [%v] scrapping...", sourceID))
  post, err := h.SeedsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status != 2 {
    log.Println("post can not download now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_MEDIA_PHOTOS_PROCESS, post.ID),
  )
  if !mutex.Lock(3 * time.Hour) {
    err = errors.New(fmt.Sprintf("seeds download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  isNotFound := false
  isScrapped := true

  hash := sha1.Sum([]byte(post.Cover))
  urlSha1 := hex.EncodeToString(hash[:])
  if !h.PhotosRepository.IsExists(post.Cover, urlSha1) {
    err = h.PhotosScraperRepository.Download(post.Cover, urlSha1)
    if err != nil {
      log.Println("err", err)
      isScrapped = false
    }
  }

  var photos []string
  for _, url := range post.Photos {
    hash = sha1.Sum([]byte(url))
    urlSha1 = hex.EncodeToString(hash[:])
    if !h.PhotosRepository.IsExists(url, urlSha1) {
      err = h.PhotosScraperRepository.Download(url, urlSha1)
      if err != nil {
        if strings.HasSuffix(err.Error(), "status[404 Not Found] code[404]") {
          isNotFound = true
        } else if strings.HasSuffix(err.Error(), "code = Code(500) desc = decrypt failure") {
          isNotFound = true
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
  return
}

func (h *SeedsHandler) Package(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("seeds package [%v] scrapping...", sourceID))

  post, err := h.SeedsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status == 5 {
    log.Println("post has been packaged", post.SourceId, post.Status)
    return
  }
  if post.Status != 3 {
    log.Println("post can not package now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_PACKAGE, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("seeds download [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Package(post)

  log.Println("seeds package finished", post.SourceId)
  return
}

func (h *SeedsHandler) Clean(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("seeds package [%v] scrapping...", sourceID))

  post, err := h.SeedsRepository.Get(sourceID)
  if err != nil {
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_CLEAN, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("seeds clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Clean(post)

  log.Println("seeds clean finished", post.SourceId)
  return
}

func (h *SeedsHandler) Sync(sourceID int64) (err error) {
  log.Println(fmt.Sprintf("seeds sync [%v] scrapping...", sourceID))

  post, err := h.SeedsRepository.Get(sourceID)
  if err != nil {
    return
  }
  if post.Status == 6 {
    log.Println("post has been synced", post.SourceId, post.Status)
    return
  }
  if post.Status != 5 {
    log.Println("post can not sync now", post.SourceId, post.Status)
    return
  }

  mutex := common.NewMutex(
    h.Rdb,
    h.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TIKTOK3_TORRENTS_SYNC, post.ID),
  )
  if !mutex.Lock(15 * time.Minute) {
    err = errors.New(fmt.Sprintf("seeds clean [%v] has been locked...", sourceID))
    return
  }
  defer mutex.Unlock()

  err = h.ScraperRepository.Sync(post)
  if err == nil {
    err = h.ScraperRepository.Clean(post)
    if err == nil {
      h.SeedsRepository.Updates(post, map[string]interface{}{
        "status": 6,
      })
    }
  }

  log.Println("seeds sync finished", post.SourceId)
  return
}
