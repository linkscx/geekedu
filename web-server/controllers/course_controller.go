package controllers

import (
	"common/logger"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"webserver/client"
	"webserver/dto"
	"webserver/utils"

	"github.com/gin-gonic/gin"
)

// CourseController 课程控制器
type CourseController struct {
	CourseClient *client.CourseClient
}

// NewCourseController 创建课程控制器
func NewCourseController(courseClient *client.CourseClient) *CourseController {
	return &CourseController{
		CourseClient: courseClient,
	}
}

// GetCourseCount 获取课程总数
func (cc *CourseController) GetCourseCount(c *gin.Context) {
	logger.Debugln("收到获取课程总数请求")

	// 调用CourseClient获取课程总数
	count, err := cc.CourseClient.GetCourseCount(c.Request.Context())
	if err != nil {
		logger.Debugf("获取课程总数失败: %v", err)
		utils.InternalError(c, "获取课程总数失败")
		return
	}

	utils.Success(c, map[string]interface{}{
		"count": count,
	})
}

// ListCourses 列出所有课程
func (cc *CourseController) ListCourses(c *gin.Context) {
	logger.Debugln("收到列出所有课程请求")

	// 获取请求参数
	pageStr := c.Query("page")
	pageSizeStr := c.Query("page_size")
	keywordsStr := c.Query("keywords")
	categoryIDStr := c.Query("category_id")

	logger.Debugf("ListCourses参数: page=%s, page_size=%s, keywords=%s, category_id=%s",
		pageStr, pageSizeStr, keywordsStr, categoryIDStr,
	)

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize <= 0 {
		pageSize = 20
	}

	var keywords []string
	keywordsStr = strings.TrimSpace(keywordsStr)
	if keywordsStr != "" {
		keywords = strings.Fields(keywordsStr)
	} else {
		keywords = []string{}
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		categoryID = 0
	}

	// 调用CourseClient获取课程列表
	courses, err := cc.CourseClient.ListCourses(c.Request.Context(),
		int32(page), int32(pageSize), keywords, int32(categoryID),
	)
	if err != nil {
		logger.Debugf("获取课程列表失败: %v", err)
		utils.InternalError(c, "获取课程列表失败")
		return
	}

	// 调用GetCourseCoverImageUrl获取每个课程的封面图片URL [URL每7天需要更新, 所以单独调用]
	for _, course := range courses.Courses {
		url, err := cc.CourseClient.GetCourseCoverImageUrl(
			c.Request.Context(), course.ID,
		)
		if err != nil {
			logger.Debugf("获取课程封面图片URL失败: %v", err)
			continue
		}
		course.CoverImage = url
	}

	utils.SuccessWithMsg(c, "课程列表获取成功", courses)
}

