package backend

type PosterInfo struct {
	Url      string `json:"url"`       // 静态文件服务器中的图片地址
	ThumbUrl string `json:"thumb_url"` // 缩略图地址，卡片封面优先用它
}
