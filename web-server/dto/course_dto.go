package dto

import "time"

// CreateCourseRequest 创建课程请求DTO
type CreateCourseRequest struct {
	Title          string   `json:"title" binding:"required"`
	PaymentMethods []string `json:"payment_methods" binding:"required"`
	PriceMonthly   float64  `json:"price_monthly"`
	PriceYearly    float64  `json:"price_yearly"`
	PriceLifetime  float64  `json:"price_lifetime"`
	Description    string   `json:"description" binding:"required"`
}

// UpdateCourseRequest 更新课程请求DTO
type UpdateCourseRequest struct {
	Title          string   `json:"title"`
	PaymentMethods []string `json:"payment_methods"`
	PriceMonthly   float64  `json:"price_monthly"`
	PriceYearly    float64  `json:"price_yearly"`
	PriceLifetime  float64  `json:"price_lifetime"`
	Description    string   `json:"description"`
	CoverImage     string   `json:"cover_image"`
	VideoName      string   `json:"video_name"`
	VideoUid       string   `json:"video_uid"`
	VideoSuffix    string   `json:"video_suffix"`
}

// DeleteCourseRequest 删除课程请求DTO
type DeleteCourseRequest struct {
	ID int32 `json:"id" binding:"required"`
}

// CourseResponse 课程响应DTO
type CourseResponse struct {
	ID             int32     `json:"id"`
	Title          string    `json:"title"`
	PaymentMethods []string  `json:"payment_methods"`
	PriceMonthly   float64   `json:"price_monthly"`
	PriceYearly    float64   `json:"price_yearly"`
	PriceLifetime  float64   `json:"price_lifetime"`
	Description    string    `json:"description"`
	CoverImage     string    `json:"cover_image"`
	VideoName      string    `json:"video_name"`
	VideoUid       string    `json:"video_uid"`
	VideoSuffix    string    `json:"video_suffix"`
	Status         int32     `json:"status"`
	CreatedBy      int32     `json:"created_by"`
	CreatedByName  string    `json:"created_by_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ListCoursesResponse 列出课程响应DTO
type ListCoursesResponse struct {
	Total   int32             `json:"total"`
	Courses []*CourseResponse `json:"courses"`
}

// InitUploadRequest 生成上传预签名URL请求DTO
type InitUploadRequest struct {
	FileName    string `json:"file_name" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
}

// InitUploadResponse 生成上传预签名URL响应DTO
type InitUploadResponse struct {
	Url string `json:"url"`
}

// InitMultipartUploadRequest 生成分片上传预签名URL请求DTO
type InitMultipartUploadRequest struct {
	FileName    string `json:"file_name" binding:"required"`
	FileSize    int64  `json:"file_size" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
}

// CompleteMultipartUploadRequest 完成课程视频上传请求DTO
type CompleteMultipartUploadRequest struct {
	FileName  string `json:"file_name" binding:"required"`
	UploadID  string `json:"upload_id" binding:"required"`
	VideoName string `json:"video_name" binding:"required"`
}

// GetCourseVideoPlayUrlResponse 获取课程视频播放URL响应DTO
type GetCourseVideoPlayUrlResponse struct {
	IsOwner      bool              `json:"is_owner"`
	ExpiresAt    time.Time         `json:"expires_at"`
	FileName2Url map[string]string `json:"file_name_to_url"`
}

// UpdateCoverImageRequest 更新课程封面请求DTO
type UpdateCoverImageRequest struct {
	FileName string `json:"file_name" binding:"required"`
}

// GetCourseCoverImageUrlResponse 获取课程封面URL响应DTO
type GetCourseCoverImageUrlResponse struct {
	Url string `json:"url"`
}

// BindCourseCategoriesRequest 创建课程绑定分类请求DTO
type BindCourseCategoriesRequest struct {
	CategoryIDs []int32 `json:"category_ids" binding:"required"`
}

// RebindCourseCategoriesRequest 更新课程绑定分类请求DTO
type RebindCourseCategoriesRequest struct {
	CategoryIDs []int32 `json:"category_ids" binding:"required"`
}

// GetCategoriesByCourseIDResponse 根据课程ID获取分类响应
type GetCategoriesByCourseIDResponse struct {
	CategoryIDs []int32 `json:"category_ids"`
}

// UpdateVideoInfoRequest 更新课程视频路径请求DTO
type UpdateVideoInfoRequest struct {
	VideoName   string `json:"video_name" binding:"required"`
	VideoUid    string `json:"video_uid" binding:"required"`
	VideoSuffix string `json:"video_suffix" binding:"required"`
}

type SignedPart struct {
	PartNumber int    `json:"part_number"`
	URL        string `json:"url"`
	Method     string `json:"method"`
}

// UploadInitResponse 包含初始化分片上传的响应信息
type UploadInitResponse struct {
	UploadId string       `json:"upload_id"`
	Parts    []SignedPart `json:"parts"`
}

type CourseOverview struct {
	ID          int32  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// GetMyPublishedCoursesResponse 获取用户发布的课程响应DTO
type GetMyPublishedCoursesResponse struct {
	Courses []*CourseOverview `json:"courses"`
}

// GetMyPurchasedCoursesResponse 获取用户已购买课程响应DTO
type GetMyPurchasedCoursesResponse struct {
	Courses   []*CourseOverview `json:"courses"`
	ExpiresAt []time.Time       `json:"expires_at"`
}