// GetCourseByID 根据ID获取课程
func (cc *CourseController) GetCourseByID(c *gin.Context) {
	logger.Debugln("收到根据ID获取课程请求")

	// 获取请求参数
	courseIDStr := c.Param("id")
	courseID, err := strconv.Atoi(courseIDStr)
	if err != nil || courseID <= 0 {
		logger.Debugln("根据ID获取课程失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		return
	}

	// 调用CourseClient获取课程信息
	course, err := cc.CourseClient.GetCourseByID(
		c.Request.Context(), int32(courseID),
	)
	if err != nil {
		logger.Debugf("根据ID获取课程失败: %v", err)
		utils.InternalError(c, "根据ID获取课程失败")
		return
	}

	// 调用GetCourseCoverImageUrl获取课程的封面图片URL [URL每7天需要更新, 所以单独调用获取]
	url, err := cc.CourseClient.GetCourseCoverImageUrl(
		c.Request.Context(), course.ID,
	)
	if err != nil {
		logger.Debugf("获取课程封面图片URL失败: %v", err)
	} else {
		course.CoverImage = url
	}

	utils.SuccessWithMsg(c, "课程信息获取成功", course)
}

// CreateCourse 创建课程
func (cc *CourseController) CreateCourse(c *gin.Context) {
	logger.Debugln("创建课程请求到达course_controller")

	// 绑定请求参数
	var courseReq dto.CreateCourseRequest
	if err := c.ShouldBindJSON(&courseReq); err != nil {
		logger.Debugf("绑定请求参数失败: %v", err)
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用CourseClient创建课程
	courseID, err := cc.CourseClient.CreateCourse(c.Request.Context(), &courseReq)
	if err != nil {
		logger.Debugf("创建课程失败: %v", err)
		utils.InternalError(c, "创建课程失败")
		return
	}

	utils.SuccessWithMsg(c, "课程创建成功", map[string]interface{}{
		"id": courseID,
	})
}

// UpdateCourse 更新课程
func (cc *CourseController) UpdateCourse(c *gin.Context) {
	logger.Debugln("更新课程请求到达course_controller")
	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("更新课程失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 绑定请求参数
	var courseReq dto.UpdateCourseRequest
	if err := c.ShouldBindJSON(&courseReq); err != nil {
		logger.Debugf("绑定请求参数失败: %v", err)
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用CourseClient更新课程
	err := cc.CourseClient.UpdateCourse(
		c.Request.Context(), int32(courseID), &courseReq,
	)
	if err != nil {
		logger.Debugf("更新课程失败: %v", err)
		utils.InternalError(c, "更新课程失败")
		return
	}

	utils.SuccessWithMsg(c, "课程更新成功", nil)
}

// DeleteCourse 删除课程
func (cc *CourseController) DeleteCourse(c *gin.Context) {
	logger.Debugln("删除课程请求到达course_controller")
	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("删除课程失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 调用CourseClient删除课程
	err := cc.CourseClient.DeleteCourse(
		c.Request.Context(), int32(courseID),
	)
	if err != nil {
		logger.Debugf("删除课程失败: %v", err)
		utils.InternalError(c, "删除课程失败")
		return
	}

	utils.SuccessWithMsg(c, "课程删除成功", nil)
}

// InitUpload 初始化预签名上传预签名URL, 上传目录加cover/前缀
func (cc *CourseController) InitUpload(c *gin.Context) {
	logger.Debugln("初始化预签名上传URL请求到达course_controller")

	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("初始化预签名上传URL失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 绑定请求参数
	var req dto.InitUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}

	// 文件名校验
	if strings.TrimSpace(req.FileName) == "" ||
		strings.Contains(req.FileName, ",") ||
		strings.Contains(req.FileName, "/") {
		utils.ParamError(c, "文件名不能为空且不能包含英文逗号(,)或斜杠(/)")
		return
	}

	// 拼接文件在OSS中保存的路径
	req.FileName = "cover/" +
		strconv.FormatInt(int64(courseID), 10) + "/" + req.FileName

	// 调用CourseClient生成上传URL
	url, err := cc.CourseClient.InitUpload(
		c.Request.Context(), int32(courseID), &req,
	)
	if err != nil {
		logger.Debugf("初始化上传预签名URL失败: %v", err)
		utils.InternalError(c, "初始化上传预签名URL失败")
		return
	}

	utils.SuccessWithMsg(c, "初始化上传预签名URL生成成功", dto.InitUploadResponse{
		Url: url,
	})
}

// InitMultipartUpload 生成分片上传预签名URL, 上传目录加videos/前缀
func (cc *CourseController) InitMultipartUpload(c *gin.Context) {
	logger.Debugln("生成上传URL请求到达course_controller")

	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("生成分片上传URL失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 绑定请求参数
	var req dto.InitMultipartUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}

	// 文件名校验
	if strings.TrimSpace(req.FileName) == "" ||
		strings.Contains(req.FileName, ",") ||
		strings.Contains(req.FileName, "/") {
		utils.ParamError(c, "文件名不能为空且不能包含英文逗号(,)或斜杠(/)")
		return
	}

	// 拼接文件在OSS中保存的路径
	req.FileName = "videos/" +
		strconv.FormatInt(int64(courseID), 10) + "/" + req.FileName

	// 调用CourseClient生成上传URL
	respStr, err := cc.CourseClient.InitMultipartUpload(
		c.Request.Context(), int32(courseID), &req,
	)
	if err != nil {
		logger.Debugf("生成上传URL失败: %v", err)
		utils.InternalError(c, "生成上传URL失败")
		return
	}

	var resp dto.UploadInitResponse
	err = json.Unmarshal([]byte(respStr), &resp)
	if err != nil {
		utils.InternalError(c, "解析上传URL响应失败: "+err.Error())
		return
	}

	utils.SuccessWithMsg(c, "课程视频上传URL生成成功", resp)
}

// CompleteMultipartUpload 完成分片上传合并
func (cc *CourseController) CompleteMultipartUpload(c *gin.Context) {
	logger.Debugln("完成分片上传合并请求到达course_controller")
	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("完成分片上传合并失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 绑定请求参数
	var req dto.CompleteMultipartUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "请求参数错误: "+err.Error())
		c.Abort()
		return
	}

	// 将参数保存到上下文
	c.Set("file_name", req.FileName)
	c.Set("video_name", req.VideoName)

	// 拼接文件在OSS中保存的路径
	req.FileName = "videos/" +
		strconv.FormatInt(int64(courseID), 10) + "/" + req.FileName

	// 调用CourseClient完成上传
	err := cc.CourseClient.CompleteMultipartUpload(
		c.Request.Context(), int32(courseID), &req,
	)
	if err != nil {
		logger.Debugln("完成分片上传合并失败: %v", err)
		utils.InternalError(c, "完成分片上传合并失败")
		c.Abort()
		return
	}

	logger.Debugln("上传合并完成")
	utils.Success(c, "上传合并完成")
}

// UpdateVideoInfo 更新课程视频路径
func (cc *CourseController) UpdateVideoInfo(c *gin.Context) {
	logger.Debugln("更新课程视频路径请求到达course_controller")

	// 从上下文获取参数
	courseID := c.GetInt32("course_id")
	if courseID == 0 {
		utils.ParamError(c, "缺少必要参数")
		return
	}

	var req dto.UpdateVideoInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用CourseClient更新视频路径
	err := cc.CourseClient.UpdateVideoInfo(
		c.Request.Context(), courseID, req.VideoName, req.VideoUid, req.VideoSuffix,
	)

	if err != nil {
		logger.Debugln("更新课程视频路径失败: %v", err)
		utils.InternalError(c, "更新课程视频路径失败")
		return
	}

	utils.Success(c, "视频信息更新成功")
}

// GetCourseVideoPlayUrl 获取课程视频播放URL
func (cc *CourseController) GetCourseVideoPlayUrl(c *gin.Context) {
	logger.Debugln("获取课程视频播放URL请求到达course_controller")

	courseID := c.GetInt32("course_id")
	expiresAt, exists := c.Get("expires_at")
	isOwner := c.GetBool("is_owner")
	if !exists || courseID == 0 {
		utils.ParamError(c, "缺少必要参数")
		return
	}

	// 调用CourseClient获取播放URL
	FileNames, Urls, err := cc.CourseClient.GetCourseVideoPlayUrl(
		c.Request.Context(), courseID,
	)
	if err != nil {
		logger.Debugln("获取课程视频播放URL失败: %v", err)
		utils.InternalError(c, "获取课程视频播放URL失败")
		return
	}

	var FileName2Url = make(map[string]string)
	for i, fileName := range FileNames {
		FileName2Url[fileName] = Urls[i]
	}

	utils.SuccessWithMsg(c, "课程视频播放URL获取成功",
		dto.GetCourseVideoPlayUrlResponse{
			IsOwner:      isOwner,
			ExpiresAt:    expiresAt.(time.Time),
			FileName2Url: FileName2Url,
		},
	)
}

// UpdateCoverImage 更新课程封面图片Url到数据库
func (cc *CourseController) UpdateCoverImage(c *gin.Context) {
	logger.Debugln("更新课程封面图片请求到达course_controller")

	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("更新课程封面图片失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		return
	}

	// 绑定请求参数
	var req dto.UpdateCoverImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugln("请求参数错误: %v", err)
		utils.ParamError(c, "请求参数错误")
		return
	}

	// 拼接文件在OSS中保存的路径
	req.FileName = "cover/" +
		strconv.FormatInt(int64(courseID), 10) + "/" + req.FileName

	// 调用CourseClient更新封面图片
	err := cc.CourseClient.UpdateCoverImage(
		c.Request.Context(), int32(courseID), &req,
	)
	if err != nil {
		logger.Debugln("更新课程封面图片Url到数据库失败: %v", err)
		utils.InternalError(c, "更新课程封面图片Url到数据库失败")
		return
	}

	utils.Success(c, "课程封面图片更新成功")
}

// GetCourseCoverImageUrl 获取课程封面图片Url
func (cc *CourseController) GetCourseCoverImageUrl(c *gin.Context) {
	logger.Debugln("获取课程封面图片Url请求到达course_controller")

	courseIDStr := c.Query("course_id")
	courseID, err := strconv.Atoi(courseIDStr)
	if courseID == 0 || err != nil {
		logger.Debugln("获取课程封面图片URL失败: 缺少课程ID参数")
		utils.ParamError(c, "缺少必要参数")
		return
	}

	// 调用CourseClient获取封面图片URL
	url, err := cc.CourseClient.GetCourseCoverImageUrl(
		c.Request.Context(), int32(courseID),
	)
	if err != nil {
		logger.Debugln("获取课程封面图片URL失败: %v", err)
		utils.InternalError(c, "获取课程封面图片URL失败")
		return
	}

	utils.SuccessWithMsg(c, "课程封面图片URL获取成功", dto.GetCourseCoverImageUrlResponse{
		Url: url,
	})
}

// BindCourseCategories 课程绑定分类
func (cc *CourseController) BindCourseCategories(c *gin.Context) {
	logger.Debugln("课程绑定分类请求到达course_controller")

	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("课程绑定分类失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 绑定请求参数
	var req dto.BindCourseCategoriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugf("请求参数错误: %v", err)
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}

	// 调用CourseClient绑定课程分类
	err := cc.CourseClient.BindCourseCategories(
		c.Request.Context(), courseID, req.CategoryIDs,
	)
	if err != nil {
		logger.Debugf("课程绑定分类失败: %v", err)
		utils.InternalError(c, "课程绑定分类失败")
		return
	}

	utils.Success(c, "课程绑定分类成功")
}

// RebindCourseCategories
func (cc *CourseController) RebindCourseCategories(c *gin.Context) {
	logger.Debugln("课程重新绑定分类请求到达course_controller")

	// 从上下文获取课程ID
	courseID := c.GetInt32("course_id")
	if courseID <= 0 {
		logger.Debugln("重新绑定课程分类失败: 无效的课程ID参数")
		utils.ParamError(c, "无效的课程ID参数")
		c.Abort()
		return
	}

	// 绑定请求参数
	var req dto.RebindCourseCategoriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Debugf("请求参数错误: %v", err)
		utils.ParamError(c, "请求参数错误: "+err.Error())
		return
	}
	// 调用CourseClient重新绑定课程分类
	err := cc.CourseClient.RebindCourseCategories(
		c.Request.Context(), courseID, req.CategoryIDs,
	)
	if err != nil {
		logger.Debugf("课程重新绑定分类失败: %v", err)
		utils.InternalError(c, "课程重新绑定分类失败")
		return
	}

	utils.Success(c, "课程重新绑定分类成功")
}

// GetCategoriesByCourseID 根据课程ID获取分类
func (cc *CourseController) GetCategoriesByCourseID(c *gin.Context) {
	// 从请求参数中获取课程ID
	courseIDStr := c.Param("course_id")
	if courseIDStr == "" {
		logger.Debug("课程ID不能为空")
		utils.ParamError(c, "课程ID不能为空")
		return
	}

	// 转换课程ID为整数
	courseID, err := strconv.Atoi(courseIDStr)
	if err != nil {
		logger.Debugf("课程ID转换失败: %v", err)
		utils.ParamError(c, "课程ID格式错误")
		return
	}

	// 调用 CourseClient 根据课程ID获取分类
	categoryIDs, err := cc.CourseClient.GetCategoriesByCourseID(c.Request.Context(), int32(courseID))
	if err != nil {
		logger.Debugf("根据课程ID获取分类失败: %v", err)
		utils.InternalError(c, "根据课程ID获取分类失败")
		return
	}

	utils.Success(c, categoryIDs)
}

// GetMyPublishedCourses 获取用户发布的课程
func (cc *CourseController) GetMyPublishedCourses(c *gin.Context) {
	logger.Debugln("获取用户发布的课程请求到达course_controller")

	// 从上下文获取用户ID
	userID := c.GetInt32("user_id")
	if userID <= 0 {
		logger.Debugln("获取用户发布的课程失败: 无效的用户ID参数")
		utils.ParamError(c, "无效的用户ID参数")
		c.Abort()
		return
	}

	// 调用CourseClient获取用户发布的课程
	courses, err := cc.CourseClient.GetMyPublishedCourses(
		c.Request.Context(), userID,
	)
	if err != nil {
		logger.Debugf("获取用户发布的课程失败: %v", err)
		utils.InternalError(c, "获取用户发布的课程失败")
		return
	}

	utils.Success(c, courses)
}

// GetMyPurchasedCourses 获取用户已购买课程
func (cc *CourseController) GetMyPurchasedCourses(c *gin.Context) {
	logger.Debugln("获取用户已购买课程请求到达course_controller")

	// 从上下文获取用户ID
	userID := c.GetInt32("user_id")
	if userID <= 0 {
		logger.Debugln("获取用户已购买课程失败: 无效的用户ID参数")
		utils.ParamError(c, "无效的用户ID参数")
		c.Abort()
		return
	}

	// 调用CourseClient获取用户已购买课程
	courses, err := cc.CourseClient.GetMyPurchasedCourses(
		c.Request.Context(), userID,
	)
	if err != nil {
		logger.Debugf("获取用户已购买课程失败: %v", err)
		utils.InternalError(c, "获取用户已购买课程失败")
		return
	}

	utils.Success(c, courses)
}
