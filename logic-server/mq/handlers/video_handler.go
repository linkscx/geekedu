package handlers

import (
	"common/logger"
	"context"
	"encoding/json"
	"fmt"
	"logicserver/dao"
	"logicserver/mq/events"
)

// VideoHandler 视频事件处理器
type VideoHandler struct {
	courseDAO *dao.CourseDAO
}

// NewVideoHandler 创建视频事件处理器
func NewVideoHandler(courseDAO *dao.CourseDAO) *VideoHandler {
	return &VideoHandler{
		courseDAO: courseDAO,
	}
}

// HandleVideoUploaded 处理视频上传事件
func (h *VideoHandler) HandleVideoUploaded(ctx context.Context, body []byte) error {
	var event events.VideoUploadedEvent
	err := json.Unmarshal(body, &event)
	if err != nil {
		return fmt.Errorf("解析视频上传事件失败: %w", err)
	}

	logger.Infof("处理视频上传事件: course_id=%d, object_name=%s",
		event.CourseID, event.ObjectName)

	// 1. 更新数据库中的视频状态（预留）
	// h.courseDAO.UpdateVideoStatus(event.CourseID, "processing")

	// 2. 触发视频转码任务（预留）
	// h.videoService.StartTranscoding(event.ObjectName)

	// 3. 生成视频缩略图（预留）
	// h.videoService.GenerateThumbnail(event.ObjectName)

	// 4. 通知课程创建者（预留）
	// h.emailService.SendVideoUploadNotification(creatorEmail, courseName)

	logger.Infof("视频上传事件处理完成: course_id=%d", event.CourseID)
	return nil
}
