package tiktok3

import (
  "errors"
  "fmt"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/datatypes"
  "gorm.io/gorm"

  "scraper.local/seeds/models/tiktok3"
)

type SeedsRepository struct {
  Db   *gorm.DB
  Nats *nats.Conn
}

func (r *SeedsRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&tiktok3.Seed{})
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *SeedsRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*tiktok3.Seed {
  var seeds []*tiktok3.Seed
  query := r.Db.Select([]string{
    "id",
    "source_id",
    "title",
    "cover",
    "authors",
    "tags",
    "intro",
    "chapters",
    "add_date",
  })
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Order("timestamp desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&seeds)
  return seeds
}

func (r *SeedsRepository) Find(id string) (entity *tiktok3.Seed, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *SeedsRepository) Get(sourceID int64) (entity *tiktok3.Seed, err error) {
  err = r.Db.Where("source_id", sourceID).Take(&entity).Error
  return
}

func (r *SeedsRepository) GetByPhoto(url string) (entity *tiktok3.Seed, err error) {
  err = r.Db.Where(fmt.Sprintf("status IN (1,2,3) AND (cover='%s' OR photos::jsonb ? '%s')", url, url)).Take(&entity).Error
  return
}

func (r *SeedsRepository) GetByVideo(url string) (entity *tiktok3.Seed, err error) {
  err = r.Db.Where(fmt.Sprintf("status IN (1,2,3) AND videos::jsonb ? '%s'", url)).Take(&entity).Error
  return
}

func (r *SeedsRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*tiktok3.Seed {
  var seeds []*tiktok3.Seed
  query := r.Db.Select(fields)
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  if sortField != "" {
    if sortType == 1 {
      query.Order(fmt.Sprintf("%v ASC", sortField))
    } else if sortType == -1 {
      query.Order(fmt.Sprintf("%v DESC", sortField))
    }
  }
  query.Limit(limit).Find(&seeds)
  return seeds
}

func (r *SeedsRepository) IsExists(sourceID int64) bool {
  var entity *tiktok3.Seed
  result := r.Db.Where("source_id", sourceID).Take(&entity)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    return false
  }
  return true
}

func (r *SeedsRepository) Create(
  topicId int64,
  topicName string,
  sourceId int64,
  uid int64,
  title string,
  content string,
  photos []string,
  netDisk datatypes.JSONSlice[any],
  tags []string,
  viewsCount int64,
  likesCount int64,
  commentsCount int64,
  favoritesCount int64,
  status int,
) (id string, err error) {
  id = xid.New().String()
  entity := &tiktok3.Seed{
    ID:             id,
    TopicId:        topicId,
    TopicName:      topicName,
    SourceId:       sourceId,
    Uid:            uid,
    Title:          title,
    Content:        content,
    Photos:         datatypes.NewJSONSlice(photos),
    NetDisk:        datatypes.NewJSONSlice(netDisk),
    Tags:           datatypes.NewJSONSlice(tags),
    ViewsCount:     viewsCount,
    LikesCount:     likesCount,
    CommentsCount:  commentsCount,
    FavoritesCount: favoritesCount,
    Status:         status,
  }
  err = r.Db.Create(&entity).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": id,
    //})
    //r.Nats.Publish(config.NATS_TIKTOK3_TORRENTS_CREATE, data)
    //r.Nats.Flush()
  }
  return
}

func (r *SeedsRepository) Update(post *tiktok3.Seed, column string, value interface{}) (err error) {
  r.Db.Model(&post).Update(column, value)
  return nil
}

func (r *SeedsRepository) Updates(post *tiktok3.Seed, values map[string]interface{}) (err error) {
  err = r.Db.Model(&post).Updates(values).Error
  if err == nil {
    //data, _ := json.Marshal(map[string]interface{}{
    //  "id": post.ID,
    //})
    //if status, ok := values["status"]; ok && status.(int) == 1 {
    //  r.Nats.Publish(config.NATS_TIKTOK3_TORRENTS_CREATE, data)
    //  r.Nats.Flush()
    //}
  }
  return nil
}
