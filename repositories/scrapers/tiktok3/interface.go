package tiktok3

type ApiResponse struct {
  ErrorCode int    `json:"errcode"`
  Data      string `json:"data"`
  Timestamp int64  `json:"timestamp"`
  Sign      string `json:"sign"`
}

type FeedsListingsResponse struct {
  Data *FeedsListingsData `json:"data"`
}

type FeedsListingsData struct {
  List []*FeedItem `json:"list"`
}

type FeedItem struct {
  ID       int64       `json:"id"`
  Title    string      `json:"title"`
  SubTitle string      `json:"sub_title"`
  Icon     string      `json:"icon,omitempty"`
  Cover    string      `json:"bg_thumb,omitempty"`
  Tags     string      `json:"tags_str,omitempty"`
  List     []*SeedItem `json:"list"`
}

type SeedListingsResponse struct {
  Data *SeedListingsData `json:"data"`
}

type SeedListingsData struct {
  List []*SeedItem `json:"posts"`
}

type SeedDetailResponse struct {
  Data *SeedItem `json:"data"`
}

type SeedItem struct {
  ID             int64          `json:"id"`
  Topic          TopicItem      `json:"topic"`
  Title          string         `json:"title"`
  Content        string         `json:"content"`
  Media          []*MediaItem   `json:"medias"`
  Link           string         `json:"link"`
  Secret         string         `json:"secret"`
  NetDisk        []*NetDiskItem `json:"hide_content,omitempty"`
  ViewsCount     int64          `json:"view_num"`
  LikesCount     int64          `json:"like_num"`
  FavoritesCount int64          `json:"favorite_ct"`
  CommentsCount  int64          `json:"comment_num"`
}

type TopicItem struct {
  ID   int64  `json:"id"`
  Name string `json:"name"`
}

type MediaItem struct {
  Type    int    `json:"type"`
  Url     string `json:"media_url"`
  FullUrl string `json:"media_url_full"`
}

type NetDiskItem struct {
  Name string `json:"name"`
  Val  string `json:"val"`
}
