package tiktok3

import (
  "gorm.io/datatypes"
  "time"
)

type Seed struct {
  ID             string                      `gorm:"size:20;primaryKey"`
  TopicId        int64                       `gorm:"size:50;not null"`
  TopicName      string                      `gorm:"not null"`
  SourceId       int64                       `gorm:"not null;uniqueIndex"`
  Uid            int64                       `gorm:"not null"`
  Title          string                      `gorm:"size:255;not null"`
  Cover          string                      `gorm:"size:255;not null"`
  Content        string                      `gorm:"size:5000;not null"`
  Tags           datatypes.JSONSlice[string] `gorm:"size:155;not null"`
  Photos         datatypes.JSONSlice[string] `gorm:"not null"`
  NetDisk        datatypes.JSONSlice[any]    `gorm:"not null"`
  ViewsCount     int64                       `gorm:"not null"`
  RepliesCount   int64                       `gorm:"not null"`
  LikesCount     int64                       `gorm:"not null"`
  FavoritesCount int64                       `gorm:"not null"`
  CommentsCount  int64                       `gorm:"not null"`
  Status         int                         `gorm:"not null;index"`
  CreatedAt      time.Time                   `gorm:"not null"`
  UpdatedAt      time.Time                   `gorm:"not null"`
}

func (m *Seed) TableName() string {
  return "tiktok3_seeds"
}
