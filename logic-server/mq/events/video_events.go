package events

import "time"

// VideoUploadedEvent 视频上传完成事件
type VideoUploadedEvent struct {
	EventID    string    `json:"event_id"`
	CourseID   int32     `json:"course_id"`
	ObjectName string    `json:"object_name"` // OSS 对象名称
	UploadID   string    `json:"upload_id"`   // 上传ID
	FileSize   int64     `json:"file_size"`   // 文件大小
	UploadedAt time.Time `json:"uploaded_at"`
}
